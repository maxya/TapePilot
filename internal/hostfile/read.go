// Package hostfile reads explicitly configured files without opening devices or following aliases.
package hostfile

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

var ErrUnsafe = errors.New("UNSAFE_HOST_FILE")

// Read pins and bounds a regular file. It rejects permission bits selected by forbidden.
func Read(path string, forbidden os.FileMode, limit int64) ([]byte, error) {
	if !filepath.IsAbs(path) || filepath.Clean(path) != path || strings.ContainsAny(path, "\x00\r\n") {
		return nil, ErrUnsafe
	}
	for _, system := range []string{"/dev", "/proc", "/sys"} {
		if path == system || strings.HasPrefix(path, system+"/") {
			return nil, ErrUnsafe
		}
	}
	// Pin every ancestor without following aliases. O_PATH never opens a device
	// for I/O, and only an inspected regular inode may then be opened for reading.
	fd, err := unix.Open("/", unix.O_PATH|unix.O_DIRECTORY|unix.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	parts := strings.Split(strings.TrimPrefix(path, "/"), "/")
	for index, part := range parts {
		flags := unix.O_PATH | unix.O_NOFOLLOW | unix.O_CLOEXEC
		if index < len(parts)-1 {
			flags |= unix.O_DIRECTORY
		}
		next, openErr := unix.Openat(fd, part, flags, 0)
		closeErr := unix.Close(fd)
		if openErr != nil {
			return nil, errors.Join(openErr, closeErr)
		}
		if closeErr != nil {
			unix.Close(next)
			return nil, closeErr
		}
		fd = next
	}
	pin := os.NewFile(uintptr(fd), "host-file")
	info, statErr := pin.Stat()
	if statErr != nil || !info.Mode().IsRegular() || info.Mode().Perm()&forbidden != 0 {
		return nil, errors.Join(ErrUnsafe, statErr, pin.Close())
	}
	f, err := os.Open(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil {
		return nil, errors.Join(err, pin.Close())
	}
	raw, readErr := io.ReadAll(io.LimitReader(f, limit+1))
	if int64(len(raw)) > limit {
		readErr = ErrUnsafe
	}
	return raw, errors.Join(readErr, f.Close(), pin.Close())
}
