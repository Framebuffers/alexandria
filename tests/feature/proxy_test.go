package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"
)

const forwardedFor = "X-Forwarded-For"

// The test client calls from 192.0.2.1, so that is the proxy.
func trustingTheProxy() laraveltest.Option {
	return laraveltest.Env(map[string]string{"TRUSTED_PROXIES": "192.0.2.1"})
}

func TestBehindATrustedProxyEachVisitorHasTheirOwnLoginCooldown(t *testing.T) {
	client, _ := newLoginClient(t, trustingTheProxy())
	first := client.WithHeader(forwardedFor, "203.0.113.7")
	second := client.WithHeader(forwardedFor, "203.0.113.8")

	for range 4 {
		login(first, loginEmail, "a wrong guess").AssertDontSee("retryAfter")
	}
	login(first, loginEmail, "a wrong guess").AssertSee("retryAfter")
	login(first, loginEmail, wrapPassword).AssertSee("Too many attempts")

	login(second, loginEmail, "a wrong guess").AssertStatus(422).AssertDontSee("Too many attempts")
}

func TestAForgedForwardedAddressDoesNotEscapeTheCooldown(t *testing.T) {
	client, _ := newLoginClient(t)
	first := client.WithHeader(forwardedFor, "203.0.113.7")
	forged := client.WithHeader(forwardedFor, "203.0.113.8")

	for range 5 {
		login(first, loginEmail, "a wrong guess")
	}

	login(forged, loginEmail, wrapPassword).AssertSee("Too many attempts")
}
