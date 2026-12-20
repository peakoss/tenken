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

// Security returns the security rules for any Go application: no weak
// cryptography, no predictable random numbers and no unsafe.
func Security() Preset {
	return Preset{}.With(
		App().NoWeakCrypto().NoMathRand().NoUnsafe(),
	)
}

// Strict returns the rules for any Go application with strict conventions.
// It holds [Security].
func Strict() Preset {
	return Preset{}.With(
		App().NoInit().NoSleep().NoExit().NoBackgroundContext(),
		Security(),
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
	return checks(p.rules)
}

func names(set Set) []string {
	rules := set.Rules()
	names := make([]string, len(rules))
	for i := range rules {
		names[i] = rules[i].Name
	}

	return names
}
