package api

import (
	"context"
	"errors"
	"time"

	"github.com/maxya/TapePilot/internal/app"
	"github.com/maxya/TapePilot/internal/schedule"
	"github.com/maxya/TapePilot/internal/store"
)

type scheduleStatus struct {
	store.Schedule
	TargetVolumeID string  `json:"target_volume_id"`
	NextRunAt      *string `json:"next_run_at"`
	LastOutcome    string  `json:"last_outcome"`
	LastJobID      string  `json:"last_job_id"`
}

func describeSchedule(ctx context.Context, runtime *app.Runtime, s store.Schedule, now time.Time) (scheduleStatus, error) {
	out := scheduleStatus{Schedule: s}
	p, err := runtime.Store.BackupProfile(ctx, s.ProfileID)
	if err != nil {
		return out, err
	}
	out.TargetVolumeID = p.TargetVolumeID
	next, ok, err := schedule.Next(s, now)
	if err != nil {
		return out, err
	}
	if ok {
		at := next.DueAt.UTC().Format(time.RFC3339Nano)
		out.NextRunAt = &at
	}
	if s.LastSlot != "" {
		job, err := runtime.Store.ScheduleJob(ctx, s.ID, s.LastSlot)
		if errors.Is(err, store.ErrNotFound) {
			out.LastOutcome = "ACTION_REQUIRED"
		} else if err != nil {
			return out, err
		} else {
			out.LastOutcome = string(job.State)
			out.LastJobID = job.ID
		}
	}
	return out, nil
}
