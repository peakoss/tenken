package arch

import (
	"testing"

	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/laravel"
)

func TestArch(t *testing.T) {
	tenken.Test(t,
		laravel.Strict(),
		laravel.ActionPattern(),
		tenken.App().NoPrint(),
		tenken.Package("./forms").OnlyImportedBy("./handlers/...", "./actions"),
		tenken.App().NoCallsTo("database/sql.Open").Hint("use the connection db.From(ctx) returns"),
	)
}
