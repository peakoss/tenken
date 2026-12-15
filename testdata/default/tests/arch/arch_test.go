package arch

import (
	"testing"

	"go.peakoss.com/tenken"
)

func TestArch(t *testing.T) {
	tenken.Test(t,
		tenken.Strict(),
		tenken.App().NoPrint(),
		tenken.App().NoCallsTo("database/sql.Open").Hint("use the connection db.From(ctx) returns"),
	)
}
