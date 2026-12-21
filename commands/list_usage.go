package commands

import (
	"context"
	"flag"
	"strconv"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

// ListUsage shows how many calls each stored key made to BCN per day.
type ListUsage struct {
	limit int
}

func (*ListUsage) Name() string        { return "usage:list" }
func (*ListUsage) Description() string { return "Show BCN calls per stored key and day" }

func (l *ListUsage) Flags(flags *flag.FlagSet) {
	flags.IntVar(&l.limit, "limit", 20, "How many rows to show")
}

func (l *ListUsage) Run(ctx context.Context, c *console.Console) error {
	type total struct {
		CredentialID int64
		Day          time.Time
		Calls        int64
	}
	totals, err := db.Table("credential_usage").
		Select("credential_id", "day").
		SelectRaw("count(*) as calls").
		GroupBy("credential_id", "day").
		OrderByDesc("day").
		OrderBy("credential_id").
		Limit(l.limit).
		Get[total](ctx)
	if err != nil {
		return err
	}

	rows := make([][]string, len(totals))
	for i, t := range totals {
		rows[i] = []string{t.Day.Format(time.DateOnly), "bcn:" + strconv.FormatInt(t.CredentialID, 10), strconv.FormatInt(t.Calls, 10)}
	}
	c.Table([]string{"Day", "Key", "Calls"}, rows)
	return nil
}
