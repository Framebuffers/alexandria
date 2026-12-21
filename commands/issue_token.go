package commands

import (
	"context"
	"errors"
	"flag"
	"strings"
	"time"

	"go.laravel.com/console"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
)

// IssueToken gives a user a new API token. An active token of the same name is only replaced once
// the person agrees.
type IssueToken struct {
	scopes string
	days   int
}

func (*IssueToken) Name() string        { return "token:issue" }
func (*IssueToken) Description() string { return "Issue an API token" }

func (i *IssueToken) Flags(flags *flag.FlagSet) {
	flags.StringVar(&i.scopes, "scopes", string(models.ScopeLawsRead), "What the token may do, comma-separated")
	flags.IntVar(&i.days, "days", 90, "How many `days` the token lasts; 0 for no end")
}

func (i *IssueToken) Run(ctx context.Context, c *console.Console) error {
	scopes, err := models.ParseScopes(i.scopes)
	if err != nil {
		return err
	}
	if i.days < 0 {
		return errors.New("--days cannot be negative")
	}

	user, err := askUser(ctx, c)
	if err != nil {
		return err
	}
	password, err := c.Secret(ctx, "Password", console.Required())
	if err != nil {
		return err
	}
	dataKey, err := keyring.Unlock(ctx, user.Ref, password)
	if err != nil {
		return errors.New("wrong password, or this user has no vault")
	}

	name, err := askTokenName(ctx, c)
	if err != nil {
		return err
	}
	old, err := keyring.ActiveToken(ctx, user.Ref, name)
	if err != nil {
		return err
	}
	if old != nil {
		replace, err := c.Confirm(ctx, replaceQuestion(*old), false)
		if err != nil {
			return err
		}
		if !replace {
			c.Info("Nothing changed.")
			return nil
		}
	}

	request := keyring.NewTokenRequest{UserRef: user.Ref, Name: name, Scopes: scopes, Replaces: old}
	if i.days > 0 {
		end := time.Now().AddDate(0, 0, i.days)
		request.ExpiresAt = &end
	}
	token, err := keyring.IssueToken(ctx, dataKey, request)
	if err != nil {
		return err
	}

	c.Success("Copy the token now. It cannot be shown again.")
	c.Line(token)
	return nil
}

// replaceQuestion says what is known about the old token's use, to help the person decide.
func replaceQuestion(old models.AccessToken) string {
	if old.LastUsedAt == nil {
		return "This token has never been used. Replace it?"
	}
	return "This token was last used on " + old.LastUsedAt.Format("2 Jan 2006") + ". Replace it?"
}

func askTokenName(ctx context.Context, c *console.Console) (string, error) {
	name, err := c.Ask(ctx, "Token name", console.Required())
	return strings.TrimSpace(name), err
}
