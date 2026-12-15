package bootstrap

import (
	"strings"
	"testing"

	"go.laravel.com/config"
)

func TestApplyListensOnRailwayPort(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"RAILWAY_PROJECT_ID":    "proj",
		"PORT":                  "4321",
		"RAILWAY_PUBLIC_DOMAIN": "lessorg.up.railway.app",
	})
	cfg := config.FromEnv(env)
	Apply(cfg, env)
	if err := env.Err(); err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Host != "0.0.0.0" || cfg.Server.Port != 4321 {
		t.Fatalf("listen address %s:%d", cfg.Server.Host, cfg.Server.Port)
	}
	if cfg.App.URL != "https://lessorg.up.railway.app" {
		t.Fatalf("url %s", cfg.App.URL)
	}
	hosts := trustedHosts(cfg)
	if !contains(hosts, "lessorg.up.railway.app") || !contains(hosts, "healthcheck.railway.app") {
		t.Fatalf("hosts %v", hosts)
	}
}

func TestApplyKeepsAnExplicitBind(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"RAILWAY_ENVIRONMENT_NAME": "production",
		"SERVER_HOST":              "127.0.0.1",
		"SERVER_PORT":              "9000",
		"APP_URL":                  "https://wiki.example",
		"PORT":                     "4321",
	})
	cfg := config.FromEnv(env)
	Apply(cfg, env)
	if cfg.Server.Host != "127.0.0.1" || cfg.Server.Port != 9000 || cfg.App.URL != "https://wiki.example" {
		t.Fatalf("host %s port %d url %s", cfg.Server.Host, cfg.Server.Port, cfg.App.URL)
	}
}

func TestApplyIgnoresPortOffRailway(t *testing.T) {
	env := config.NewEnv(map[string]string{"PORT": "4321"})
	cfg := config.FromEnv(env)
	Apply(cfg, env)
	if cfg.Server.Host != "127.0.0.1" || cfg.Server.Port != 8000 {
		t.Fatalf("listen address %s:%d", cfg.Server.Host, cfg.Server.Port)
	}
}

func TestApplyRejectsABadPort(t *testing.T) {
	env := config.NewEnv(map[string]string{"RAILWAY_PROJECT_ID": "proj", "PORT": "nope"})
	cfg := config.FromEnv(env)
	Apply(cfg, env)
	if err := env.Err(); err == nil || !strings.Contains(err.Error(), "PORT") {
		t.Fatalf("err %v", err)
	}
}

func TestApplyReplacesALoopbackURL(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"RAILWAY_PROJECT_ID":    "proj",
		"PORT":                  "8080",
		"APP_URL":               "http://127.0.0.1:8000",
		"RAILWAY_PUBLIC_DOMAIN": "lessorg-production.up.railway.app",
	})
	cfg := config.FromEnv(env)
	Apply(cfg, env)
	if err := env.Err(); err != nil {
		t.Fatal(err)
	}
	if cfg.App.URL != "https://lessorg-production.up.railway.app" {
		t.Fatalf("url %s", cfg.App.URL)
	}
}

func TestRailwayTrustsGeneratedDomainsWithoutASnapshot(t *testing.T) {
	t.Setenv("RAILWAY_PROJECT_ID", "proj")
	t.Setenv("RAILWAY_PUBLIC_DOMAIN", "")
	cfg := config.FromEnv(config.NewEnv(nil))
	hosts := trustedHosts(cfg)
	if !contains(hosts, "*.up.railway.app") || !contains(hosts, "*.railway.internal") {
		t.Fatalf("hosts %v", hosts)
	}
}

func TestProxiesTrustRailwayOnly(t *testing.T) {
	if Proxies() != nil {
		t.Fatal("proxies set without Railway")
	}
	t.Setenv("RAILWAY_PROJECT_ID", "proj")
	if got := Proxies(); len(got) != 1 || got[0] != "*" {
		t.Fatalf("proxies %v", got)
	}
}

func contains(hosts []string, host string) bool {
	for _, item := range hosts {
		if item == host {
			return true
		}
	}
	return false
}
