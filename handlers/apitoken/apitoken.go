// Package apitoken authenticates API requests by their bearer token.
package apitoken

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"uuid"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"github.com/framebuffers/alexandria/bcn"
	"github.com/framebuffers/alexandria/keyring"
	"github.com/framebuffers/alexandria/models"
	"github.com/framebuffers/alexandria/services"
	"github.com/framebuffers/alexandria/vault"
)

// User is the request guard for auth.Via: it returns the owner of the bearer token.
func User(r *web.Request) (*models.User, error) {
	token, err := usableToken(r)
	if token == nil {
		return nil, err
	}
	if err := keyring.MarkUsed(r, token.ID); err != nil {
		return nil, err
	}

	user, err := model.Query[models.User]().Where("ref", "=", token.UserRef).First(r)
	return auth.Found(&user, err)
}

type tokenKey struct{}

// Require refuses a request whose token lacks scope, and hands the token on to BCN.
func Require(scope models.Scope) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		token, err := usableToken(r)
		if err != nil {
			return web.Fail(err)
		}
		if token == nil {
			return web.Fail(auth.ErrUnauthenticated)
		}
		if !slices.Contains(token.Scopes.V, scope) {
			return web.Abortf(http.StatusForbidden, "This token lacks the %s scope.", scope)
		}
		return next(r.WithContext(context.WithValue(r.Context(), tokenKey{}, token)))
	})
}

// Owner is whose token the request holds, on a route behind Require.
func Owner(r *web.Request) (uuid.UUID, bool) {
	token, ok := r.Context().Value(tokenKey{}).(*models.AccessToken)
	if !ok {
		return uuid.UUID{}, false
	}
	return token.UserRef, true
}

// BCN returns a client that calls BCN with the token owner's key, or the response to send instead.
// Only the token can open the data key, so this is done while the request holds it.
func BCN(r *web.Request) (*bcn.Client, *web.Response) {
	token, ok := r.Context().Value(tokenKey{}).(*models.AccessToken)
	if !ok {
		return nil, web.Fail(auth.ErrUnauthenticated)
	}

	dataKey, err := vault.UnwrapWithToken(token.WrappedKey, r.BearerToken(), token.Context())
	if err != nil {
		return nil, web.Fail(err)
	}
	key, credential, err := keyring.Key(r, token.UserRef, dataKey, models.ProviderBCN, models.DefaultLabel)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, web.Abortf(http.StatusForbidden, "No BCN key is stored for this account.")
	}
	if err != nil {
		return nil, web.Fail(err)
	}

	// Log reads the credential back to warn about its usage.
	requestKey := ""
	if state, ok := r.Context().Value(stateKey{}).(*requestState); ok {
		state.credential = &credential
		requestKey = state.callKey
	}
	return services.From(r).BCN.WithKey(key).OnCall(func(ctx context.Context) {
		if err := keyring.RecordCall(context.WithoutCancel(ctx), credential.ID, requestKey); err != nil {
			r.Report(err)
		}
	}), nil
}

func usableToken(r *web.Request) (*models.AccessToken, error) {
	bearer := r.BearerToken()
	if bearer == "" {
		return nil, nil
	}
	return keyring.UsableToken(r, bearer)
}
