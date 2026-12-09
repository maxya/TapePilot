package api

import (
	"net/http"

	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/store"
)

func (c *console) jobHistory(w http.ResponseWriter, r *http.Request) (any, error) {
	cur, err := getCursor(r)
	if err != nil {
		return nil, err
	}
	limit, err := pageNumber(r.URL.Query().Get("limit"), 100, 500)
	if err != nil || limit == 0 || cur.ID != 0 {
		return nil, ErrInput
	}
	rows, err := c.r.Store.SearchJobs(r.Context(), store.JobQuery{State: domain.State(r.URL.Query().Get("state")), BeforeCreatedAt: cur.Value, BeforeID: cur.UUID, Limit: int(limit)})
	if err == nil && len(rows) == int(limit) {
		last := rows[len(rows)-1]
		nextCursor(w, cursor{Value: last.CreatedAt, UUID: last.ID})
	}
	return rows, err
}
