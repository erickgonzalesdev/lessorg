package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/outline"
	"app/handlers/theme"
	"app/page"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", outline.Index)
	route.Get("/z/{id}", outline.Zoom)
	route.Post("/nodes/{id}/toggle", outline.Toggle)
	route.Get("/read/{id}", outline.Read)
	route.Get("/edit/{id}", outline.Edit)
	route.Post("/edit/{id}", outline.Save)
	route.Get("/new", outline.New)
	route.Post("/new", outline.Create)
	route.Get("/tags", outline.Tags)
	route.Get("/tags/{tag}", outline.Tag)
	route.Post("/theme", theme.Update)
	route.Get("/favicon.ico", func(*web.Request) *web.Response {
		return web.NoContent()
	})
	route.Fallback(func(r *web.Request) *web.Response {
		return web.View("notfound", page.New(r, "Not found", "")).WithStatus(http.StatusNotFound)
	})
}
