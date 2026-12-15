// Package terms names views that have no file.
package terms

import "go.laravel.com/web"

// Show renders a view written with slashes, and one with no file.
func Show(r *web.Request) *web.Response {
	switch r.URL.Query().Get("version") {
	case "":
		return web.View("legal.terms", nil)
	case "1":
		return web.View("legal/terms", nil)
	default:
		return web.View("legal.terms_v2", nil)
	}
}
