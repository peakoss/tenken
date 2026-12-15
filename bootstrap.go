package tenken

import (
	"go.peakoss.com/tenken/internal/rules"
)

// BootstrapRules is the chain of rules that [Bootstrap] starts.
type BootstrapRules struct{ PackageRules }

// Bootstrap starts a chain of rules about the packages under bootstrap.
func Bootstrap() BootstrapRules { return BootstrapRules{part("bootstrap", "./bootstrap/...")} }

// OnlyImportedByMainAndTests adds bootstrap/only-imported-by-main-and-tests:
// only main and the tests import bootstrap.
func (b BootstrapRules) OnlyImportedByMainAndTests() BootstrapRules {
	return BootstrapRules{b.add(rules.BootstrapOnlyImportedByMainAndTests())}
}

// All adds every built-in rule of the chain.
func (b BootstrapRules) All() BootstrapRules {
	return BootstrapRules{b.with(Bootstrap().OnlyImportedByMainAndTests().rules...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (b BootstrapRules) Hint(hint string) BootstrapRules {
	return BootstrapRules{b.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (b BootstrapRules) Except(patterns ...string) BootstrapRules {
	return BootstrapRules{b.except(patterns)}
}

// FactoryRules is the chain of rules that [Factories] starts.
type FactoryRules struct{ PackageRules }

// Factories starts a chain of rules about the model factories in the packages
// under database/factories.
func Factories() FactoryRules { return FactoryRules{part("factories", "./database/factories/...")} }

// OnlyImportedBySeedersAndTests adds
// factories/only-imported-by-seeders-and-tests: only the seeders and the tests
// import the factories.
func (f FactoryRules) OnlyImportedBySeedersAndTests() FactoryRules {
	return FactoryRules{f.add(rules.FactoriesOnlyImportedBySeedersAndTests())}
}

// All adds every built-in rule of the chain.
func (f FactoryRules) All() FactoryRules {
	return FactoryRules{f.with(Factories().OnlyImportedBySeedersAndTests().rules...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (f FactoryRules) Hint(hint string) FactoryRules {
	return FactoryRules{f.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (f FactoryRules) Except(patterns ...string) FactoryRules {
	return FactoryRules{f.except(patterns)}
}
