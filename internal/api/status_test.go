package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/maxya/TapePilot/internal/app"
	"github.com/maxya/TapePilot/internal/config"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/notify"
	"github.com/maxya/TapePilot/internal/progress"
	"github.com/maxya/TapePilot/internal/store"
)

func statusRuntime(t *testing.T) *app.Runtime {
	t.Helper()
	c := config.Default()
	c.StateDir = filepath.Join(t.TempDir(), "state")
	r, err := app.Open(context.Background(), c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Store.Close() })
	return r
}
func TestJobSnapshotIncludesPersistedProgressAndRejectsMissingJob(t *testing.T) {
	r := statusRuntime(t)
	ctx := context.Background()
	j, err := r.Store.Enqueue(ctx, store.Job{ID: uuid.NewString(), Kind: domain.Inspect, Options: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	if err = r.Store.SaveProgress(ctx, progress.Snapshot{JobID: j.ID, Phase: progress.Readback, StartedAt: now, SampledAt: now, ReadbackBytes: 1024}); err != nil {
		t.Fatal(err)
	}
	c := &console{r: r}
	snapshot, err := c.snapshot(ctx, j.ID)
	if err != nil || snapshot.Job.ID != j.ID || snapshot.Progress == nil || snapshot.Progress.ReadbackBytes != 1024 || snapshot.Publication != nil {
		t.Fatal(snapshot, err)
	}
	if _, err = c.snapshot(ctx, uuid.NewString()); !errors.Is(err, store.ErrNotFound) {
		t.Fatal(err)
	}
	machine, err := newMachine(r, r.Services())
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	machine.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/jobs/"+j.ID+"/snapshot", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"readback_bytes":1024`) {
		t.Fatal(w.Code, w.Body.String())
	}
	browser, err := NewConsole(r, r.Services())
	if err != nil {
		t.Fatal(err)
	}
	w = httptest.NewRecorder()
	browser.ServeHTTP(w, httptest.NewRequest("GET", r.Settings.PublicOrigin+"/api/v1/jobs/"+j.ID+"/snapshot", nil))
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}
func TestScheduleStatusDistinguishesNoRunAndBlockedSlot(t *testing.T) {
	r := statusRuntime(t)
	ctx := context.Background()
	volume := store.Volume{ID: uuid.NewString(), Kind: "MANAGED", State: domain.Unclassified, Label: "Synthetic"}
	if err := r.Store.CreateVolume(ctx, volume); err != nil {
		t.Fatal(err)
	}
	p, err := r.Store.CreateBackupProfile(ctx, store.BackupProfile{Name: "Test", SourceID: "source", TargetVolumeID: volume.ID, Enabled: true}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	s, err := r.Store.CreateSchedule(ctx, store.Schedule{ProfileID: p.ID, Cadence: "daily", Timezone: "UTC", LocalTime: "12:00", Enabled: true}, "admin")
	if err != nil {
		t.Fatal(err)
	}
	out, err := describeSchedule(ctx, r, s, time.Now().UTC())
	if err != nil || out.TargetVolumeID != volume.ID || out.NextRunAt == nil || out.LastOutcome != "" {
		t.Fatal(out, err)
	}
	s.LastSlot = "2026-11-25T12:00"
	out, err = describeSchedule(ctx, r, s, time.Now().UTC())
	if err != nil || out.LastOutcome != "ACTION_REQUIRED" {
		t.Fatal(out, err)
	}
	j, err := r.Store.Enqueue(ctx, store.Job{ID: uuid.NewString(), Kind: domain.Verify, VolumeID: volume.ID, Options: json.RawMessage(`{}`), DedupeKey: "schedule:" + s.ID + ":" + s.LastSlot})
	if err != nil {
		t.Fatal(err)
	}
	out, err = describeSchedule(ctx, r, s, time.Now().UTC())
	if err != nil || out.LastJobID != j.ID || out.LastOutcome != "QUEUED" {
		t.Fatal(out, err)
	}
}
func TestEmailTestUsesFixedSettingsAndSharedCooldown(t *testing.T) {
	r := statusRuntime(t)
	c := &console{r: r}
	request := func(body string) *http.Request {
		q := httptest.NewRequest("POST", "/api/v1/system/email/test", strings.NewReader(body))
		q.Header.Set("Content-Type", "application/json")
		return q
	}
	calls := 0
	send := func(ctx context.Context, settings notify.Config, m notify.Message) (notify.Result, error) {
		calls++
		if settings.To != "operator@example.invalid" || m.Code != "SMTP_TEST" || m.ID < 1 {
			t.Fatal(settings, m)
		}
		return notify.Result{Accepted: true}, nil
	}
	if _, err := c.sendSMTPTest(httptest.NewRecorder(), request(`{}`), send); !errors.Is(err, store.ErrConflict) || calls != 0 {
		t.Fatal(err, calls)
	}
	r.Settings.SMTP = &notify.Config{Host: "relay.example.invalid", Port: 465, From: "sender@example.invalid", To: "operator@example.invalid"}
	if _, err := c.sendSMTPTest(httptest.NewRecorder(), request(`{"to":"attacker@example.invalid"}`), send); !errors.Is(err, ErrInput) || calls != 0 {
		t.Fatal(err, calls)
	}
	if _, err := c.sendSMTPTest(httptest.NewRecorder(), request(`{}`), send); err != nil || calls != 1 {
		t.Fatal(err, calls)
	}
	if _, err := c.sendSMTPTest(httptest.NewRecorder(), request(`{}`), send); !errors.Is(err, store.ErrConflict) || calls != 1 {
		t.Fatal(err, calls)
	}
	audit, err := r.Store.ListAudit(context.Background(), 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(audit)
	if !strings.Contains(string(raw), "SMTP_TEST_ACCEPTED") {
		t.Fatal(string(raw))
	}
}

func TestEmailTestRouteRequiresAuthenticationAndDisabledConfiguration(t *testing.T) {
	r := statusRuntime(t)
	browser, machine, err := NewInterfaces(r, r.Services())
	if err != nil {
		t.Fatal(err)
	}
	guest := httptest.NewRecorder()
	browser.ServeHTTP(guest, httptest.NewRequest("GET", r.Settings.PublicOrigin+"/api/v1/auth/session", nil))
	var session struct {
		CSRF string `json:"csrf_token"`
	}
	if err := json.Unmarshal(guest.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	q := httptest.NewRequest("POST", r.Settings.PublicOrigin+"/api/v1/system/email/test", strings.NewReader(`{}`))
	q.Header.Set("Content-Type", "application/json")
	q.Header.Set("Origin", r.Settings.PublicOrigin)
	q.Header.Set("X-CSRF-Token", session.CSRF)
	q.AddCookie(guest.Result().Cookies()[0])
	w := httptest.NewRecorder()
	browser.ServeHTTP(w, q)
	if w.Code != 401 {
		t.Fatal(w.Code, w.Body.String())
	}
	q = httptest.NewRequest("POST", "/api/v1/system/email/test", strings.NewReader(`{}`))
	q.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	machine.ServeHTTP(w, q)
	if w.Code != 409 {
		t.Fatal(w.Code, w.Body.String())
	}
}
