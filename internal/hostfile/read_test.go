package hostfile

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestReadBoundariesAndSecurityGuards(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	regular := filepath.Join(base, "secret.txt")
	payload := []byte("0123456789")
	if err = os.WriteFile(regular, payload, 0600); err != nil {
		t.Fatal(err)
	}
	got, err := Read(regular, 0077, int64(len(payload)))
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("exact-limit regular file failed: got %q err %v", got, err)
	}
	if _, err = Read(regular, 0077, int64(len(payload)-1)); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("expected ErrUnsafe for oversized file, got %v", err)
	}
	// Forbidden mode bits.
	worldReadable := filepath.Join(base, "world.txt")
	if err = os.WriteFile(worldReadable, payload, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err = Read(worldReadable, 0077, 1024); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("expected ErrUnsafe for 0644 under 0077 mask, got %v", err)
	}
	if _, err = Read(worldReadable, 0137, 1024); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("expected ErrUnsafe for 0644 under 0137 mask, got %v", err)
	}
	if _, err = Read(worldReadable, 0022, 1024); err != nil {
		t.Fatalf("expected 0644 allowed under 0022 mask, got %v", err)
	}

	// Symlink leaf, symlink ancestor, directory, and FIFO.
	leafLink := filepath.Join(base, "leaf-link")
	if err = os.Symlink(regular, leafLink); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(base, "sub")
	if err = os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(sub, "doc.txt")
	if err = os.WriteFile(nested, payload, 0600); err != nil {
		t.Fatal(err)
	}
	dirLink := filepath.Join(base, "dir-link")
	if err = os.Symlink(sub, dirLink); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(base, "pipe")
	if err = unix.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}

	rejected := []struct {
		name string
		path string
		want error
	}{
		{"relative", "relative/path.txt", ErrUnsafe},
		{"unclean", base + "/./secret.txt", ErrUnsafe},
		{"nul", base + "/bad\x00name", ErrUnsafe},
		{"newline", base + "/bad\nname", ErrUnsafe},
		{"cr", base + "/bad\rname", ErrUnsafe},
		{"dev", "/dev/null", ErrUnsafe},
		{"proc", "/proc/self/cmdline", ErrUnsafe},
		{"sys", "/sys/kernel/notes", ErrUnsafe},
		{"directory", sub, ErrUnsafe},
		{"fifo", fifo, ErrUnsafe},
		{"symlink-leaf", leafLink, nil},
		{"symlink-ancestor", filepath.Join(dirLink, "doc.txt"), nil},
	}
	for _, tc := range rejected {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Read(tc.path, 0, 1024)
			if err == nil {
				t.Fatalf("expected rejection for %s (%q)", tc.name, tc.path)
			}
			if tc.want != nil && !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}
