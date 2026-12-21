package keyring

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/audit"
	"github.com/framebuffers/alexandria/models"
)

// CreateUser adds a person. Nothing changes when the email already has one.
func CreateUser(ctx context.Context, name, email string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		now := time.Now()
		inserted, err := db.Table("users").InsertOrIgnore(ctx, db.Values{
			"name":       name,
			"email":      email,
			"created_at": now,
			"updated_at": now,
		})
		if err != nil || inserted == 0 {
			return err
		}
		user, err := model.Query[models.User]().Where("email", "=", email).First(ctx)
		if err != nil {
			return err
		}
		return audit.Record(ctx, user.Ref, models.AuditUserCreated, "account", user.Ref)
	})
}
