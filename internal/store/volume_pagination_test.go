package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/maxya/TapePilot/internal/domain"
)

func TestVolumePaginationMixedTimestampsChronological(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	earlier := Volume{
		ID:         uuid.NewString(),
		Kind:       "MANAGED",
		Label:      "VOL-EARLIER",
		Generation: "LTO-5",
		State:      domain.BlankCandidate,
		CreatedAt:  "2026-01-01T00:00:00Z",
	}
	later := Volume{
		ID:         uuid.NewString(),
		Kind:       "MANAGED",
		Label:      "VOL-LATER",
		Generation: "LTO-5",
		State:      domain.BlankCandidate,
		CreatedAt:  "2026-01-01T00:00:00.500000000Z",
	}
	if err = s.CreateVolume(ctx, later); err != nil {
		t.Fatal(err)
	}
	if err = s.CreateVolume(ctx, earlier); err != nil {
		t.Fatal(err)
	}

	page1, err := s.SearchVolumes(ctx, "", "", "", 1)
	if err != nil || len(page1) != 1 || page1[0].ID != earlier.ID {
		t.Fatalf("page1 got %+v err=%v, want %s", page1, err, earlier.ID)
	}
	// Pass unnormalized RFC3339 cursor to confirm instantFilter normalization is used.
	page2, err := s.SearchVolumes(ctx, "", "2026-01-01T00:00:00Z", page1[0].ID, 1)
	if err != nil || len(page2) != 1 || page2[0].ID != later.ID {
		t.Fatalf("page2 got %+v err=%v, want %s", page2, err, later.ID)
	}
}
