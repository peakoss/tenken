package laravelrules

import (
	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/rules"
)

// BootstrapOnlyImportedByMainAndTests reports a package that imports
// bootstrap and is neither main nor a test.
func BootstrapOnlyImportedByMainAndTests() check.Rule {
	return rules.OnlyImportedBy("bootstrap/only-imported-by-main-and-tests", []string{bootstrapPattern}, "main and tests",
		".", bootstrapPattern, testsPattern)
}

// FactoriesOnlyImportedBySeedersAndTests reports a package that imports the
// factories and is neither a seeder nor a test.
func FactoriesOnlyImportedBySeedersAndTests() check.Rule {
	return rules.OnlyImportedBy("factories/only-imported-by-seeders-and-tests", []string{factoriesPattern}, "seeders and tests",
		factoriesPattern, seedersPattern, testsPattern)
}
