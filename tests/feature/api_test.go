package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"github.com/framebuffers/alexandria/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/v1/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}
