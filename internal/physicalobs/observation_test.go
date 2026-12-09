package physicalobs

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/maxya/TapePilot/internal/store"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	linux "github.com/maxya/TapePilot/internal/tape/linux"
	"golang.org/x/sys/unix"
)

func fixture() linux.Report {
	return linux.Report{Identity: linux.Identity{StableID: "synthetic-drive", Vendor: "fixture", Model: "fixture", Firmware: "fixture"},
		Status: linux.Status{Online: true, WriteProtected: true}, ProfileFingerprint: strings.Repeat("a", 64), MTSTVersion: "synthetic"}
}

func private(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	if err := os.Chmod(d, 0700); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestPublishReadAndInvalidate(t *testing.T) {
	d := private(t)
	if _, err := Read(d); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	stamp := time.Date(2026, 11, 25, 1, 2, 3, 0, time.UTC)
	if err := Publish(d, fixture(), stamp); err != nil {
		t.Fatal(err)
	}
	o, err := Read(d)
	if err != nil || o.Source != Source || o.ObservedAt != stamp.Format(time.RFC3339Nano) || o.Report.PhysicalWritesEnabled {
		t.Fatal(o, err)
	}
	info, err := os.Stat(filepath.Join(d, filename))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal(info, err)
	}
	if err = Invalidate(d); err != nil {
		t.Fatal(err)
	}
	if _, err = Read(d); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
}

func TestReadRejectsUnsafeInputsWithoutOpeningContent(t *testing.T) {
	d := private(t)
	target := filepath.Join(d, filename)
	for _, kind := range []string{"link", "fifo", "directory", "public", "invalid", "oversize"} {
		t.Run(kind, func(t *testing.T) {
			defer os.Remove(target)
			var err error
			switch kind {
			case "link":
				err = os.Symlink("/dev/sg999999", target)
			case "fifo":
				err = unix.Mkfifo(target, 0600)
			case "directory":
				err = os.Mkdir(target, 0700)
			case "public":
				err = os.WriteFile(target, []byte("{}"), 0644)
			case "invalid":
				err = os.WriteFile(target, []byte("{}"), 0600)
			case "oversize":
				err = os.WriteFile(target, []byte(strings.Repeat("x", maximumBytes+1)), 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = Read(d); err == nil {
				t.Fatal("unsafe content accepted")
			}
		})
	}
	link := filepath.Join(private(t), "state")
	if err := os.Symlink(d, link); err != nil {
		t.Fatal(err)
	}
	if err := Publish(link, fixture(), time.Now()); err == nil {
		t.Fatal("state alias accepted")
	}
	absent := filepath.Join(d, "absent")
	if _, err := Read(absent); err == nil {
		t.Fatal("absent state accepted")
	}
	if _, err := os.Stat(absent); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("poll created state", err)
	}
}

func TestMalformedAndUnsafeReportsAreRefused(t *testing.T) {
	d := private(t)
	for _, report := range []linux.Report{
		{}, {PhysicalWritesEnabled: true}, {Status: linux.Status{Online: true}},
	} {
		if err := Publish(d, report, time.Now()); err == nil {
			t.Fatal("unsafe report")
		}
	}
	if err := Publish(d, fixture(), time.Now()); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(d, filename))
	if err != nil {
		t.Fatal(err)
	}
	var o Observation
	if err = json.Unmarshal(raw, &o); err != nil {
		t.Fatal(err)
	}
	for _, raw := range [][]byte{
		append(raw, []byte("{}")...),
		[]byte(strings.Replace(string(raw), `"source":`, `"Source":`, 1)),
		[]byte(strings.Replace(string(raw), `"source":`, `"source":"injected","source":`, 1)),
	} {
		if err = os.WriteFile(filepath.Join(d, filename), raw, 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = Read(d); err == nil {
			t.Fatal("ambiguous record")
		}
	}
}

func TestPublicationLeaseSerializesDiagnosticCycleAndPreservesBackendAccess(t *testing.T) {
	d := private(t)
	lease, err := AcquirePublication(d)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close()
	// A separate descriptor has a separate lock owner even within this process.
	if other, err := AcquirePublication(d); err == nil {
		other.Close()
		t.Fatal("overlapping publication accepted")
	}
	if err := Publish(d, fixture(), time.Now()); err != nil {
		t.Fatal(err)
	}
	// A rejected competing cycle must not invalidate the successful observation.
	candidate, err := AcquirePublication(d)
	if err == nil {
		candidate.Close()
		t.Fatal("competing publication accepted")
	}
	if _, err := Read(d); err != nil {
		t.Fatal(err)
	}
	backend, err := store.Open(context.Background(), d)
	if err != nil {
		t.Fatal("publication lease blocked backend", err)
	}
	if err = backend.Close(); err != nil {
		t.Fatal(err)
	}
	if err = lease.Close(); err != nil {
		t.Fatal(err)
	}
	next, err := AcquirePublication(d)
	if err != nil {
		t.Fatal("publication lease leaked", err)
	}
	if err = Invalidate(d); err != nil {
		t.Fatal(err)
	}
	if err = next.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = Read(d); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("failed next diagnostic retained prior success", err)
	}
}
