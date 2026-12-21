package commands

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"unicode/utf8"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/vault"
)

var emailPattern = regexp.MustCompile(models.EmailPattern)

// SetupVault creates a user and their vault, and stores their BCN key in it. Running it again with
// the same answers changes nothing; a different key replaces the stored one.
type SetupVault struct{}

func (*SetupVault) Name() string        { return "vault:setup" }
func (*SetupVault) Description() string { return "Create a user and store their BCN key" }

func (*SetupVault) Run(ctx context.Context, c *console.Console) error {
	email, err := askEmail(ctx, c)
	if err != nil {
		return err
	}

	user, password, err := userAndPassword(ctx, c, email)
	if err != nil {
		return err
	}

	// Ask for the key only once the password has opened the vault.
	dataKey, err := keyring.Create(ctx, user.Ref, password)
	if errors.Is(err, vault.ErrOpen) {
		return errors.New("wrong password for this user")
	}
	if err != nil {
		return err
	}
	key, err := c.Secret(ctx, "BCN API key", console.Required())
	if err != nil {
		return err
	}
	_, err = keyring.StoreKey(ctx, user.Ref, dataKey, models.ProviderBCN, models.DefaultLabel, strings.TrimSpace(key))
	if err != nil {
		return err
	}

	c.Success("The BCN key is stored.")
	return nil
}

// userAndPassword asks everything before it writes anything. A user with a vault gives its password;
// anyone else chooses one. The password is never stored: opening the vault is what proves it.
func userAndPassword(ctx context.Context, c *console.Console, email string) (models.User, string, error) {
	var none models.User
	exists, err := usersWithEmail(email).Exists(ctx)
	if err != nil {
		return none, "", err
	}

	var name, password string
	hasVault := false
	if exists {
		user, err := usersWithEmail(email).First(ctx)
		if err != nil {
			return none, "", err
		}
		if hasVault, err = keyring.HasVault(ctx, user.Ref); err != nil {
			return none, "", err
		}
	} else if name, err = c.Ask(ctx, "Name", console.Required()); err != nil {
		return none, "", err
	}

	if hasVault {
		password, err = c.Secret(ctx, "Password", console.Required())
	} else {
		password, err = choosePassword(ctx, c)
	}
	if err != nil {
		return none, "", err
	}

	if !exists {
		if err := keyring.CreateUser(ctx, name, email); err != nil {
			return none, "", err
		}
	}
	// Read back even after creating: another run may have inserted this email first.
	user, err := usersWithEmail(email).First(ctx)
	return user, password, err
}

func choosePassword(ctx context.Context, c *console.Console) (string, error) {
	password, err := c.Secret(ctx, "Choose a password", console.Required(), console.Validate(longEnough))
	if err != nil {
		return "", err
	}
	repeated, err := c.Secret(ctx, "Repeat the password", console.Required())
	if err != nil {
		return "", err
	}
	if repeated != password {
		return "", errors.New("the passwords do not match")
	}
	return password, nil
}

func askEmail(ctx context.Context, c *console.Console) (string, error) {
	email, err := c.Ask(ctx, "Email", console.Required(), console.Validate(validEmail))
	return strings.ToLower(strings.TrimSpace(email)), err
}

// askUser asks for the email of a user who must already exist.
func askUser(ctx context.Context, c *console.Console) (models.User, error) {
	email, err := askEmail(ctx, c)
	if err != nil {
		return models.User{}, err
	}
	return usersWithEmail(email).First(ctx)
}

func usersWithEmail(email string) *model.Builder[models.User] {
	return model.Query[models.User]().Where("email", "=", email)
}

func validEmail(email string) error {
	if !emailPattern.MatchString(strings.TrimSpace(email)) {
		return errors.New("Enter an email address.")
	}
	return nil
}

func longEnough(password string) error {
	if utf8.RuneCountInString(password) < models.MinPasswordLength {
		return errors.New("Use at least 12 characters.")
	}
	return nil
}
