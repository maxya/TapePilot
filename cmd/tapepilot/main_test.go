package main

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/store"
	"golang.org/x/sys/unix"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestOfflineSimulatorCLI(t *testing.T) {
	source := t.TempDir()
	state := filepath.Join(t.TempDir(), "state")
	conf := filepath.Join(t.TempDir(), "config.json")
	data, err := json.Marshal(map[string]any{"mode": "simulator", "physical_writes_enabled": false, "verify_after_write": true, "state_dir": state, "sources": map[string]string{"sample": source}})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(conf, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(source, "sample.txt"), []byte("independent recovery\n"), 0600); err != nil {
		t.Fatal(err)
	}
	call := func(args ...string) string {
		t.Helper()
		var buf bytes.Buffer
		if err := run(context.Background(), conf, false, args, &buf); err != nil {
			t.Fatalf("%v: %v (%s)", args, err, buf.String())
		}
		return buf.String()
	}
	call("sim-create", "lab", "33554432")
	call("sim-insert", "lab")
	var j store.Job
	if err = json.Unmarshal([]byte(call("initialize", "lab", "Lab", "--confirm-synthetic")), &j); err != nil {
		t.Fatal(err)
	}
	if j.State != domain.Succeeded || j.VolumeID == "" {
		t.Fatal(j)
	}
	call("enroll", j.VolumeID)
	call("backup", j.VolumeID, "sample", "sample.txt")
	call("backup", j.VolumeID, "sample", "sample.txt")
	for _, name := range []string{"000001.tar", "000003.tar"} {
		cmd := exec.Command("tar", "-xOf", filepath.Join(state, "simulator", "lab", name), "sample.txt")
		data, err := cmd.Output()
		if err != nil || string(data) != "independent recovery\n" {
			t.Fatal(name, err, string(data))
		}
	}
	call("verify", j.VolumeID)
	call("revoke", j.VolumeID)
	if err := run(context.Background(), conf, false, []string{"backup", j.VolumeID, "sample", "sample.txt"}, &bytes.Buffer{}); err == nil {
		t.Fatal("revoked enrollment allowed backup")
	}
}

func TestValidateHostConfigRequiresRegularFile(t *testing.T) {
	dir := t.TempDir()
	valid := filepath.Join(dir, "config.json")
	if err := os.WriteFile(valid, []byte(`{"mode":"simulator","physical_writes_enabled":false,"verify_after_write":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(valid, link); err != nil {
		t.Fatal(err)
	}
	fifo := filepath.Join(dir, "fifo")
	if err := unix.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{link, fifo, dir, "/dev/tapepilot-invalid-fixture"} {
		if err := run(context.Background(), path, false, []string{"validate"}, io.Discard); err == nil {
			t.Fatalf("accepted unsafe config %q", path)
		}
	}
}

func TestAdminCommandsRequireLocalTerminal(t *testing.T) {
	input, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	previous := os.Stdin
	os.Stdin = input
	defer func() { os.Stdin = previous }()

	for _, command := range []string{"init", "bootstrap", "reset"} {
		err := adminCommand(nil, []string{command})
		if err == nil || err.Error() != "administrator credentials require an interactive local terminal" {
			t.Errorf("admin %s returned %v", command, err)
		}
	}
}
