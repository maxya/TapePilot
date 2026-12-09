package store

import (
	"context"
	"fmt"
	"sort"
	"testing"

	"github.com/google/uuid"
	"github.com/maxya/TapePilot/internal/domain"
)

func TestJobHistoryPaginationAndStateFilterAcrossAllRows(t *testing.T) {
	s, _ := openTest(t)
	const count = 1005
	var expected []string
	for index := 0; index < count; index++ {
		id := uuid.NewString()
		state := domain.Succeeded
		if index%2 == 0 {
			state = domain.Failed
		}
		// Tied timestamps exercise the ID cursor boundary.
		if _, err := s.db.Exec("INSERT INTO jobs(id,kind,state,options_json,created_at) VALUES(?,'INSPECT',?,'{}',?)", id, state, "2026-01-01T00:00:00.000000000Z"); err != nil {
			t.Fatal(err)
		}
		expected = append(expected, id)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(expected)))
	query := JobQuery{Limit: 37}
	var got []string
	for {
		page, err := s.SearchJobs(context.Background(), query)
		if err != nil {
			t.Fatal(err)
		}
		if len(page) == 0 {
			break
		}
		for _, job := range page {
			got = append(got, job.ID)
		}
		last := page[len(page)-1]
		query.BeforeCreatedAt, query.BeforeID = last.CreatedAt, last.ID
	}
	if fmt.Sprint(got) != fmt.Sprint(expected) {
		t.Fatal("history cursor skipped or duplicated a tied row")
	}
	failed, err := s.SearchJobs(context.Background(), JobQuery{State: domain.Failed, Limit: 500})
	if err != nil || len(failed) != 500 {
		t.Fatal(len(failed), err)
	}
	for _, job := range failed {
		if job.State != domain.Failed {
			t.Fatal(job.State)
		}
	}
	last := failed[len(failed)-1]
	more, err := s.SearchJobs(context.Background(), JobQuery{State: domain.Failed, BeforeCreatedAt: last.CreatedAt, BeforeID: last.ID, Limit: 500})
	if err != nil || len(more) != 3 {
		t.Fatal(len(more), err)
	}
	for _, bad := range []JobQuery{{State: "invalid"}, {BeforeID: uuid.NewString()}, {BeforeCreatedAt: "2026-01-01T00:00:00Z"}, {BeforeCreatedAt: "bad", BeforeID: uuid.NewString()}} {
		if _, err := s.SearchJobs(context.Background(), bad); err == nil {
			t.Fatal("invalid cursor/filter accepted", bad)
		}
	}
}
