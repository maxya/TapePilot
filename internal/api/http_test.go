package api

import (
	"fmt"
	"github.com/maxya/TapePilot/internal/restore"
	"github.com/maxya/TapePilot/internal/source"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSafeOperationalGuidance(t *testing.T) {
	for _, c := range []struct {
		err          error
		code, action string
	}{
		{restore.ErrUnsafe, "UNSAFE_ARCHIVE", "Inspect"}, {restore.ErrSpace, "INSUFFICIENT_SPACE", "Free space"}, {restore.ErrDestination, "RESTORE_DESTINATION_UNAVAILABLE", "fresh destination"}, {source.ErrChanged, "SOURCE_CHANGED", "new plan"}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/", nil)
		fail(w, r, fmt.Errorf("private fixture filename: %w", c.err))
		out := w.Body.String()
		if !strings.Contains(out, c.code) || !strings.Contains(out, c.action) || strings.Contains(out, "private fixture") {
			t.Fatal(out)
		}
	}
}

func TestPageLimit(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want int
	}{
		{"", 100}, {"1", 1}, {"500", 500}, {"0", 0}, {"-1", 0},
		{"501", 0}, {"4294967297", 0}, {"18446744073709551616", 0}, {"abc", 0},
	} {
		got, err := pageLimit(tc.raw, 100)
		if got != tc.want || (err != nil) != (tc.want == 0) {
			t.Errorf("pageLimit(%q) = %d, %v", tc.raw, got, err)
		}
	}
}
