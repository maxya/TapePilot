package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/maxya/TapePilot/internal/physicalobs"
	linux "github.com/maxya/TapePilot/internal/tape/linux"
)

func TestPublishedPhysicalObservationRoute(t *testing.T) {
	state := t.TempDir()
	if err := os.Chmod(state, 0700); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	RegisterPhysicalObservation(mux, state)
	get := func() *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/physical/last-observation", nil))
		return w
	}
	if w := get(); w.Code != 404 {
		t.Fatal(w.Code, w.Body.String())
	}
	report := linux.Report{Identity: linux.Identity{StableID: "synthetic"}, Status: linux.Status{Online: true, WriteProtected: true}, ProfileFingerprint: strings.Repeat("a", 64)}
	if err := physicalobs.Publish(state, report, time.Now()); err != nil {
		t.Fatal(err)
	}
	w := get()
	var o physicalobs.Observation
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &o) != nil || o.Source != physicalobs.Source || o.Report.Identity.StableID != "synthetic" {
		t.Fatal(w.Code, w.Body.String())
	}
}
