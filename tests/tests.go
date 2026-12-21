package tests

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/framebuffers/alexandria/cmd/alexandria/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	return NewApp(t, bootstrap.Options(), with...)
}

// NewApp is New for a test that changes the application's options, such as to add a probe route.
func NewApp(t testing.TB, app laravel.Options, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":   "testing",
			"APP_DEBUG": "true",
			// Tests run in their own directory, two below the file.
			"BCN_SERVICES_FILE":    "../testdata/bcn-services.json",
			"BCRYPT_ROUNDS":        "4",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"FEATURE_STORE":        "memory",
			"INERTIA_SSR":          "false",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"QUEUE_CONNECTION":     "sync",
			"SEARCH_ENGINE":        "database",
			"SESSION_DRIVER":       "memory",
			"SMS_SENDER":           "log",
			"WORKFLOW_STORE":       "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, app, with...)
}
