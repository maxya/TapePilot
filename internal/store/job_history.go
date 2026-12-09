package store

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/maxya/TapePilot/internal/domain"
)

type JobQuery struct {
	State                     domain.State
	BeforeCreatedAt, BeforeID string
	Limit                     int
}

// SearchJobs pages newest first using a stable timestamp and UUID boundary.
// The query always filters in SQLite before applying the bounded page size.
func (s *Store) SearchJobs(ctx context.Context, q JobQuery) ([]Job, error) {
	switch q.State {
	case "", domain.Queued, domain.Preflight, domain.WaitingMedia, domain.Running, domain.Verifying, domain.Succeeded, domain.Failed, domain.CancelRequested, domain.Cancelled, domain.RecoveryRequired:
	default:
		return nil, ErrOperations
	}
	clauses := []string{"1=1"}
	args := []any{}
	if q.State != "" {
		clauses = append(clauses, "state=?")
		args = append(args, q.State)
	}
	if q.BeforeCreatedAt != "" || q.BeforeID != "" {
		instant, err := catalogInstant(q.BeforeCreatedAt)
		if err != nil {
			return nil, ErrOperations
		}
		if _, err = uuid.Parse(q.BeforeID); err != nil {
			return nil, ErrOperations
		}
		clauses = append(clauses, "(created_at<? OR (created_at=? AND id<?))")
		args = append(args, instant, instant, q.BeforeID)
	}
	args = append(args, pageLimit(q.Limit))
	rows, err := s.db.QueryContext(ctx, "SELECT "+jobColumns+" FROM jobs WHERE "+strings.Join(clauses, " AND ")+" ORDER BY created_at DESC,id DESC LIMIT ?", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Job{}
	for rows.Next() {
		j, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}
