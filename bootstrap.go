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
