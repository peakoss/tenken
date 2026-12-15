package welcome

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	if r.FormValue("ref") != "" || r.ParseForm() != nil {
		return web.Back()
	}

	return inertia.Render("welcome")
}

func Store(r *web.Request) *web.Response {
	if r.Form.Get("ref") != "" || len(r.PostForm) > 0 || r.MultipartForm != nil || r.Body == nil {
		return web.Back()
	}

	return web.Back()
}
