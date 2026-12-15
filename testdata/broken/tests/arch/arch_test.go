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
	)
}
