package api

import (
	"errors"
	"github.com/maxya/TapePilot/internal/progress"
	"github.com/maxya/TapePilot/internal/store"
	"net/http"
)

func (c *console) dashboard(_ http.ResponseWriter, r *http.Request) (any, error) {
	d, err := c.r.Store.Dashboard(r.Context())
	if err != nil {
		return nil, err
	}
	var sample *progress.Snapshot
	if d.ActiveJobID != "" {
		p, err := c.r.Store.Progress(r.Context(), d.ActiveJobID)
		if err == nil {
			sample = &p
		} else if !errors.Is(err, store.ErrNotFound) {
			return nil, err
		}
	}
	return struct {
		store.Dashboard
		Progress *progress.Snapshot `json:"progress"`
	}{d, sample}, nil
}
