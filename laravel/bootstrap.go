package laravel

import (
	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/internal/laravelrules"
)

// BootstrapRules is the chain of rules that [Bootstrap] starts.
type BootstrapRules struct{ tenken.PackageRules }

// Bootstrap starts a chain of rules about the packages under bootstrap.
func Bootstrap() BootstrapRules { return BootstrapRules{part("bootstrap", "./bootstrap/...")} }

// OnlyImportedByMainAndTests adds bootstrap/only-imported-by-main-and-tests:
// only main and the tests import bootstrap.
func (b BootstrapRules) OnlyImportedByMainAndTests() BootstrapRules {
	return BootstrapRules{addPart(b.PackageRules, laravelrules.BootstrapOnlyImportedByMainAndTests())}
}

// All adds every built-in rule of the chain.
func (b BootstrapRules) All() BootstrapRules {
	return BootstrapRules{withPart(b.PackageRules, Bootstrap().OnlyImportedByMainAndTests().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (b BootstrapRules) Hint(hint string) BootstrapRules {
	return BootstrapRules{b.PackageRules.Hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (b BootstrapRules) Except(patterns ...string) BootstrapRules {
	return BootstrapRules{b.PackageRules.Except(patterns...)}
}

// FactoryRules is the chain of rules that [Factories] starts.
type FactoryRules struct{ tenken.PackageRules }

// Factories starts a chain of rules about the model factories in the packages
// under database/factories.
func Factories() FactoryRules { return FactoryRules{part("factories", "./database/factories/...")} }

// OnlyImportedBySeedersAndTests adds
// factories/only-imported-by-seeders-and-tests: only the seeders and the tests
// import the factories.
func (f FactoryRules) OnlyImportedBySeedersAndTests() FactoryRules {
	return FactoryRules{addPart(f.PackageRules, laravelrules.FactoriesOnlyImportedBySeedersAndTests())}
}

// All adds every built-in rule of the chain.
func (f FactoryRules) All() FactoryRules {
	return FactoryRules{withPart(f.PackageRules, Factories().OnlyImportedBySeedersAndTests().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (f FactoryRules) Hint(hint string) FactoryRules {
	return FactoryRules{f.PackageRules.Hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (f FactoryRules) Except(patterns ...string) FactoryRules {
	return FactoryRules{f.PackageRules.Except(patterns...)}
}
