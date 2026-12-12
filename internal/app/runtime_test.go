package app

import (
	"context"
	"github.com/maxya/TapePilot/internal/config"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/store"
	"github.com/maxya/TapePilot/internal/tape"
	"os"
	"path/filepath"
	"testing"
)

func TestPersistedSimulatorSelection(t *testing.T) {
	c := config.Settings{StateDir: filepath.Join(t.TempDir(), "state")}
	ctx := context.Background()
	r, err := Open(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	if err = r.Drive.Create("first", 16*tape.RecordBytes, false); err != nil {
		t.Fatal(err)
	}
	if err = r.Insert("first"); err != nil {
		t.Fatal(err)
	}
	if err = r.Store.Close(); err != nil {
		t.Fatal(err)
	}
	r, err = Open(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Store.Close()
	l, err := r.Drive.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	s, err := l.Status(ctx)
	if err != nil || s.CartridgeID != "first" {
		t.Fatal(s, err)
	}
}

func TestHandlersExecuteDispatchAndUnsupportedKind(t *testing.T) {
	called := false
	h := Handlers{
		domain.Inspect: func(context.Context, store.Job) error {
			called = true
			return nil
		},
	}
	if err := h.Execute(context.Background(), store.Job{Kind: domain.Inspect}); err != nil || !called {
		t.Fatalf("expected registered handler dispatch: called=%v err=%v", called, err)
	}
	if err := h.Execute(context.Background(), store.Job{Kind: domain.Kind("BOGUS")}); err == nil {
		t.Fatal("expected error for unsupported job kind")
	}
}

func TestFailedSelectionDoesNotSwitchCartridge(t *testing.T) {
	ctx := context.Background()
	r, err := Open(ctx, config.Settings{StateDir: filepath.Join(t.TempDir(), "state")})
	if err != nil {
		t.Fatal(err)
	}
	defer r.Store.Close()
	for _, id := range []string{"first", "second"} {
		if err = r.Drive.Create(id, 16*tape.RecordBytes, false); err != nil {
			t.Fatal(err)
		}
	}
	if err = r.Drive.Insert("first"); err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Join(r.Settings.StateDir, "simulator-selection", "nonempty"), 0700); err != nil {
		t.Fatal(err)
	}
	if err = r.Insert("second"); err == nil {
		t.Fatal("expected failed selection rename")
	}
	l, err := r.Drive.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if err = r.unload(ctx, l); err == nil {
		t.Fatal("expected failed selection removal")
	}
	status, err := l.Status(ctx)
	if err != nil || status.CartridgeID != "first" {
		t.Fatal(status, err)
	}
}
