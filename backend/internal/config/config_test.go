package config

import (
	"os"
	"testing"
	"time"
)

func clearConfig(t *testing.T) {
	t.Helper()
	for _, key := range []string{"PORT", "DATABASE_URL", "JWT_SECRET", "BOOTSTRAP_ORG_NAME", "BOOTSTRAP_ORG_SLUG", "BOOTSTRAP_ADMIN_EMAIL", "BOOTSTRAP_ADMIN_NAME", "BOOTSTRAP_ADMIN_PASSWORD", "AI_PROVIDER", "AI_BASE_URL", "AI_API_KEY", "AI_MODEL", "AI_SYSTEM_PROMPT"} {
		t.Setenv(key, "")
	}
}
func TestLoadTable(t *testing.T) {
	cases := []struct {
		name  string
		set   map[string]string
		check func(*testing.T, Config)
	}{{"defaults", nil, func(t *testing.T, c Config) {
		if c.Port != "8080" || c.BootstrapOrgSlug != "demo" || c.AIProvider != "disabled" || c.DatabaseURL == "" || c.AISystemPrompt == "" {
			t.Fatalf("unexpected defaults: %+v", c)
		}
	}}, {"environment overrides", map[string]string{"PORT": "9090", "DATABASE_URL": "postgres://example/db", "JWT_SECRET": "jwt-secret-value-which-is-long", "BOOTSTRAP_ORG_NAME": "Acme", "BOOTSTRAP_ORG_SLUG": "acme", "BOOTSTRAP_ADMIN_EMAIL": "ADMIN@ACME.TEST", "BOOTSTRAP_ADMIN_NAME": "Admin", "BOOTSTRAP_ADMIN_PASSWORD": "long-password", "AI_PROVIDER": "OPENAI_COMPATIBLE", "AI_BASE_URL": "https://api.example/v1/", "AI_API_KEY": "key", "AI_MODEL": "model", "AI_SYSTEM_PROMPT": "our rules"}, func(t *testing.T, c Config) {
		if c.Port != "9090" || c.BootstrapOrgSlug != "acme" || c.BootstrapAdminEmail != "admin@acme.test" || c.AIProvider != "openai_compatible" || c.AIBaseURL != "https://api.example/v1" || c.AISystemPrompt != "our rules" {
			t.Fatalf("environment values were not parsed: %+v", c)
		}
	}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearConfig(t)
			for k, v := range tc.set {
				t.Setenv(k, v)
			}
			tc.check(t, Load())
		})
	}
}
func TestAIRequestTimeout(t *testing.T) {
	if got := (Config{}).AIRequestTimeout(); got != 20*time.Second {
		t.Fatalf("timeout=%s", got)
	}
}

var _ = os.Getenv
