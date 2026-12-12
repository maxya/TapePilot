package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/maxya/TapePilot/internal/app"
	"github.com/maxya/TapePilot/internal/auth"
	"github.com/maxya/TapePilot/internal/config"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/store"
)

func operationsRequest(h http.Handler, method, path, raw string, cookie *http.Cookie, csrf string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "http://localhost:8787"+path, strings.NewReader(raw))
	req.RemoteAddr = "127.0.0.1:2222"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://localhost:8787")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	result := httptest.NewRecorder()
	h.ServeHTTP(result, req)
	return result
}
func TestOperationsAuthenticatedProfileScheduleAndInbox(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	db, e := store.Open(ctx, dir)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	if e = auth.Bootstrap(ctx, db, "synthetic-only-password-123"); e != nil {
		t.Fatal(e)
	}
	runtime := &app.Runtime{Store: db, Settings: config.Settings{Sources: map[string]string{"synthetic": t.TempDir()}}}
	mux := http.NewServeMux()
	RegisterOperations(mux, runtime)
	guard, e := auth.New(db, "http://localhost:8787")
	if e != nil {
		t.Fatal(e)
	}
	handler := guard.Wrap(mux)
	if w := operationsRequest(handler, "GET", "/api/v1/backup-profiles", "", nil, ""); w.Code != 401 {
		t.Fatal("profile visible without session", w.Code)
	}
	anonymous := operationsRequest(handler, "GET", "/api/v1/auth/session", "", nil, "")
	var session struct {
		CSRF string `json:"csrf_token"`
	}
	if e = json.Unmarshal(anonymous.Body.Bytes(), &session); e != nil {
		t.Fatal(e)
	}
	login := operationsRequest(handler, "POST", "/api/v1/auth/login", `{"password":"synthetic-only-password-123"}`, anonymous.Result().Cookies()[0], session.CSRF)
	if login.Code != 200 {
		t.Fatal(login.Code, login.Body.String())
	}
	if e = json.Unmarshal(login.Body.Bytes(), &session); e != nil {
		t.Fatal(e)
	}
	cookie := login.Result().Cookies()[0]
	target := uuid.NewString()
	if e = db.CreateVolume(ctx, store.Volume{ID: target, Kind: "MANAGED", State: domain.BlankCandidate, Label: "Synthetic target"}); e != nil {
		t.Fatal(e)
	}
	request := `{"name":"Example","source_id":"synthetic","relative_selection":"data","exclusions":[],"target_volume_id":"` + target + `","enabled":true}`
	if w := operationsRequest(handler, "POST", "/api/v1/backup-profiles", request, cookie, ""); w.Code != 403 {
		t.Fatal("CSRF bypass", w.Code)
	}
	if w := operationsRequest(handler, "POST", "/api/v1/backup-profiles", strings.Replace(request, "synthetic", "unknown", 1), cookie, session.CSRF); w.Code != 400 {
		t.Fatal("unknown source accepted", w.Code)
	}
	result := operationsRequest(handler, "POST", "/api/v1/backup-profiles", request, cookie, session.CSRF)
	if result.Code != 201 {
		t.Fatal(result.Code, result.Body.String())
	}
	var profile store.BackupProfile
	if e = json.Unmarshal(result.Body.Bytes(), &profile); e != nil {
		t.Fatal(e)
	}
	patch := operationsRequest(handler, "PATCH", "/api/v1/backup-profiles/"+profile.ID, `{"revision":1,"name":"Updated"}`, cookie, session.CSRF)
	if patch.Code != 200 {
		t.Fatal(patch.Code, patch.Body.String())
	}
	if w := operationsRequest(handler, "PATCH", "/api/v1/backup-profiles/"+profile.ID, `{"revision":1,"enabled":false}`, cookie, session.CSRF); w.Code != 409 {
		t.Fatal("stale profile revision accepted", w.Code)
	}
	scheduleJSON := `{"profile_id":"` + profile.ID + `","cadence":"daily","timezone":"America/Chicago","local_time":"02:30","weekday":0,"enabled":true}`
	created := operationsRequest(handler, "POST", "/api/v1/schedules", scheduleJSON, cookie, session.CSRF)
	if created.Code != 201 {
		t.Fatal(created.Code, created.Body.String())
	}
	verify := operationsRequest(handler, "POST", "/api/v1/schedules", strings.Replace(scheduleJSON, "{", `{"operation":"VERIFY",`, 1), cookie, session.CSRF)
	var scheduled store.Schedule
	if verify.Code != 201 || json.Unmarshal(verify.Body.Bytes(), &scheduled) != nil || scheduled.Operation != domain.Verify {
		t.Fatal(verify.Code, verify.Body.String())
	}
	for _, tc := range []struct {
		method, path, data string
		status             int
	}{
		{"POST", "/api/v1/schedules", strings.Replace(scheduleJSON, "{", `{"operation":"",`, 1), 400},
		{"POST", "/api/v1/schedules", strings.Replace(scheduleJSON, profile.ID, uuid.NewString(), 1), 404},
		{"PATCH", "/api/v1/schedules/" + scheduled.ID, `{"revision":1,"operation":""}`, 400},
		{"PATCH", "/api/v1/schedules/" + scheduled.ID, `{"revision":1,"profile_id":"` + uuid.NewString() + `"}`, 404},
	} {
		if w := operationsRequest(handler, tc.method, tc.path, tc.data, cookie, session.CSRF); w.Code != tc.status {
			t.Errorf("%s %s got %d want %d", tc.method, tc.path, w.Code, tc.status)
		}
	}
	if current, err := db.Schedule(ctx, scheduled.ID); err != nil || current.Operation != domain.Verify || current.Revision != 1 {
		t.Error("invalid edit changed verification schedule", current, err)
	}
	if w := operationsRequest(handler, "POST", "/api/v1/schedules", strings.Replace(scheduleJSON, "America/Chicago", "Local", 1), cookie, session.CSRF); w.Code != 400 {
		t.Fatal("host timezone accepted", w.Code)
	}
	job, e := db.Enqueue(ctx, store.Job{Kind: domain.Inspect})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = db.Claim(ctx); e != nil {
		t.Fatal(e)
	}
	if e = db.FinishExecution(ctx, job.ID, errors.New("synthetic failure")); e != nil {
		t.Fatal(e)
	}
	inbox := operationsRequest(handler, "GET", "/api/v1/notifications", "", cookie, "")
	if inbox.Code != 200 {
		t.Fatal(inbox.Code, inbox.Body.String())
	}
	var notifications []store.Notification
	if e = json.Unmarshal(inbox.Body.Bytes(), &notifications); e != nil || len(notifications) == 0 {
		t.Fatal("failure notification missing", e)
	}
	readPath := "/api/v1/notifications/" + strconv.FormatInt(notifications[0].ID, 10) + "/read"
	if w := operationsRequest(handler, "POST", readPath, `{}`, cookie, session.CSRF); w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	audit := operationsRequest(handler, "GET", "/api/v1/audit", "", cookie, "")
	if audit.Code != 200 {
		t.Fatal(audit.Code)
	}
	var entries []store.AuditEntry
	if e = json.Unmarshal(audit.Body.Bytes(), &entries); e != nil {
		t.Fatal(e)
	}
	found := false
	for _, a := range entries {
		if a.Action == "AUTH_LOGIN_SUCCEEDED" {
			found = true
		}
	}
	if !found {
		t.Fatal("login audit absent")
	}
	if w := operationsRequest(handler, "GET", "/api/v1/audit?limit=1&limit=200", "", cookie, ""); w.Code != 400 {
		t.Fatal("duplicate query parameter accepted")
	}
	for _, path := range []string{"/api/v1/audit", "/api/v1/notifications"} {
		if w := operationsRequest(handler, "GET", path+"?before=0&after=0", "", cookie, ""); w.Code != 400 {
			t.Error("conflicting cursors accepted")
		}
	}
	cursor := "0"
	for i := len(entries) - 1; i >= 0; i-- {
		w := operationsRequest(handler, "GET", "/api/v1/audit?before="+cursor+"&limit=1", "", cookie, "")
		var page []store.AuditEntry
		if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &page) != nil || len(page) != 1 || page[0] != entries[i] {
			t.Fatal("incorrect newest-first page", w.Code, page)
		}
		cursor = strconv.FormatInt(page[0].ID, 10)
	}
	w := operationsRequest(handler, "GET", "/api/v1/notifications?before="+strconv.FormatInt(notifications[0].ID, 10), "", cookie, "")
	if w.Code != 200 || strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatal("notification cursor was not exclusive", w.Code)
	}
}
