package laravel

import (
	"go.peakoss.com/tenken/internal/laravelrules"
)

// FormRules is the chain of rules that [Forms] starts.
type FormRules struct{ chain }

// Forms starts a chain of rules about the forms: the structs whose Rules
// method binds rules to their fields with rule.Field, wherever they are. A
// validation.Sometimes[T] field and a pointer are checked like the T they
// hold.
func Forms() FormRules { return FormRules{} }

// NoUnboundedStrings adds forms/no-unbounded-strings: every string field of a
// form has a maximum length, with rule.Max, rule.Between or rule.Size, which
// count characters, or a rule that fixes its shape, such as rule.In,
// rule.UUID or rule.Email. The strings of a list have theirs in rule.Each.
// Without a maximum, a user can send a title as large as the request may be.
func (f FormRules) NoUnboundedStrings() FormRules {
	return FormRules{f.add(laravelrules.FormsNoUnboundedStrings())}
}

// NoUnboundedNumbers adds forms/no-unbounded-numbers: every number field of a
// form, an integer, a float, a numeric.Decimal or a big.Int, has a maximum,
// with rule.Max, rule.Between, rule.Size or rule.In. The numbers of a list
// have theirs in rule.Each. Without a maximum, a user can ask for a page of a
// billion rows.
func (f FormRules) NoUnboundedNumbers() FormRules {
	return FormRules{f.add(laravelrules.FormsNoUnboundedNumbers())}
}

// NoMissingMinimums adds forms/no-missing-minimums: every string and number
// field of a form says where it starts too. A number has rule.Min or
// rule.Between, or is unsigned. A string has rule.Required or rule.Min, or is
// a pointer, which is nil when the user left it empty. The maximum is what
// keeps a request small, the minimum is written down so nobody has to guess
// whether -1 or an empty title was meant to pass.
func (f FormRules) NoMissingMinimums() FormRules {
	return FormRules{f.add(laravelrules.FormsNoMissingMinimums())}
}

// All adds every built-in rule of the chain.
func (f FormRules) All() FormRules {
	return FormRules{f.with(Forms().NoUnboundedStrings().NoUnboundedNumbers().NoMissingMinimums().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (f FormRules) Hint(hint string) FormRules {
	return FormRules{f.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (f FormRules) Except(patterns ...string) FormRules {
	return FormRules{f.except(patterns)}
}
