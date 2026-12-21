// Package audit records changes. Call Record in the transaction that makes the change, and only when
// something did change, so the two are saved together.
package audit

import (
	"context"
	"fmt"
	"time"
	"uuid"

	"go.laravel.com/db"

	"github.com/framebuffers/alexandria/models"
)

// Record saves one change. changed identifies that particular change, so recording it twice keeps
// one row.
func Record(ctx context.Context, userRef uuid.UUID, action models.AuditAction, subject string, changed any) error {
	_, err := db.Table("audit_events").InsertOrIgnore(ctx, db.Values{
		"user_ref":   userRef,
		"action":     action,
		"subject":    subject,
		"event_key":  fmt.Sprintf("%s:%v", action, changed),
		"created_at": time.Now(),
	})
	return err
}

// Request saves one API request. CallKey identifies it, so saving it twice keeps one row.
func Request(ctx context.Context, request models.APIRequest) error {
	_, err := db.Table("api_requests").InsertOrIgnore(ctx, db.Values{
		"user_ref":    request.UserRef,
		"token_id":    request.TokenID,
		"route":       request.Route,
		"norm_id":     request.NormID,
		"status":      request.Status,
		"duration_ms": request.DurationMs,
		"call_key":    request.CallKey,
		"created_at":  time.Now(),
	})
	return err
}
