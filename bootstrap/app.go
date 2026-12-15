package bootstrap

import (
	"net/url"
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
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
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
	hosts := []string{"localhost", "127.0.0.1", "::1"}
	if host := hostname(cfg.App.URL); host != "" {
		hosts = append(hosts, host, "*."+host)
	}
	return hosts
}

func hostname(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Hostname())
}
