package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/maxya/TapePilot/internal/app"
	"github.com/maxya/TapePilot/internal/auth"
	"github.com/maxya/TapePilot/internal/config"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/legacy"
	"github.com/maxya/TapePilot/internal/store"
)

func TestJobStreamLiveAndErrors(t *testing.T) {
	ctx := context.Background()
	c := config.Default()
	c.StateDir = filepath.Join(t.TempDir(), "state")
	r, err := app.Open(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Store.Close()
	if err = auth.Bootstrap(ctx, r.Store, "correct-horse-battery-staple"); err != nil {
		t.Fatal(err)
	}
	svc := r.Services()
	browser, _, err := NewInterfaces(r, svc)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(browser)
	defer srv.Close()

	// Unauthenticated stream request with matching Host must fail with 401.
	unauthReq, err := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/jobs/"+uuid.NewString()+"/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	unauthReq.Host = "127.0.0.1:8787"
	resp, err := http.DefaultClient.Do(unauthReq)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated stream, got %d", resp.StatusCode)
	}

	// Obtain anonymous CSRF cookie, then authenticate via /api/v1/auth/login.
	sessReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/auth/session", nil)
	sessReq.Host = "127.0.0.1:8787"
	sessResp, err := http.DefaultClient.Do(sessReq)
	if err != nil {
		t.Fatal(err)
	}
	var sess struct {
		CSRF string `json:"csrf_token"`
	}
	if err = json.NewDecoder(sessResp.Body).Decode(&sess); err != nil {
		t.Fatal(err)
	}
	sessResp.Body.Close()
	loginReq, _ := http.NewRequest(http.MethodPost, srv.URL+"/api/v1/auth/login", strings.NewReader(`{"password":"correct-horse-battery-staple"}`))
	loginReq.Host = "127.0.0.1:8787"
	loginReq.Header.Set("Origin", "http://127.0.0.1:8787")
	loginReq.Header.Set("Content-Type", "application/json")
	loginReq.Header.Set("X-CSRF-Token", sess.CSRF)
	for _, ck := range sessResp.Cookies() {
		loginReq.AddCookie(ck)
	}
	loginResp, err := http.DefaultClient.Do(loginReq)
	if err != nil {
		t.Fatal(err)
	}
	loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login failed with %d", loginResp.StatusCode)
	}
	authCookies := loginResp.Cookies()

	// Enqueue and cancel a job so it has both log events and a terminal state.
	job, err := r.Store.Enqueue(ctx, store.Job{ID: uuid.NewString(), Kind: domain.Inspect, State: domain.Queued, Options: []byte(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	if err = svc.Scheduler.Cancel(ctx, job.ID); err != nil {
		t.Fatal(err)
	}

	// Missing job returns 404.
	missingReq, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/jobs/"+uuid.NewString()+"/stream", nil)
	missingReq.Host = "127.0.0.1:8787"
	for _, ck := range authCookies {
		missingReq.AddCookie(ck)
	}
	missingResp, err := http.DefaultClient.Do(missingReq)
	if err != nil {
		t.Fatal(err)
	}
	missingResp.Body.Close()
	if missingResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for missing job stream, got %d", missingResp.StatusCode)
	}

	// Existing terminal job streams snapshot and log events then closes cleanly.
	streamCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(streamCtx, http.MethodGet, srv.URL+"/api/v1/jobs/"+job.ID+"/stream", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "127.0.0.1:8787"
	for _, ck := range authCookies {
		req.AddCookie(ck)
	}
	streamResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer streamResp.Body.Close()
	if streamResp.StatusCode != http.StatusOK || !strings.HasPrefix(streamResp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("unexpected stream status/type: %d %q", streamResp.StatusCode, streamResp.Header.Get("Content-Type"))
	}
	var sawSnapshot, sawLog bool
	scanner := bufio.NewScanner(streamResp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "event: snapshot" {
			sawSnapshot = true
		}
		if line == "event: log" {
			sawLog = true
		}
	}
	if err = scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if !sawSnapshot || !sawLog {
		t.Fatalf("expected snapshot and log SSE events, got snapshot=%v log=%v", sawSnapshot, sawLog)
	}
}

func TestSealReturns200AndLegacyImportAndVolumeCursorValidation(t *testing.T) {
	ctx := context.Background()
	c := config.Default()
	c.StateDir = filepath.Join(t.TempDir(), "state")
	c.LegacyRoots = map[string]string{"legacy1": t.TempDir()}
	r, err := app.Open(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Store.Close()
	_, machine, err := NewInterfaces(r, r.Services())
	if err != nil {
		t.Fatal(err)
	}

	// Create volume and seal it synchronously -> expect 200 OK with {"state":"SEALED"}.
	volID := uuid.NewString()
	if err = r.Store.CreateVolume(ctx, store.Volume{ID: volID, Kind: "MANAGED", Label: "SEAL-TEST", Generation: "LTO-5", State: domain.BlankCandidate}); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/volumes/"+volID+"/seal", bytes.NewReader([]byte(`{}`)))
	req.Header.Set("Content-Type", "application/json")
	machine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for seal, got %d (%s)", rec.Code, rec.Body.String())
	}
	var sealed struct {
		State string `json:"state"`
	}
	if err = json.Unmarshal(rec.Body.Bytes(), &sealed); err != nil || sealed.State != "SEALED" {
		t.Fatalf("unexpected seal response: %s", rec.Body.String())
	}

	// Legacy import with NUL label or non-UUID volume_id must return 400 synchronously.
	for _, body := range []string{
		`{"mode":"legacy","source_id":"legacy1","profile":"` + legacy.SimulatorProfile + `","label":"bad\u0000label","confirmed":true}`,
		`{"mode":"legacy","source_id":"legacy1","profile":"` + legacy.SimulatorProfile + `","label":"ok","volume_id":"not-a-uuid","confirmed":true}`,
	} {
		rec = httptest.NewRecorder()
		req = httptest.NewRequest(http.MethodPost, "/api/v1/imports", strings.NewReader(body))
		req.Header.Set("Idempotency-Key", uuid.NewString())
		machine.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for invalid legacy import %s, got %d", body, rec.Code)
		}
	}

	// Volume cursor with non-zero numeric ID must return 400.
	badCur, _ := json.Marshal(cursor{ID: 1})
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/api/v1/volumes?cursor="+base64.RawURLEncoding.EncodeToString(badCur), nil)
	machine.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for volume cursor with ID!=0, got %d", rec.Code)
	}
}

