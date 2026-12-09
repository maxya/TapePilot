package api

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/maxya/TapePilot/internal/notify"
	"github.com/maxya/TapePilot/internal/store"
)

func emailSettings(c *notify.Config) map[string]any {
	if c == nil {
		return map[string]any{"enabled": false}
	}
	return map[string]any{"enabled": true, "host": c.Host, "port": c.Port, "from": c.From, "to": c.To, "authenticated": c.Username != "", "transport": "verified_tls"}
}
func (c *console) testSMTP(w http.ResponseWriter, r *http.Request) (any, error) {
	return c.sendSMTPTest(w, r, notify.Send)
}
func (c *console) sendSMTPTest(w http.ResponseWriter, r *http.Request, send func(context.Context, notify.Config, notify.Message) (notify.Result, error)) (any, error) {
	if err := body(w, r, &struct{}{}); err != nil {
		return nil, err
	}
	if c.r.Settings.SMTP == nil {
		return nil, store.ErrConflict
	}
	c.emailTestMu.Lock()
	now := time.Now().UTC()
	if now.Before(c.emailTestAfter) {
		c.emailTestMu.Unlock()
		return nil, store.ErrConflict
	}
	c.emailTestAfter = now.Add(time.Minute)
	c.emailTestMu.Unlock()
	if err := c.r.Store.Audit(r.Context(), "SMTP_TEST_REQUESTED", "settings"); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	result, err := send(ctx, *c.r.Settings.SMTP, notify.Message{ID: now.UnixNano(), JobID: uuid.NewString(), Code: "SMTP_TEST"})
	code := "SMTP_TEST_FAILED"
	if result.Accepted {
		code = "SMTP_TEST_ACCEPTED"
	}
	recordCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer stop()
	if auditErr := c.r.Store.Audit(recordCtx, code, "settings"); auditErr != nil {
		return nil, auditErr
	}
	if !result.Accepted {
		if err != nil {
			return nil, err
		}
		return nil, &notify.DeliveryError{Code: "SMTP_TEST_FAILED"}
	}
	return map[string]bool{"accepted": result.Accepted}, nil
}
