package credentials_test

import (
	"context"
	"maps"
	"strings"
	"testing"

	"github.com/Marcel-Goehn/fliesswerk/internal/credentials"
)

func TestProjectSecretsUseTheSameSources(t *testing.T) {
	r := project(t, ".env\n")
	r.Getenv = func(name string) string { return map[string]string{"CI_DB": "postgres://u:pw@db/app"}[name] } //nolint:gosec // a made-up secret
	if err := credentials.Store(r.Store, "github", "gh-secret"); err != nil {
		t.Fatal(err)
	}

	got, err := credentials.ProjectSecrets(context.Background(), r, map[string]any{
		"DATABASE_URL": map[string]any{"env": "CI_DB"},
		"GH_TOKEN":     map[string]any{"stored": "github"},
	})

	want := map[string]string{"DATABASE_URL": "postgres://u:pw@db/app", "GH_TOKEN": "gh-secret"} //nolint:gosec // made-up secrets
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("ProjectSecrets = %v, %v; want %v", got, err, want)
	}
}

func TestProjectSecretsNameTheOneThatFailed(t *testing.T) {
	_, err := credentials.ProjectSecrets(context.Background(), project(t, ".env\n"), map[string]any{
		"API_KEY": map[string]any{"env": "UNSET"},
	})
	if err == nil || !strings.Contains(err.Error(), "sandbox.secrets.API_KEY") || !strings.Contains(err.Error(), "UNSET") {
		t.Errorf("err = %v, want it to name sandbox.secrets.API_KEY and UNSET", err)
	}
}
