package feature_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"

	"github.com/framebuffers/alexandria/bcn"
)

func TestTheServiceNumberComesFromTheFile(t *testing.T) {
	data, err := os.ReadFile("../testdata/bcn-services.json")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "services.json")
	changed := strings.Replace(string(data), `"service": "test-search"`, `"service": "999"`, 1)
	if err := os.WriteFile(file, []byte(changed), 0o600); err != nil {
		t.Fatal(err)
	}
	client, fake := newBCNClient(t, servicesFile(file))
	fake.Respond("bcn.cl/*", httpclienttest.Text(bcnSearchXML))

	client.GetJSON(guardedURL).AssertOK()

	fake.AssertSent(func(req *httpclienttest.Request) bool { return strings.Contains(req.URL, "/servicio/999/") })
}

func TestAnIncompleteServicesFileIsRefused(t *testing.T) {
	for name, content := range map[string]string{
		"missing operations": `{"search": {"service": "1"}}`,
		"unknown operation":  `{"serach": {"service": "1"}}`,
		"unknown field":      `{"search": {"number": "1"}}`,
		"not JSON":           `search = 1`,
	} {
		file := filepath.Join(t.TempDir(), "services.json")
		if err := os.WriteFile(file, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := bcn.LoadServices(file); err == nil {
			t.Error(name, "was accepted")
		}
	}
}

func servicesFile(path string) laraveltest.Option {
	return laraveltest.Env(map[string]string{"BCN_SERVICES_FILE": path})
}
