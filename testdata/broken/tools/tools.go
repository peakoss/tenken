// Package tools imports what only main, the seeders and the tests may.
package tools

import (
	"app/bootstrap"
	"app/database/factories"
	"app/routes"
)

var (
	_ = bootstrap.Options
	_ = factories.Post
	_ = routes.Web
)
