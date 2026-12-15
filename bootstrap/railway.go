package bootstrap

import (
	"errors"
	"strconv"

	"go.laravel.com/config"
)

// Apply tunes the process for Railway. Elsewhere it leaves the configuration alone.
func Apply(cfg *config.Config, env *config.Env) {
	if !railway(env) {
		return
	}
	if env.String("SERVER_HOST", "") == "" {
		cfg.Server.Host = "0.0.0.0"
	}
	if env.String("SERVER_PORT", "") == "" {
		if env.String("PORT", "") == "" {
			env.Require("PORT")
		} else if port := env.Value("PORT", 0, railwayPort); port > 0 {
			cfg.Server.Port = port
		}
	}
	if domain := hostname(env.String("RAILWAY_PUBLIC_DOMAIN", "")); domain != "" && loopbackURL(cfg.App.URL) {
		cfg.App.URL = "https://" + domain
	}
}

func loopbackURL(raw string) bool {
	switch hostname(raw) {
	case "", "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

func railway(env *config.Env) bool {
	return env.String("RAILWAY_PROJECT_ID", "") != "" || env.String("RAILWAY_ENVIRONMENT_NAME", "") != ""
}

func railwayPort(value string) (int, error) {
	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, errors.New("isn't a port from 1 to 65535")
	}
	return port, nil
}

// Proxies trusts Railway's edge when this process is running there, so the
// request scheme stays https behind the proxy.
func Proxies() []string {
	if onRailwayProcess() {
		return []string{"*"}
	}
	return nil
}
