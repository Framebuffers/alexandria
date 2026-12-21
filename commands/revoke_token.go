package commands

import (
	"context"

	"go.laravel.com/console"

	"github.com/framebuffers/alexandria/keyring"
)

// RevokeToken stops one of a user's API tokens.
type RevokeToken struct{}

func (*RevokeToken) Name() string        { return "token:revoke" }
func (*RevokeToken) Description() string { return "Revoke an API token" }

func (*RevokeToken) Run(ctx context.Context, c *console.Console) error {
	user, err := askUser(ctx, c)
	if err != nil {
		return err
	}
	name, err := askTokenName(ctx, c)
	if err != nil {
		return err
	}

	revoked, err := keyring.RevokeToken(ctx, user.Ref, name)
	if err != nil {
		return err
	}
	if !revoked {
		c.Info("No active token has that name.")
		return nil
	}

	c.Success("The token is revoked.")
	return nil
}
