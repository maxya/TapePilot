package api

import (
	"github.com/maxya/TapePilot/internal/app"
	"github.com/maxya/TapePilot/internal/domain"
	"github.com/maxya/TapePilot/internal/store"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// RegisterOperations runs behind the server's admin session and CSRF middleware.
func RegisterOperations(mux *http.ServeMux, runtime *app.Runtime) {
	mux.HandleFunc("GET /api/v1/backup-profiles", func(w http.ResponseWriter, r *http.Request) {
		out, e := runtime.Store.ListBackupProfiles(r.Context())
		if e != nil {
			fail(w, r, e)
			return
		}
		reply(w, 200, out)
	})
	mux.HandleFunc("POST /api/v1/backup-profiles", func(w http.ResponseWriter, r *http.Request) {
		var p store.BackupProfile
		if e := body(w, r, &p); e != nil {
			fail(w, r, e)
			return
		}
		if _, ok := runtime.Settings.Sources[p.SourceID]; !ok {
			fail(w, r, ErrInput)
			return
		}
		out, e := runtime.Store.CreateBackupProfile(r.Context(), p, "admin")
		if e != nil {
			fail(w, r, e)
			return
		}
		reply(w, 201, out)
	})
	mux.HandleFunc("GET /api/v1/backup-profiles/{id}", func(w http.ResponseWriter, r *http.Request) {
		out, e := runtime.Store.BackupProfile(r.Context(), r.PathValue("id"))
		if e != nil {
			fail(w, r, e)
			return
		}
		reply(w, 200, out)
	})
	mux.HandleFunc("PATCH /api/v1/backup-profiles/{id}", func(w http.ResponseWriter, r *http.Request) {
		var change struct {
			Revision          int64     `json:"revision"`
			Name              *string   `json:"name"`
			SourceID          *string   `json:"source_id"`
			RelativeSelection *string   `json:"relative_selection"`
			Exclusions        *[]string `json:"exclusions"`
			TargetVolumeID    *string   `json:"target_volume_id"`
			Enabled           *bool     `json:"enabled"`
		}
		if e := body(w, r, &change); e != nil {
			fail(w, r, e)
			return
		}
		p, e := runtime.Store.BackupProfile(r.Context(), r.PathValue("id"))
		if e != nil {
			fail(w, r, e)
			return
		}
		p.Revision = change.Revision
		if change.Name != nil {
			p.Name = *change.Name
		}
		if change.SourceID != nil {
			p.SourceID = *change.SourceID
		}
		if change.RelativeSelection != nil {
			p.RelativeSelection = *change.RelativeSelection
		}
		if change.Exclusions != nil {
			p.Exclusions = *change.Exclusions
		}
		if change.TargetVolumeID != nil {
			p.TargetVolumeID = *change.TargetVolumeID
		}
		if change.Enabled != nil {
			p.Enabled = *change.Enabled
		}
		if _, ok := runtime.Settings.Sources[p.SourceID]; !ok {
			fail(w, r, ErrInput)
			return
		}
		out, e := runtime.Store.UpdateBackupProfile(r.Context(), p, "admin")
		if e != nil {
			fail(w, r, e)
			return
		}
		reply(w, 200, out)
	})
	mux.HandleFunc("GET /api/v1/schedules", func(w http.ResponseWriter, r *http.Request) {
		out, e := runtime.Store.ListSchedules(r.Context())
		if e != nil {
			fail(w, r, e)
			return
		}
		described := make([]scheduleStatus, 0, len(out))
		now := time.Now().UTC()
		for _, item := range out {
			value, err := describeSchedule(r.Context(), runtime, item, now)
			if err != nil {
				fail(w, r, err)
				return
			}
			described = append(described, value)
		}
		reply(w, 200, described)
	})
	mux.HandleFunc("POST /api/v1/schedules", func(w http.ResponseWriter, r *http.Request) {
		p := store.Schedule{Operation: domain.Backup}
		if e := body(w, r, &p); e != nil {
			fail(w, r, e)
			return
		}
		if p.Operation == "" {
			fail(w, r, ErrInput)
			return
		}
		out, e := runtime.Store.CreateSchedule(r.Context(), p, "admin")
		if e != nil {
			fail(w, r, e)
			return
		}
		described, e := describeSchedule(r.Context(), runtime, out, time.Now().UTC())
		if e != nil {
			fail(w, r, e)
			return
		}
		reply(w, 201, described)
	})
	mux.HandleFunc("GET /api/v1/schedules/{id}", func(w http.ResponseWriter, r *http.Request) {
		out, e := runtime.Store.Schedule(r.Context(), r.PathValue("id"))
		if e != nil {
			fail(w, r, e)
			return
		}
		described, e := describeSchedule(r.Context(), runtime, out, time.Now().UTC())
		if e != nil {
			fail(w, r, e)
			return
		}
		reply(w, 200, described)
	})
	mux.HandleFunc("PATCH /api/v1/schedules/{id}", func(w http.ResponseWriter, r *http.Request) {
		var change struct {
			Operation *domain.Kind `json:"operation"`
			Revision  int64        `json:"revision"`
			ProfileID *string      `json:"profile_id"`
			Cadence   *string      `json:"cadence"`
			Timezone  *string      `json:"timezone"`
			LocalTime *string      `json:"local_time"`
			Weekday   *int         `json:"weekday"`
			Enabled   *bool        `json:"enabled"`
		}
		if e := body(w, r, &change); e != nil {
			fail(w, r, e)
			return
		}
		p, e := runtime.Store.Schedule(r.Context(), r.PathValue("id"))
		if e != nil {
			fail(w, r, e)
			return
		}
		p.Revision = change.Revision
		if change.Operation != nil {
			p.Operation = *change.Operation
		}
		if change.ProfileID != nil {
			p.ProfileID = *change.ProfileID
		}
		if change.Cadence != nil {
			p.Cadence = *change.Cadence
		}
		if change.Timezone != nil {
			p.Timezone = *change.Timezone
		}
		if change.LocalTime != nil {
			p.LocalTime = *change.LocalTime
		}
		if change.Weekday != nil {
			p.Weekday = *change.Weekday
		}
		if change.Enabled != nil {
			p.Enabled = *change.Enabled
		}
		out, e := runtime.Store.UpdateSchedule(r.Context(), p, "admin")
		if e != nil {
			fail(w, r, e)
			return
		}
		described, e := describeSchedule(r.Context(), runtime, out, time.Now().UTC())
		if e != nil {
			fail(w, r, e)
			return
		}
		reply(w, 200, described)
	})
	mux.HandleFunc("GET /api/v1/notifications", func(w http.ResponseWriter, r *http.Request) {
		cursor, limit, newest, e := operationCursor(r)
		if e != nil {
			fail(w, r, e)
			return
		}
		list := runtime.Store.ListNotifications
		if newest {
			list = runtime.Store.ListNotificationsBefore
		}
		out, e := list(r.Context(), cursor, limit)
		if e != nil {
			fail(w, r, e)
			return
		}
		reply(w, 200, out)
	})
	mux.HandleFunc("POST /api/v1/notifications/{id}/read", func(w http.ResponseWriter, r *http.Request) {
		var empty struct{}
		if e := body(w, r, &empty); e != nil {
			fail(w, r, e)
			return
		}
		id, e := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if e != nil || id < 1 {
			fail(w, r, ErrInput)
			return
		}
		if e = runtime.Store.ReadNotification(r.Context(), id); e != nil {
			fail(w, r, e)
			return
		}
		reply(w, 200, map[string]bool{"read": true})
	})
	mux.HandleFunc("GET /api/v1/audit", func(w http.ResponseWriter, r *http.Request) {
		cursor, limit, newest, e := operationCursor(r)
		if e != nil {
			fail(w, r, e)
			return
		}
		list := runtime.Store.ListAudit
		if newest {
			list = runtime.Store.ListAuditBefore
		}
		out, e := list(r.Context(), cursor, limit)
		if e != nil {
			fail(w, r, e)
			return
		}
		reply(w, 200, out)
	})
}
func operationCursor(r *http.Request) (int64, int, bool, error) {
	q, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || (q.Has("after") && q.Has("before")) {
		return 0, 0, false, ErrInput
	}
	var cursor int64
	limit := 100
	for key, values := range q {
		if len(values) != 1 {
			return 0, 0, false, ErrInput
		}
		switch key {
		case "after", "before":
			cursor, err = strconv.ParseInt(values[0], 10, 64)
			if err != nil || cursor < 0 {
				return 0, 0, false, ErrInput
			}
		case "limit":
			limit, err = strconv.Atoi(values[0])
			if err != nil || limit < 1 || limit > 200 {
				return 0, 0, false, ErrInput
			}
		default:
			return 0, 0, false, ErrInput
		}
	}
	return cursor, limit, q.Has("before"), nil
}
