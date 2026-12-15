package rules

import (
	"go.peakoss.com/tenken/internal/check"
)

// AppNoInit reports an init function.
func AppNoInit() check.Rule {
	return NoInit("app/no-init", nil)
}
