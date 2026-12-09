// Package physicalobs publishes completed local diagnostics for remote inspection.
// Reading a publication never observes hardware or grants device authority.
package physicalobs

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	linux "github.com/maxya/TapePilot/internal/tape/linux"
	"golang.org/x/sys/unix"
)

const filename = "physical-last-observation.json"
const maximumBytes = 16 << 10
const Source = "locally_published_physical_doctor"

var ErrInvalid = errors.New("INVALID_PHYSICAL_OBSERVATION")

type Observation struct {
	ObservedAt string       `json:"observed_at"`
	Source     string       `json:"source"`
	Report     linux.Report `json:"report"`
}

func directory(path string) (*os.File, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || path == "/" {
		return nil, ErrInvalid
	}
	for _, system := range []string{"/dev", "/proc", "/sys"} {
		if path == system || strings.HasPrefix(path, system+"/") {
			return nil, ErrInvalid
		}
	}
	// Traverse each component without following links, retaining the last fd.
	fd, err := unix.Open("/", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		next, e := unix.Openat(fd, part, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
		unix.Close(fd)
		if e != nil {
			return nil, e
		}
		fd = next
	}
	f := os.NewFile(uintptr(fd), "observation-state")
	info, err := f.Stat()
	if err != nil || info.Mode().Perm()&0077 != 0 {
		f.Close()
		return nil, ErrInvalid
	}
	return f, nil
}

// AcquirePublication serializes each complete invalidate/diagnose/publish cycle.
// Its advisory lock is on the state directory itself, independent of SQLite's
// owner.lock and the physical drive lease. Close the returned handle to release.
func AcquirePublication(state string) (*os.File, error) {
	d, err := directory(state)
	if err != nil {
		return nil, err
	}
	if err = unix.Flock(int(d.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		d.Close()
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, errors.New("PHYSICAL_OBSERVATION_BUSY")
		}
		return nil, err
	}
	return d, nil
}

// Invalidate removes an older publication before starting a new diagnostic.
// Failure leaves the invocation unsuccessful before it can observe a device.
func Invalidate(state string) error {
	d, err := directory(state)
	if err != nil {
		return err
	}
	defer d.Close()
	err = unix.Unlinkat(int(d.Fd()), filename, 0)
	if err != nil && !errors.Is(err, unix.ENOENT) {
		return err
	}
	return d.Sync()
}

func valid(o Observation) bool {
	at, err := time.Parse(time.RFC3339Nano, o.ObservedAt)
	fingerprint, digestErr := hex.DecodeString(o.Report.ProfileFingerprint)
	id := o.Report.Identity.StableID
	return err == nil && at.Location() == time.UTC && o.Source == Source &&
		!o.Report.PhysicalWritesEnabled && o.Report.Status.Online && o.Report.Status.WriteProtected &&
		id != "" && len(id) <= 256 && utf8.ValidString(id) && !strings.ContainsAny(id, "\x00\r\n") &&
		digestErr == nil && len(fingerprint) == 32 && strings.ToLower(o.Report.ProfileFingerprint) == o.Report.ProfileFingerprint
}

func Publish(state string, report linux.Report, observedAt time.Time) (err error) {
	o := Observation{ObservedAt: observedAt.UTC().Format(time.RFC3339Nano), Source: Source, Report: report}
	if !valid(o) {
		return ErrInvalid
	}
	raw, err := json.Marshal(o)
	if err != nil || len(raw) > maximumBytes {
		return ErrInvalid
	}
	d, err := directory(state)
	if err != nil {
		return err
	}
	defer d.Close()
	var nonce [16]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return err
	}
	name := ".physical-observation-" + hex.EncodeToString(nonce[:])
	fd, err := unix.Openat(int(d.Fd()), name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	defer unix.Unlinkat(int(d.Fd()), name, 0)
	f := os.NewFile(uintptr(fd), "observation")
	_, writeErr := f.Write(raw)
	syncErr := f.Sync()
	if err = errors.Join(writeErr, syncErr, f.Close()); err != nil {
		return err
	}
	if err = unix.Renameat(int(d.Fd()), name, int(d.Fd()), filename); err != nil {
		return err
	}
	return d.Sync()
}

func Read(state string) (Observation, error) {
	var o Observation
	d, err := directory(state)
	if err != nil {
		return o, err
	}
	defer d.Close()
	fd, err := unix.Openat(int(d.Fd()), filename, unix.O_PATH|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if err != nil {
		return o, err
	}
	pin := os.NewFile(uintptr(fd), "observation-pin")
	defer pin.Close()
	info, err := pin.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > maximumBytes {
		return o, ErrInvalid
	}
	f, err := os.Open(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil {
		return o, err
	}
	raw, readErr := io.ReadAll(io.LimitReader(f, maximumBytes+1))
	if err = errors.Join(readErr, f.Close()); err != nil {
		return o, err
	}
	if len(raw) > maximumBytes {
		return o, ErrInvalid
	}
	// Publications are generated only here. Duplicate and case-aliased keys
	// are rejected by requiring the exact canonical encoding.
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&o); err != nil {
		return Observation{}, ErrInvalid
	}
	if err = decoder.Decode(new(any)); err != io.EOF {
		return Observation{}, ErrInvalid
	}
	canonical, err := json.Marshal(o)
	if err != nil || !bytes.Equal(raw, canonical) || !valid(o) {
		return Observation{}, ErrInvalid
	}
	return o, nil
}
