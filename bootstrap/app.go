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
	hosts = addHost(hosts, hostname(cfg.App.URL))
	hosts = addHost(hosts, os.Getenv("RAILWAY_PUBLIC_DOMAIN"))
	hosts = addHost(hosts, os.Getenv("RAILWAY_PRIVATE_DOMAIN"))
	return hosts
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
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Hostname())
}
