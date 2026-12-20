// Package tenken is a security and architecture linter for Go that runs as a
// test:
//
//	func TestArch(t *testing.T) {
//		tenken.Test(t, tenken.Strict())
//	}
//
// [Security] and [Strict] are the presets for any Go application, a chain
// such as App().NoInit().NoPrint() adds rules one by one, [Package] starts a
// custom rule, and a [Rule] can be written in Go. The rules for Laravel Go
// applications are in go.peakoss.com/tenken/laravel.
//
// Every rule is described in
// https://github.com/peakoss/tenken/blob/main/docs/rules.md.
package tenken

import (
	"fmt"
	"os"
	"slices"
	"sync"
	"testing"

	"go.peakoss.com/tenken/internal/check"
)

// Test checks the application that holds the test against the rules and
// prints a report of them. Every rule is a subtest named after it, so -run
// picks the rules to check, and go test -json reports them one by one.
func Test(t *testing.T, sets ...Set) {
	t.Helper()

	preset := Preset{}.With(sets...)
	for _, name := range preset.unknown {
		t.Errorf("tenken: Without: the preset has no rule %s", name)
	}

	app, err := load(".")
	if err != nil {
		t.Fatal(err)
	}

	format := check.FormatFromEnv()
	rules := preset.checks()
	app.Resolve(rules...)

	var results []check.Result
	for i := range rules {
		t.Run(rules[i].Name, func(t *testing.T) {
			result := check.Result{Rule: rules[i].Name}
			result.Violations, result.Skipped = app.Check(&rules[i])
			results = append(results, result)

			if format.Line {
				printLines(t, result)
			}
		})
	}
	if format.Line || len(results) == 0 {
		return
	}

	if _, err := fmt.Fprint(os.Stdout, app.Report(results, format.Color)); err != nil {
		t.Error(err)
	}
	if slices.ContainsFunc(results, check.Result.Failed) {
		t.Fail()
	}
}

var (
	loading sync.Mutex
	loaded  = map[string]*check.App{}
)

// load loads the application that holds dir once for every test of the
// process.
func load(dir string) (*check.App, error) {
	root, err := check.ModuleRoot(dir)
	if err != nil {
		return nil, err
	}

	loading.Lock()
	defer loading.Unlock()

	if app, ok := loaded[root]; ok {
		return app, nil
	}
	app, err := check.Load(root)
	if err != nil {
		return nil, err
	}
	loaded[root] = app

	return app, nil
}

// printLines prints the violations of a rule one a line and fails or skips
// the subtest of the rule.
func printLines(t *testing.T, result check.Result) {
	t.Helper()

	for _, violation := range result.Violations {
		printLine(t, violation.String())
	}
	switch {
	case result.Failed():
		t.Fail()
	case result.Skipped != "":
		printLine(t, result.Skipped)
		t.SkipNow()
	}
}

// printLine prints a line to the output of the test as it is, without the
// file and line of the call that t.Log adds.
func printLine(t *testing.T, line string) {
	t.Helper()

	if _, err := fmt.Fprintln(t.Output(), line); err != nil {
		t.Error(err)
	}
}
