package api

import (
	"context"
	"errors"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/progress"
	"github.com/maxya/TapePilot/internal/store"
)

type jobSnapshot struct {
	Job         store.Job                 `json:"job"`
	Progress    *progress.Snapshot        `json:"progress"`
	Publication *store.RestorePublication `json:"publication,omitempty"`
}

func (c *console) snapshot(ctx context.Context, id string) (jobSnapshot, error) {
	j, err := c.r.Store.GetJob(ctx, id)
	out := jobSnapshot{Job: j}
	if err != nil {
		return out, err
	}
	p, err := c.r.Store.Progress(ctx, id)
	if err == nil {
		out.Progress = &p
	} else if !errors.Is(err, store.ErrNotFound) {
		return out, err
	}
	if j.Kind == domain.Restore && j.State == domain.Succeeded {
		publication, err := c.r.Store.RestorePublication(ctx, id)
		if err != nil {
			return out, err
		}
		out.Publication = &publication
	}
	return out, nil
}
