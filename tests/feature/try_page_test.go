package feature_test

import "testing"

func TestTheTryPageExistsOnlyInDevelopment(t *testing.T) {
	for env, status := range map[string]int{"local": 200, "production": 404} {
		t.Run(env, func(t *testing.T) {
			client, _ := newLoginClient(t, appEnv(env))
			login(client, loginEmail, wrapPassword)

			client.Get("/try").AssertStatus(status)
		})
	}
}
