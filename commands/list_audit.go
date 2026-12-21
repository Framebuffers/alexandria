package commands

import (
	"context"
	"flag"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/models"
)

// ListAudit shows the latest changes, newest first.
type ListAudit struct {
	limit int
}

func (*ListAudit) Name() string        { return "audit:list" }
func (*ListAudit) Description() string { return "Show the latest changes to users, keys and tokens" }

func (l *ListAudit) Flags(flags *flag.FlagSet) {
	flags.IntVar(&l.limit, "limit", 20, "How many changes to show")
}

func (l *ListAudit) Run(ctx context.Context, c *console.Console) error {
	events, err := model.Query[models.AuditEvent]().OrderByDesc("id").Limit(l.limit).Get(ctx)
	if err != nil {
		return err
	}

	rows := make([][]string, len(events))
	for i, event := range events {
		rows[i] = []string{
			event.CreatedAt.UTC().Format(time.DateTime),
			event.UserRef.String(),
			string(event.Action),
			event.Subject,
		}
	}
	c.Table([]string{"When (UTC)", "User ref", "Change", "Subject"}, rows)
	return nil
}
