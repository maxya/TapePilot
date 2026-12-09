package api

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"

	"github.com/maxya/TapePilot/internal/app"
	"github.com/maxya/TapePilot/internal/config"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/store"
)

func TestJobHistoryHTTPPaginationAndOldStateFilter(t *testing.T) {
	ctx := context.Background()
	settings := config.Default()
	settings.StateDir = filepath.Join(t.TempDir(), "state")
	runtime, err := app.Open(ctx, settings)
	if err != nil {
		t.Fatal(err)
	}
	defer runtime.Store.Close()
	old, err := runtime.Store.Enqueue(ctx, store.Job{Kind: domain.Inspect})
	if err != nil {
		t.Fatal(err)
	}
	if err = runtime.Store.RequestCancel(ctx, old.ID); err != nil {
		t.Fatal(err)
	}
	for index := 0; index < 121; index++ {
		if _, err = runtime.Store.Enqueue(ctx, store.Job{Kind: domain.Inspect}); err != nil {
			t.Fatal(err)
		}
	}
	handler, err := newMachine(runtime, runtime.Services())
	if err != nil {
		t.Fatal(err)
	}
	request := func(query string, want int) (*httptest.ResponseRecorder, []store.Job) {
		t.Helper()
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/jobs"+query, nil))
		if w.Code != want {
			t.Fatal(query, w.Code, w.Body.String())
		}
		var rows []store.Job
		if want == 200 {
			if err := json.Unmarshal(w.Body.Bytes(), &rows); err != nil {
				t.Fatal(err)
			}
		}
		return w, rows
	}
	_, recent := request("", 200)
	if len(recent) != 100 {
		t.Fatal(len(recent))
	}
	_, oldFiltered := request("?state=CANCELLED", 200)
	if len(oldFiltered) != 1 || oldFiltered[0].ID != old.ID {
		t.Fatal(oldFiltered)
	}
	seen := map[string]bool{}
	cursor := ""
	for {
		w, rows := request("?limit=17&cursor="+url.QueryEscape(cursor), 200)
		for _, job := range rows {
			if seen[job.ID] {
				t.Fatal("duplicate job", job.ID)
			}
			seen[job.ID] = true
		}
		cursor = w.Header().Get("X-Next-Cursor")
		if cursor == "" {
			break
		}
	}
	if len(seen) != 122 {
		t.Fatal("missing history", len(seen))
	}
	for _, query := range []string{"?limit=0", "?limit=501", "?state=invalid", "?cursor=invalid"} {
		request(query, 400)
	}
}
