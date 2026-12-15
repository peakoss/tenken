package arch

import (
	"testing"

	"go.peakoss.com/tenken"
)

func TestArch(t *testing.T) {
	tenken.Test(t,
		tenken.Strict(),
		tenken.ActionPattern(),
		tenken.App().NoPrint(),
		tenken.Package("./forms").OnlyImportedBy("./handlers/...", "./actions"),
		tenken.App().NoCallsTo("database/sql.Open").Hint("use the connection db.From(ctx) returns"),
	)
}
