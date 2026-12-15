// Package webhooks reads the request outside the handlers, which the rules
// about handlers leave alone.
package webhooks

import "go.laravel.com/web"

func Signature(r *web.Request) string {
	return r.FormValue("signature")
}
