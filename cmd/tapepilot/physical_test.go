package main

import (
	"context"
	"errors"
	"github.com/maxya/TapePilot/internal/config"
	"github.com/maxya/TapePilot/internal/physicalobs"
	linux "github.com/maxya/TapePilot/internal/tape/linux"
	"io"
	"os"
	"strings"
	"testing"
	"time"
)

// All requests in this test must return before any Linux device lookup.
func TestPhysicalCommandsRequireLocalConfigConfirmationAndLimits(t *testing.T) {
	c := config.Default()
	if physicalCommand(context.Background(), c, []string{"physical-doctor", "--confirm-read-only", "--confirm-write-protected"}, io.Discard) == nil {
		t.Fatal("unconfigured physical access")
	}
	c.PhysicalRead = &linux.Config{}
	for _, args := range [][]string{{"physical-doctor"}, {"physical-doctor", "--confirm-read-only"}, {"physical-snapshot", "missing", "1", "1024", "--confirm-read-only", "--confirm-write-protected"}} {
		if physicalCommand(context.Background(), c, args, io.Discard) == nil {
			t.Fatal(args)
		}
	}
}

// An unsuccessful newly requested diagnostic must withdraw the old publication.
func TestPublishPhysicalDoctorInvalidatesEarlierSuccessBeforeFailure(t *testing.T) {
	c := config.Default()
	c.StateDir = t.TempDir()
	if err := os.Chmod(c.StateDir, 0700); err != nil {
		t.Fatal(err)
	}
	report := linux.Report{Identity: linux.Identity{StableID: "synthetic"}, Status: linux.Status{Online: true, WriteProtected: true}, ProfileFingerprint: strings.Repeat("a", 64)}
	if err := physicalobs.Publish(c.StateDir, report, time.Now()); err != nil {
		t.Fatal(err)
	}
	c.PhysicalRead = &linux.Config{}
	// Invalid config is rejected before any host/device inspection.
	err := physicalCommand(context.Background(), c, []string{"physical-doctor", "--confirm-read-only", "--confirm-write-protected", "--publish"}, io.Discard)
	if err == nil {
		t.Fatal("invalid config accepted")
	}
	if _, err = physicalobs.Read(c.StateDir); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("old success still published", err)
	}
}

func TestConcurrentPublicationRefusesBeforeInvalidationOrDeviceLookup(t *testing.T) {
	c := config.Default()
	c.StateDir = t.TempDir()
	if err := os.Chmod(c.StateDir, 0700); err != nil {
		t.Fatal(err)
	}
	report := linux.Report{Identity: linux.Identity{StableID: "synthetic"}, Status: linux.Status{Online: true, WriteProtected: true}, ProfileFingerprint: strings.Repeat("a", 64)}
	if err := physicalobs.Publish(c.StateDir, report, time.Now()); err != nil {
		t.Fatal(err)
	}
	lease, err := physicalobs.AcquirePublication(c.StateDir)
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Close()
	c.PhysicalRead = &linux.Config{}
	err = physicalCommand(context.Background(), c, []string{"physical-doctor", "--confirm-read-only", "--confirm-write-protected", "--publish"}, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "PHYSICAL_OBSERVATION_BUSY") {
		t.Fatal(err)
	}
	if _, err = physicalobs.Read(c.StateDir); err != nil {
		t.Fatal("rejected publication removed prior report", err)
	}
}
