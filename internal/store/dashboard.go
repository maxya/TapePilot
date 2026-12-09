package store

import (
	"context"
	"database/sql"
	"errors"
)

// Dashboard reads catalog evidence only. The active-slot constraint admits one executor.
type Dashboard struct {
	LastVerified *Archive `json:"last_verified_backup"`
	ActiveJobID  string   `json:"active_job_id,omitempty"`
	Queued       int      `json:"queued_jobs"`
	Unread       int      `json:"unread_notifications"`
}

func (s *Store) Dashboard(ctx context.Context) (Dashboard, error) {
	var d Dashboard
	err := s.db.QueryRowContext(ctx, `SELECT COALESCE((SELECT id FROM jobs WHERE active_slot=1),''),
        (SELECT count(*) FROM jobs WHERE state='QUEUED'),
        (SELECT count(*) FROM notifications WHERE read_at IS NULL)`).Scan(&d.ActiveJobID, &d.Queued, &d.Unread)
	if err != nil {
		return d, err
	}
	a, err := scanArchive(s.db.QueryRowContext(ctx, `SELECT `+archiveColumns+` FROM archives
       WHERE integrity_state='VERIFIED' AND EXISTS (SELECT 1 FROM jobs WHERE id=archives.job_id AND kind='BACKUP' AND state='SUCCEEDED')
       ORDER BY created_at DESC,id DESC LIMIT 1`))
	if errors.Is(err, sql.ErrNoRows) || errors.Is(err, ErrNotFound) {
		return d, nil
	}
	if err == nil {
		d.LastVerified = &a
	}
	return d, err
}
