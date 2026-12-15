package rules

import (
	"go.peakoss.com/tenken/internal/check"
)

// BootstrapOnlyImportedByMainAndTests reports a package that imports
// bootstrap and is neither main nor a test.
func BootstrapOnlyImportedByMainAndTests() check.Rule {
	return OnlyImportedBy("bootstrap/only-imported-by-main-and-tests", []string{bootstrapPattern}, "main and tests",
		".", bootstrapPattern, testsPattern)
}
