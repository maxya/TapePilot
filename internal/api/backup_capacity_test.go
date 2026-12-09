package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/maxya/TapePilot/internal/app"
	"github.com/maxya/TapePilot/internal/config"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/engine"
	"github.com/maxya/TapePilot/internal/jobs"
	"github.com/maxya/TapePilot/internal/media"
	"github.com/maxya/TapePilot/internal/store"
	"github.com/maxya/TapePilot/internal/tape"
)

func TestBackupPreviewRejectsKnownCapacityAndPreservesSimulatorState(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	source := filepath.Join(root, "source")
	if err := os.Mkdir(source, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "file"), []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	settings := config.Default()
	settings.StateDir = filepath.Join(root, "state")
	settings.Sources = map[string]string{"sample": source}
	runtime, err := app.Open(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Store.Close()
	if err = runtime.Drive.Create("small", 8*tape.RecordBytes, false); err != nil {
		t.Fatal(err)
	}
	if err = runtime.Insert("small"); err != nil {
		t.Fatal(err)
	}
	lease, err := runtime.Drive.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	status, err := lease.Status(ctx)
	if err = errors.Join(err, lease.Close()); err != nil {
		t.Fatal(err)
	}
	volumeID := uuid.NewString()
	if err = runtime.Store.CreateVolume(ctx, store.Volume{ID: volumeID, Kind: "MANAGED", Label: "Small", Generation: "LTO-5", State: domain.BlankCandidate}); err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(engine.InitOptions{CartridgeID: "small", Generation: status.Generation, Confirmed: true})
	if err != nil {
		t.Fatal(err)
	}
	job, err := runtime.Store.Enqueue(ctx, store.Job{Kind: domain.Initialize, VolumeID: volumeID, Options: raw})
	if err != nil {
		t.Fatal(err)
	}
	svc := runtime.Services()
	svc.Engine.InitializeArmed, svc.Engine.InitializeJobID = true, job.ID
	if ran, err := jobs.New(runtime.Store, svc.Engine).RunOne(ctx); err != nil || !ran {
		t.Fatal(ran, err)
	}
	if result, err := runtime.Store.GetJob(ctx, job.ID); err != nil || result.State != domain.Succeeded {
		t.Fatal(result, err)
	}
	profile, err := runtime.Store.CreateBackupProfile(ctx, store.BackupProfile{Name: "capacity", SourceID: "sample", TargetVolumeID: volumeID, Enabled: true}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	c, _, err := operationalRoutes(runtime, svc)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(settings.StateDir, "simulator/small/media.json"))
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("POST", "/api/v1/backup-profiles/"+profile.ID+"/plan", strings.NewReader("{}"))
	request.Header.Set("Content-Type", "application/json")
	request.SetPathValue("id", profile.ID)
	_, err = c.plan(httptest.NewRecorder(), request)
	if !errors.Is(err, engine.ErrCapacity) {
		t.Fatalf("oversize preview accepted: %v", err)
	}
	response := httptest.NewRecorder()
	fail(response, request, err)
	if response.Code != 409 || !strings.Contains(response.Body.String(), "CAPACITY_ESTIMATE_EXCEEDED") {
		t.Fatal(response.Code, response.Body.String())
	}
	if err = c.checkBackupCapacity(ctx, volumeID, 1); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(filepath.Join(settings.StateDir, "simulator/small/media.json"))
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("preview changed media inventory", err)
	}
	lease, err = runtime.Drive.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	reader, err := lease.OpenReader(ctx)
	if err != nil {
		t.Fatal(err)
	}
	label, _, readErr := media.ReadVolume(media.NewFileReader(ctx, reader))
	if err = errors.Join(readErr, reader.Close()); err != nil || label.VolumeID != volumeID {
		t.Fatal(label.VolumeID, err)
	}
	// Another lease's position must remain unchanged when preview finds it busy.
	if err = c.checkBackupCapacity(ctx, volumeID, 1<<30); err != nil {
		t.Fatal(err)
	}
	reader, err = lease.OpenReader(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, kind, readErr := reader.ReadRecord(ctx, make([]byte, tape.RecordBytes))
	if err = errors.Join(readErr, reader.Close(), lease.Close()); err != nil || kind != tape.EOD {
		t.Fatal(kind, err)
	}
	otherID := uuid.NewString()
	if err = runtime.Store.CreateVolume(ctx, store.Volume{ID: otherID, Kind: "MANAGED", Label: "Offline target", State: domain.BlankCandidate}); err != nil {
		t.Fatal(err)
	}
	if err = c.checkBackupCapacity(ctx, otherID, 1<<30); err != nil {
		t.Fatal("wrong cartridge capacity applied", err)
	}
	lease, err = runtime.Drive.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = errors.Join(lease.Unload(ctx), lease.Close()); err != nil {
		t.Fatal(err)
	}
	if err = c.checkBackupCapacity(ctx, volumeID, 1<<30); err != nil {
		t.Fatal("offline preview blocked", err)
	}
	request = httptest.NewRequest("POST", "/api/v1/backup-profiles/"+profile.ID+"/plan", strings.NewReader("{}"))
	request.Header.Set("Content-Type", "application/json")
	request.SetPathValue("id", profile.ID)
	if _, err = c.plan(httptest.NewRecorder(), request); err != nil {
		t.Fatal("offline source preview should remain available", err)
	}
}
