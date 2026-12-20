package tenken

import (
	"go/ast"
	"go/types"
	"iter"
	"slices"

	"golang.org/x/tools/go/analysis"

	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/hooks"
)

// A Rule is one thing that must hold for the application's code. Check runs
// once for each package in the scope and reports what breaks the rule.
type Rule struct {
	// Name names the rule and its subtest, such as api/no-map-responses.
	Name string

	// Scope are the patterns of the packages the rule checks, such as
	// ./handlers/api/..., or every package when there are none. A rule whose
	// scope matches no package is skipped.
	Scope []string

	// Check runs once for each package in the scope and reports with
	// pass.Reportf. The rules of Tenken run a check of their own and leave it
	// nil.
	Check func(pass *Pass)

	rule check.Rule
}

func builtin(rule check.Rule) Rule {
	return Rule{Name: rule.Name, Scope: rule.Scope, rule: rule}
}

// Except exempts the directories and files that the patterns match.
func (r Rule) Except(patterns ...string) Rule {
	r.rule.Except = slices.Concat(r.rule.Except, patterns)
	r.rule.Problems = slices.Concat(r.rule.Problems, check.PatternProblems(patterns, false))

	return r
}

// Hint adds a hint to everything the rule reports, such as what to use
// instead.
func (r Rule) Hint(hint string) Rule {
	r.rule.Hint = hint

	return r
}

// Rules returns the rule alone, which makes a Rule a [Set].
func (r Rule) Rules() []Rule {
	return []Rule{r}
}

func (r Rule) check() check.Rule {
	rule := r.rule
	rule.Name = r.Name
	rule.Scope = r.Scope
	// A rule of Tenken checked its own scope, so only a scope that was changed
	// is checked again.
	if !slices.Equal(r.Scope, r.rule.Scope) {
		rule.Problems = slices.Concat(rule.Problems, check.PatternProblems(r.Scope, false))
	}
	if inspect := r.Check; inspect != nil {
		rule.Check = func(pass *check.Pass) { inspect(&Pass{Pass: pass.Pass, pass: pass}) }
	}

	return rule
}

// A Pass is one run of a rule over one package of the application: an
// [analysis.Pass] with the application around it.
type Pass struct {
	*analysis.Pass

	pass *check.Pass
}

// Dir returns the package's directory from the application's root.
func (p *Pass) Dir() string {
	return p.pass.Dir()
}

// ModulePath returns the module path of the application.
func (p *Pass) ModulePath() string {
	return p.pass.Module()
}

// In reports whether the package matches a pattern such as ./models or
// ./handlers/... .
func (p *Pass) In(patterns ...string) bool {
	return p.pass.In(patterns...)
}

// Skipf records why the rule had nothing to check in the application.
func (p *Pass) Skipf(format string, args ...any) {
	p.pass.Skipf(format, args...)
}

// CallsTo returns every call in the package of one of the functions and
// methods, written as their import path and name: "go.laravel.com/web.JSON",
// "net/http.Request.FormValue" or the builtin "panic". A call is found
// whatever name its file imports the package under. A name that does not
// exist fails the rule.
func (p *Pass) CallsTo(functions ...string) iter.Seq[*ast.CallExpr] {
	wanted := make([]check.Symbol, len(functions))
	for i, function := range functions {
		wanted[i] = check.ParseSymbol(function)
	}
	p.pass.Run().Need(wanted...)

	return func(yield func(*ast.CallExpr) bool) {
		var calls []*ast.CallExpr
		for _, file := range p.Files {
			check.References(p.TypesInfo, file, func(_ *ast.Ident, object types.Object, stack []ast.Node) {
				call := check.CalledAt(stack)
				if s, ok := check.SymbolOf(object); ok && call != nil && slices.Contains(wanted, s) {
					calls = append(calls, call)
				}
			})
		}

		for _, call := range calls {
			if !yield(call) {
				return
			}
		}
	}
}

// A Set is a list of rules: a [Rule], a chain such as
// Package("./models").NoImportsOf("./handlers"), or a [Preset].
type Set interface {
	Rules() []Rule
}

// chain is the list of rules of a chain such as
// Package("./models").NoImportsOf("./handlers"). last is where the rules that
// the most recent method added start, so that Except and Hint change those
// alone.
type chain struct {
	rules []Rule
	last  int
}

// Rules returns the rules of the chain, which makes the chain a [Set].
func (c chain) Rules() []Rule {
	return slices.Clone(c.rules)
}

func (c chain) add(rules ...check.Rule) chain {
	added := make([]Rule, len(rules))
	for i := range rules {
		added[i] = builtin(rules[i])
	}

	return c.with(added...)
}

func (c chain) with(rules ...Rule) chain {
	return chain{rules: slices.Concat(c.rules, rules), last: len(c.rules)}
}

func (c chain) changeLast(change func(rule Rule) Rule) chain {
	rules := slices.Clone(c.rules)
	for i := c.last; i < len(rules); i++ {
		rules[i] = change(rules[i])
	}

	return chain{rules: rules, last: c.last}
}

func (c chain) except(patterns []string) chain {
	return c.changeLast(func(rule Rule) Rule { return rule.Except(patterns...) })
}

func (c chain) hint(hint string) chain {
	return c.changeLast(func(rule Rule) Rule { return rule.Hint(hint) })
}

// checks returns the rules as the application checks them.
func checks(rules []Rule) []check.Rule {
	checks := make([]check.Rule, len(rules))
	for i := range rules {
		checks[i] = rules[i].check()
	}

	return checks
}

// init sets the hooks that package laravel builds its rules with.
//
//nolint:gochecknoinits // tenken sets its hooks as it initializes, like the packages of the framework
func init() {
	hooks.Set(hooks.Hooks[Rule, PackageRules]{
		Rule:   builtin,
		Part:   part,
		With:   PackageRules.with,
		Checks: checks,
	})
}
