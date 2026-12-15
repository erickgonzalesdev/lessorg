package bootstrap

import (
	"net/url"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/resources"
	"app/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: Apply,
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			if proxies := Proxies(); len(proxies) > 0 {
				m.Proxies = proxies
			}
			m.Replace(middleware.TrustHosts{Hosts: trustedHosts(cfg)})
			m.Web.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
				res := next(r)
				if res != nil && res.Header.Get("Cache-Control") == "" {
					res.Header.Set("Cache-Control", "no-store")
				}
				return res
			}))
		},
		Views: resources.Views,
	}
}

func trustedHosts(cfg *config.Config) []string {
	hosts := []string{"localhost", "127.0.0.1", "::1", "healthcheck.railway.app"}
	// Railway assigns the public name when the domain is generated, which can
	// be after the process is built. Trust the suffix instead of one snapshot.
	if onRailwayProcess() {
		hosts = append(hosts, "*.up.railway.app", "*.railway.internal")
	}
	hosts = addHost(hosts, hostname(cfg.App.URL))
	hosts = addHost(hosts, hostname(os.Getenv("RAILWAY_PUBLIC_DOMAIN")))
	hosts = addHost(hosts, hostname(os.Getenv("RAILWAY_PRIVATE_DOMAIN")))
	return hosts
}

func onRailwayProcess() bool {
	return os.Getenv("RAILWAY_PROJECT_ID") != "" || os.Getenv("RAILWAY_ENVIRONMENT_NAME") != ""
}

func addHost(hosts []string, host string) []string {
	host = strings.ToLower(strings.TrimSpace(host))
	switch host {
	case "", "localhost", "127.0.0.1", "::1", "healthcheck.railway.app":
		return hosts
	}
	return append(hosts, host, "*."+host)
}

func hostname(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Hostname())
}
