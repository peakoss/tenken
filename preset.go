package tenken

import (
	"slices"

	"go.peakoss.com/tenken/internal/check"
)

// A Preset is a list of rules with one rule of each name.
type Preset struct {
	rules   []Rule
	unknown []string
}

// Essentials returns the rules for every Laravel Go application, with the
// conventions of the docs.
func Essentials() Preset {
	return Preset{}.With(
		Migrations().NoMisorderedMigrations().NoUnregisteredMigrations(),
		Database().All(),
		Models().NoExposedSecrets(),
		Handlers().NoMassAssignment(),
		Forms().NoUnboundedStrings().NoUnboundedNumbers(),
		Policies().OnlyAbilities(),
		Jobs().NoUnregisteredJobs(),
		Listeners().NoUnregisteredListeners(),
		Commands().NoUnregisteredCommands(),
		Routes().NoUnknownNames(),
		Inertia().All(),
		Views().All(),
	)
}

// Security returns the rules about authorization, input, secrets and
// cryptography.
func Security() Preset {
	return Preset{}.With(
		Handlers().NoUnauthorizedChanges().NoValidationBeforeAuthorization().NoMassAssignment().NoUnvalidatedInput(),
		Forms().NoUnboundedStrings().NoUnboundedNumbers(),
		Models().NoExposedSecrets(),
		App().NoWeakCrypto().NoMathRand().NoUnsafe(),
	)
}

// Strict returns the rules for Laravel Go applications with strict
// conventions, such as no column defaults, and is the preset to start with. It
// holds [Essentials] and [Security], and every rule but those of
// [ActionPattern] and app/no-print.
func Strict() Preset {
	return Preset{}.With(
		Migrations().All(),
		Database().All(),
		Models().All(),
		Handlers().All(),
		Forms().All(),
		Policies().All(),
		Events().All(),
		Jobs().All(),
		Listeners().All(),
		Commands().All(),
		Routes().All(),
		Inertia().All(),
		Views().All(),
		Bootstrap().All(),
		Factories().All(),
		Env().All(),
		App().All(),
	).Without(
		Handlers().NoMultipleActions().NoSideEffects(),
		App().NoPrint(),
	)
}

// ActionPattern returns the rules of the action pattern, which the
// documentation does not ask for: every change of state is a plain function of
// the actions package, such as actions.PublishPost, and a handler calls one of
// them and changes nothing itself. Add it to Strict.
func ActionPattern() Preset {
	return Preset{}.With(
		Actions().All(),
		Handlers().NoMultipleActions().NoSideEffects(),
	)
}

// Rules returns the rules in the order they run.
func (p Preset) Rules() []Rule {
	return slices.Clone(p.rules)
}

// With adds rules. A rule replaces the rule of the same name.
func (p Preset) With(sets ...Set) Preset {
	p.rules = slices.Clone(p.rules)
	for _, set := range sets {
		if preset, ok := set.(Preset); ok {
			p.unknown = slices.Concat(p.unknown, preset.unknown)
		}
		rules := set.Rules()
		for i := range rules {
			if at := slices.IndexFunc(p.rules, func(existing Rule) bool { return existing.Name == rules[i].Name }); at >= 0 {
				p.rules[at] = rules[i]
			} else {
				p.rules = append(p.rules, rules[i])
			}
		}
	}

	return p
}

// Without removes rules, named as they are added.
func (p Preset) Without(sets ...Set) Preset {
	for _, set := range sets {
		for _, name := range names(set) {
			kept := slices.DeleteFunc(slices.Clone(p.rules), func(existing Rule) bool { return existing.Name == name })
			if len(kept) == len(p.rules) {
				p.unknown = append(slices.Clone(p.unknown), name)
			}
			p.rules = kept
		}
	}

	return p
}

// Except exempts the directories and files that the patterns match from every
// rule.
func (p Preset) Except(patterns ...string) Preset {
	rules := make([]Rule, len(p.rules))
	for i := range p.rules {
		rules[i] = p.rules[i].Except(patterns...)
	}
	p.rules = rules

	return p
}

func (p Preset) checks() []check.Rule {
	checks := make([]check.Rule, len(p.rules))
	for i := range p.rules {
		checks[i] = p.rules[i].check()
	}

	return checks
}

func names(set Set) []string {
	rules := set.Rules()
	names := make([]string, len(rules))
	for i := range rules {
		names[i] = rules[i].Name
	}

	return names
}
