package store

import (
	"context"
	"database/sql"
	"errors"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/tape"
)

var ErrNotEnrolled = errors.New("WRITE_NOT_ARMED")

type Enrollment struct {
	VolumeID, DriveID, Profile, OperatorRef string
}

// EnrollVolume is a local operator action. HTTP handlers must not expose it.
func (s *Store) EnrollVolume(ctx context.Context, e Enrollment) error {
	if e.DriveID == "" || e.Profile == "" || e.OperatorRef == "" || len(e.OperatorRef) > 256 {
		return ErrNotEnrolled
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		var state domain.MediaState
		var kind string
		if err := tx.QueryRowContext(ctx, "SELECT state,kind FROM volumes WHERE id=?", e.VolumeID).Scan(&state, &kind); err != nil {
			return err
		}
		if state != domain.Managed || kind != "MANAGED" {
			return ErrNotEnrolled
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO volume_enrollments(volume_id,drive_id,profile,enabled,enrolled_at,operator_ref) VALUES(?,?,?,1,?,?) ON CONFLICT(volume_id) DO UPDATE SET drive_id=excluded.drive_id,profile=excluded.profile,enabled=1,enrolled_at=excluded.enrolled_at,revoked_at=NULL,operator_ref=excluded.operator_ref", e.VolumeID, e.DriveID, e.Profile, stamp(), e.OperatorRef); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO enrollment_events(volume_id,drive_id,profile,action,operator_ref,created_at) VALUES(?,?,?,'ENROLL',?,?)", e.VolumeID, e.DriveID, e.Profile, e.OperatorRef, stamp())
		return err
	})
}
func (s *Store) RevokeEnrollment(ctx context.Context, volume, operatorRef string) error {
	if operatorRef == "" || len(operatorRef) > 256 {
		return ErrNotEnrolled
	}
	return s.transaction(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, "UPDATE volume_enrollments SET enabled=0,revoked_at=?,operator_ref=? WHERE volume_id=?", stamp(), operatorRef, volume)
		if err != nil {
			return err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return err
		}
		if n != 1 {
			return ErrNotFound
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO enrollment_events(volume_id,drive_id,profile,action,operator_ref,created_at) SELECT volume_id,drive_id,profile,'REVOKE',?,? FROM volume_enrollments WHERE volume_id=?", operatorRef, stamp(), volume)
		return err
	})
}
func (s *Store) CheckEnrollment(ctx context.Context, volume, drive, profile string) error {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM volume_enrollments e JOIN volumes v ON v.id=e.volume_id WHERE e.volume_id=? AND e.drive_id=? AND e.profile=? AND e.enabled=1 AND e.revoked_at IS NULL AND v.kind='MANAGED' AND v.state='MANAGED'", volume, drive, profile).Scan(&n)
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrNotEnrolled
	}
	return nil
}

// OpenSimulatorWriter serializes the last authorization check and writer open
// with cancellation, revocation and sealing. The query ends before file I/O.
// The callback must only open the simulator writer and never call the store.
func (s *Store) OpenSimulatorWriter(ctx context.Context, intent string, obs tape.Observation, open func() (tape.RecordWriter, error)) (tape.RecordWriter, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var allowed bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS (
		SELECT 1 FROM write_intents w
		JOIN jobs j ON j.id=w.job_id AND j.volume_id=w.volume_id
		JOIN volumes v ON v.id=w.volume_id AND v.kind='MANAGED'
		LEFT JOIN volume_enrollments e ON e.volume_id=v.id
		WHERE w.id=? AND w.drive_id=? AND w.write_may_have_started=1
		AND j.state='RUNNING' AND j.cancel_requested=0 AND j.active_slot=1
		AND ((j.kind='INITIALIZE' AND v.state='BLANK_CANDIDATE')
		  OR (j.kind='BACKUP' AND v.state='MANAGED' AND e.enabled=1
		      AND e.revoked_at IS NULL AND e.drive_id=w.drive_id AND e.profile=?))
	)`, intent, obs.Drive, obs.Profile).Scan(&allowed)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrNotEnrolled
	}
	return open()
}
