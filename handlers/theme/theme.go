package theme

import (
	"net/http"
	"time"

	"go.laravel.com/cookie"
	"go.laravel.com/web"

	"app/page"
)

type input struct {
	Theme string `json:"theme"`
	Next  string `json:"next"`
}

func Update(r *web.Request) *web.Response {
	in, err := r.Bind[input]()
	if err != nil {
		return web.Fail(err)
	}
	switch in.Theme {
	case "light", "dark", "system":
	default:
		return web.Text("unknown theme").WithStatus(http.StatusBadRequest)
	}
	return web.Redirect(page.SafeNext(in.Next)).
		WithStatus(http.StatusSeeOther).
		WithCookie(cookie.New("theme", in.Theme, 400*24*time.Hour))
}
