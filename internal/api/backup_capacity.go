package api

import (
	"context"
	"errors"

	"github.com/maxya/TapePilot/internal/engine"
	"github.com/maxya/TapePilot/internal/media"
	"github.com/maxya/TapePilot/internal/tape/sim"
)

// Capacity is known only when the selected target is identified under a lease.
// An offline or busy drive still permits preview from the source and catalog.
// Simulator positions belong to this fresh lease and are discarded on close.
// This path must remain simulator-only when a physical provider is integrated.
func (c *console) checkBackupCapacity(ctx context.Context, volumeID string, estimated int64) (err error) {
	volume, err := c.r.Store.GetVolume(ctx, volumeID)
	if err != nil {
		return err
	}
	if c.r.Drive == nil {
		return nil
	}
	lease, err := c.r.Drive.Acquire(ctx)
	if errors.Is(err, sim.ErrNoMedia) || errors.Is(err, sim.ErrBusy) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, lease.Close()) }()
	status, err := lease.Status(ctx)
	if err != nil || status.CompletedFiles == 0 {
		return err
	}
	reader, err := lease.OpenReader(ctx)
	if err != nil {
		return err
	}
	label, header, readErr := media.ReadVolume(media.NewFileReader(ctx, reader))
	closeErr := reader.Close()
	if errors.Is(readErr, media.ErrFormat) && !errors.Is(readErr, media.ErrRead) && closeErr == nil {
		// Foreign or unsupported media provides no target capacity observation.
		return nil
	}
	if err = errors.Join(readErr, closeErr); err != nil {
		return err
	}
	if label.VolumeID != volume.ID || header.SHA256 != volume.HeaderSHA256 {
		return nil
	}
	return engine.CheckCapacityBudget(status.CapacityBytes, status.UsedBytes, estimated)
}
