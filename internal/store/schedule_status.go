package store

import (
	"context"
	"github.com/google/uuid"
)

// ScheduleJob reads the job for the last consumed slot. A consumed slot without
// a job represents an action-required block, rather than an unrelated profile run.
func (s *Store) ScheduleJob(ctx context.Context, scheduleID, slot string) (Job, error) {
	if _, err := uuid.Parse(scheduleID); err != nil || len(slot) != 16 {
		return Job{}, ErrOperations
	}
	return scanJob(s.db.QueryRowContext(ctx, "SELECT "+jobColumns+" FROM jobs WHERE dedupe_key=?", "schedule:"+scheduleID+":"+slot))
}
