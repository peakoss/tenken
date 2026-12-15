package check

import (
	"cmp"
	"fmt"
	"go/token"
	"os"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// A Rule is one thing that must hold for the application's code.
type Rule struct {
	Name string

	// Check runs once for each package in scope and reports with Reportf.
	Check func(pass *Pass)

	// Whole runs once for the application, for a rule that compares packages
	// or reads files that are not Go.
	Whole func(run *Run)

	// Scope are the patterns of the packages the rule is about, every package
	// when there are none. A rule whose scope matches no package is skipped.
	Scope []string

	// Needs are the symbols the rule looks for. One that does not exist fails
	// the rule, so a renamed function never passes unseen.
	Needs []Symbol

	// Problems are the mistakes in how the rule was configured, such as a
	// pattern of Scope or Except that leaves the application. Any of them
	// fails the rule.
	Problems []string

	// Except are the patterns of the code the rule leaves out.
	Except []string

	// Hint is added to everything the rule reports.
	Hint string
}

// A Violation is what breaks a rule, and where, when it is in a file.
type Violation struct {
	File         string
	Line, Column int
	Message      string
	Hint         string
}

func (v Violation) String() string {
	if v.File == "" {
		return v.Text()
	}

	return fmt.Sprintf("%s:%d:%d: %s", v.File, v.Line, v.Column, v.Text())
}

// Text returns the message, with the hint after it.
func (v Violation) Text() string {
	if v.Hint == "" {
		return v.Message
	}

	return v.Message + ": " + v.Hint
}

// Check checks the application against the rule. It returns what breaks the
// rule or, when nothing does, why the rule had nothing to check, if it had
// nothing.
func (a *App) Check(rule *Rule) ([]Violation, string) {
	if rule.Check == nil && rule.Whole == nil {
		return []Violation{{Message: "tenken: the rule has no Check function"}}, ""
	}
	if len(rule.Problems) > 0 {
		violations := make([]Violation, len(rule.Problems))
		for i, problem := range rule.Problems {
			violations[i] = Violation{Message: problem}
		}

		return violations, ""
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	a.resolve([]Rule{*rule})
	r := &Run{app: a, rule: rule}
	for _, problem := range a.undefined(rule.Needs) {
		r.violations = append(r.violations, Violation{Message: problem})
	}

	scope := rule.Scope
	if len(scope) == 0 {
		scope = []string{Everything}
	}
	passes := r.Passes(scope...)
	if len(passes) == 0 {
		return r.violations, "no package in " + strings.Join(scope, " or ")
	}

	if rule.Whole != nil {
		rule.Whole(r)
	}
	if rule.Check != nil {
		for _, pass := range passes {
			rule.Check(pass)
		}
	}

	slices.SortStableFunc(r.violations, func(x, y Violation) int {
		return cmp.Or(cmp.Compare(x.File, y.File), cmp.Compare(x.Line, y.Line), cmp.Compare(x.Column, y.Column))
	})
	if r.violations = slices.Compact(r.violations); len(r.violations) > 0 {
		return r.violations, ""
	}

	return nil, r.skipped
}

// A Run is one rule checked against the application.
type Run struct {
	app        *App
	rule       *Rule
	violations []Violation
	skipped    string
}

func (r *Run) App() *App {
	return r.app
}

// Passes returns a pass for every package that one of the patterns matches.
func (r *Run) Passes(patterns ...string) []*Pass {
	var passes []*Pass
	for _, pkg := range r.app.packages {
		dir := Dir(pkg.PkgPath, r.app.module)
		if !MatchAny(patterns, dir) {
			continue
		}

		passes = append(passes, &Pass{
			Pass: &analysis.Pass{
				Analyzer:     &analysis.Analyzer{Name: "tenken", Doc: r.rule.Name},
				Fset:         pkg.Fset,
				Files:        pkg.Syntax,
				OtherFiles:   pkg.OtherFiles,
				IgnoredFiles: pkg.IgnoredFiles,
				Pkg:          pkg.Types,
				TypesInfo:    pkg.TypesInfo,
				TypesSizes:   pkg.TypesSizes,
				Module:       &analysis.Module{Path: r.app.module},
				Report:       func(diagnostic analysis.Diagnostic) { r.report(diagnostic.Pos, diagnostic.Message) },
				ReadFile:     os.ReadFile,
			},
			run: r,
			dir: dir,
		})
	}

	return passes
}

// Need reports every symbol that does not exist in the version of its package
// that the application uses, as the needs of the rule are. It is for the
// symbols a rule only learns of while it runs.
func (r *Run) Need(symbols ...Symbol) {
	needed := Rule{Needs: symbols}
	r.app.resolve([]Rule{needed})
	for _, problem := range r.app.undefined(symbols) {
		r.violations = append(r.violations, Violation{Message: problem})
	}
}

func (r *Run) Reportf(pos token.Pos, format string, args ...any) {
	r.report(pos, fmt.Sprintf(format, args...))
}

// Skipf records why the rule had nothing to check, unless it has a reason
// already.
func (r *Run) Skipf(format string, args ...any) {
	if r.skipped == "" {
		r.skipped = fmt.Sprintf(format, args...)
	}
}

// report records a violation at pos, unless it is in a generated file or one
// the rule leaves out.
func (r *Run) report(pos token.Pos, message string) {
	position := r.app.fset.Position(pos)
	if !position.IsValid() {
		r.violations = append(r.violations, Violation{Message: message, Hint: r.rule.Hint})
		return
	}

	file := r.app.relative(position.Filename)
	if r.app.generated[position.Filename] || MatchAnyFile(r.rule.Except, file) {
		return
	}
	r.violations = append(r.violations, Violation{File: file, Line: position.Line, Column: position.Column, Message: message, Hint: r.rule.Hint})
}

// A Pass is one run of a rule over one package of the application: an
// [analysis.Pass] with the application around it.
type Pass struct {
	*analysis.Pass

	run *Run
	dir string
}

func (p *Pass) Run() *Run {
	return p.run
}

// Dir returns the package's directory from the application's root.
func (p *Pass) Dir() string {
	return p.dir
}

// Name names the package in what a rule reports: its directory, or main.
func (p *Pass) Name() string {
	return cmp.Or(p.dir, "main")
}

func (p *Pass) Module() string {
	return p.run.app.module
}

// In reports whether the package matches a pattern such as ./models or
// ./handlers/... .
func (p *Pass) In(patterns ...string) bool {
	return MatchAny(patterns, p.dir)
}

// Inside reports whether an import path is a package of the application.
func (p *Pass) Inside(importPath string) bool {
	return Within(importPath, p.run.app.module)
}

// Imports reports whether a pattern matches an imported package.
func (p *Pass) Imports(pattern, importPath string) bool {
	return MatchImport(pattern, importPath, p.run.app.module)
}

// Skipf records why the rule had nothing to check in the application.
func (p *Pass) Skipf(format string, args ...any) {
	p.run.Skipf(format, args...)
}

func (p *Pass) Filename(pos token.Pos) string {
	return p.Fset.Position(pos).Filename
}

func (p *Pass) Calls(visit func(call Call)) {
	Calls(p.TypesInfo, p.Files, visit)
}
