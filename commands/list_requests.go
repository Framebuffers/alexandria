package commands

import (
	"context"
	"flag"
	"strconv"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/models"
)

// ListRequests shows the latest API requests, newest first.
type ListRequests struct {
	limit int
}

func (*ListRequests) Name() string        { return "audit:requests" }
func (*ListRequests) Description() string { return "Show the latest API requests" }

func (l *ListRequests) Flags(flags *flag.FlagSet) {
	flags.IntVar(&l.limit, "limit", 20, "How many requests to show")
}

func (l *ListRequests) Run(ctx context.Context, c *console.Console) error {
	requests, err := model.Query[models.APIRequest]().OrderByDesc("id").Limit(l.limit).Get(ctx)
	if err != nil {
		return err
	}

	rows := make([][]string, len(requests))
	for i, request := range requests {
		norm := ""
		if request.NormID != nil {
			norm = strconv.FormatInt(*request.NormID, 10)
		}
		rows[i] = []string{
			request.CreatedAt.UTC().Format(time.DateTime),
			"token:" + strconv.FormatInt(request.TokenID, 10),
			request.Route,
			norm,
			strconv.Itoa(request.Status),
			strconv.FormatInt(request.DurationMs, 10),
		}
	}
	c.Table([]string{"When (UTC)", "Token", "Route", "Norm", "Status", "ms"}, rows)
	return nil
}
