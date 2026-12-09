package api

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/maxya/TapePilot/internal/app"
	"github.com/maxya/TapePilot/internal/auth"
	"github.com/maxya/TapePilot/internal/config"
	"github.com/maxya/TapePilot/internal/lanapi"
	"github.com/maxya/TapePilot/internal/store"
)

func TestMachineConsoleTLSMutationsAndBrowserSeparation(t *testing.T) {
	settings := config.Default()
	settings.StateDir = filepath.Join(t.TempDir(), "state")
	runtime, err := app.Open(context.Background(), settings)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Store.Close()
	services := runtime.Services()
	machine, err := newMachine(runtime, services)
	if err != nil {
		t.Fatal(err)
	}
	token := base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("f", 32)))
	if len(token) != 43 {
		t.Fatal("invalid fixture")
	}
	digest := sha256.Sum256([]byte(token))
	cfg := lanapi.Config{AllowedClientIP: "127.0.0.1", TokenSHA256: hex.EncodeToString(digest[:])}
	server := httptest.NewTLSServer(cfg.Wrap(machine))
	defer server.Close()
	request := func(method, path, body, credential string, want int) []byte {
		t.Helper()
		req, e := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if e != nil {
			t.Fatal(e)
		}
		if credential != "" {
			req.Header.Set("Authorization", "Bearer "+credential)
		}
		req.Header.Set("Content-Type", "application/json")
		response, e := server.Client().Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer response.Body.Close()
		raw, e := io.ReadAll(response.Body)
		if e != nil {
			t.Fatal(e)
		}
		if response.StatusCode != want {
			t.Fatal(method, path, response.StatusCode, string(raw))
		}
		return raw
	}
	request("GET", "/api/v1/health", "", "", 401)
	request("POST", "/api/v1/volumes", `{"label":"Token owned fixture","location":"Lab"}`, "", 401)
	var volume store.Volume
	if err = json.Unmarshal(request("POST", "/api/v1/volumes", `{"label":"Token owned fixture","location":"Lab"}`, token, 201), &volume); err != nil {
		t.Fatal(err)
	}
	request("GET", "/api/v1/volumes/"+volume.ID, "", token, 200)
	for _, path := range []string{"/", "/api/v1/auth/session", "/api/v1/auth/login", "/api/v1/jobs/" + uuid.NewString() + "/stream", "/api/v1/initialize", "/api/v1/enroll"} {
		request("GET", path, "", token, 404)
	}
	request("POST", "/api/v1/volumes", `{"label":"Bad source","location":"Lab","path":"/etc"}`, token, 400)
	browser, err := NewConsole(runtime, services)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("GET", settings.PublicOrigin+"/api/v1/volumes", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	browser.ServeHTTP(w, req)
	if w.Code != 401 {
		t.Fatal("machine token bypassed browser session", w.Code)
	}
}

func TestInterfacesSharePlanningAndExportGates(t *testing.T) {
	settings := config.Default()
	settings.PublicOrigin = "http://localhost:8787"
	settings.StateDir = filepath.Join(t.TempDir(), "state")
	runtime, err := app.Open(context.Background(), settings)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Store.Close()
	c, routes, err := operationalRoutes(runtime, runtime.Services())
	if err != nil {
		t.Fatal(err)
	}
	browser, machine := c.interfaces(routes)
	if err = auth.Bootstrap(context.Background(), runtime.Store, "fixture-private-password-1234"); err != nil {
		t.Fatal(err)
	}
	anonymous := operationsRequest(browser, "GET", "/api/v1/auth/session", "", nil, "")
	var session struct {
		CSRF string `json:"csrf_token"`
	}
	if err = json.Unmarshal(anonymous.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	login := operationsRequest(browser, "POST", "/api/v1/auth/login", `{"password":"fixture-private-password-1234"}`, anonymous.Result().Cookies()[0], session.CSRF)
	if login.Code != 200 {
		t.Fatal(login.Code)
	}
	if err = json.Unmarshal(login.Body.Bytes(), &session); err != nil {
		t.Fatal(err)
	}
	cookie := login.Result().Cookies()[0]
	// Occupied process slots represent work started on either interface. Both
	// authenticated entry points must reject additional work before validation.
	for i := 0; i < cap(c.expensive); i++ {
		c.expensive <- struct{}{}
	}
	c.exportSlot <- struct{}{}
	for _, path := range []string{"/api/v1/restores/plan", "/api/v1/exports"} {
		browserResult := operationsRequest(browser, "POST", path, `{}`, cookie, session.CSRF)
		q := httptest.NewRequest("POST", path, strings.NewReader(`{}`))
		q.Header.Set("Content-Type", "application/json")
		machineResult := httptest.NewRecorder()
		machine.ServeHTTP(machineResult, q)
		if browserResult.Code != 409 || machineResult.Code != 409 {
			t.Fatal(path, browserResult.Code, machineResult.Code)
		}
	}
}
