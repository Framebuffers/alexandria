package feature_test

import (
	"slices"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/tests"
)

func TestEveryChangeIsRecordedOnce(t *testing.T) {
	client := tests.New(t)
	setupNewUser(client, "key-one").AssertSuccessful()
	setupAgain(client, wrapPassword, "key-one").AssertSuccessful()
	setupAgain(client, wrapPassword, "key-two").AssertSuccessful()

	user, err := usersByEmail(client, setupEmail)
	if err != nil {
		t.Fatal(err)
	}
	issueToken(client, user).AssertSuccessful()
	issueToken(client, user, laraveltest.Answer("This token has never been used. Replace it?", "yes")).AssertSuccessful()
	for range 2 {
		if _, err := keyring.RevokeToken(client.Context(), user.Ref, "agent"); err != nil {
			t.Fatal(err)
		}
		if err := keyring.ChangePassword(client.Context(), user.Ref, wrapPassword, newPassword); err != nil {
			t.Fatal(err)
		}
	}

	events, err := model.Query[models.AuditEvent]().OrderBy("id").Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	var got []models.AuditAction
	for _, event := range events {
		got = append(got, event.Action)
		text := event.Subject + event.EventKey
		if strings.Contains(text, setupEmail) || strings.Contains(event.Subject, "agent") {
			t.Errorf("%s holds the email or a token name: %s", event.Action, text)
		}
	}
	want := []models.AuditAction{
		models.AuditUserCreated,
		models.AuditVaultCreated,
		models.AuditCredentialStored,
		models.AuditCredentialReplaced,
		models.AuditTokenIssued,
		models.AuditTokenRevoked,
		models.AuditTokenIssued,
		models.AuditTokenRevoked,
		models.AuditPasswordChanged,
	}
	if !slices.Equal(got, want) {
		t.Errorf("got %v", got)
	}

	client.Command("audit:list").AssertSuccessful().AssertOutputContains("token.revoked")
}

func usersByEmail(client *laraveltest.Client, email string) (models.User, error) {
	return model.Query[models.User]().Where("email", "=", email).First(client.Context())
}
