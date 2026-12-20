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
	)
}