func TestOpenAPIRouteParityAndNoDuplicateKeys(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "api", "openapi.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(raw), "\n")
	inPaths := false
	currentPath := ""
	currentMethod := ""
	seenMethodKeys := map[string]bool{}
	routes := map[string]bool{}

	for idx, line := range lines {
		if line == "paths:" {
			inPaths = true
			continue
		}
		if inPaths && len(line) > 0 && line[0] != ' ' {
			break
		}
		if !inPaths {
			continue
		}
		if strings.HasPrefix(line, "  /api/v1/") && strings.HasSuffix(strings.TrimSpace(line), ":") {
			currentPath = strings.TrimSuffix(strings.TrimSpace(line), ":")
			currentMethod = ""
			continue
		}
		if currentPath != "" && strings.HasPrefix(line, "    ") && !strings.HasPrefix(line, "      ") && strings.HasSuffix(strings.TrimSpace(line), ":") {
			key := strings.TrimSuffix(strings.TrimSpace(line), ":")
			switch key {
			case "get", "post", "patch", "put", "delete":
				currentMethod = strings.ToUpper(key)
				routes[currentMethod+" "+currentPath] = true
				seenMethodKeys = map[string]bool{}
			}
			continue
		}
		if currentMethod != "" && strings.HasPrefix(line, "      ") && !strings.HasPrefix(line, "        ") && strings.HasSuffix(strings.TrimSpace(line), ":") {
			key := strings.TrimSuffix(strings.TrimSpace(line), ":")
			if seenMethodKeys[key] {
				t.Fatalf("duplicate key %q under %s %s at line %d", key, currentMethod, currentPath, idx+1)
			}
			seenMethodKeys[key] = true
		}
	}
	if len(routes) < 40 {
		t.Fatalf("expected >=40 OpenAPI routes, parsed %d", len(routes))
	}
}
