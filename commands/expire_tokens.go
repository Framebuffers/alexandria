package commands

import (
	"context"

	"go.laravel.com/console"

	"github.com/framebuffers/alexandria/keyring"
)

// ExpireTokens revokes the tokens whose time has run out. The scheduler runs it.
type ExpireTokens struct{}

func (*ExpireTokens) Name() string        { return "token:expire" }
func (*ExpireTokens) Description() string { return "Revoke expired API tokens" }

func (*ExpireTokens) Run(ctx context.Context, c *console.Console) error {
	count, err := keyring.RevokeExpired(ctx)
	if err != nil {
		return err
	}

	c.Successf("Revoked %d expired tokens.", count)
	return nil
}
