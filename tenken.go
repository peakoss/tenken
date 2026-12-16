// Package tenken is a security and architecture linter for Laravel Go
// applications that runs as a test:
//
//	func TestArch(t *testing.T) {
//		tenken.Test(t, tenken.Strict())
//	}
//
// Every rule runs as a subtest named after it, such as
// handlers/no-unauthorized-changes. [Essentials], [Security], [Strict] and
// [ActionPattern] are the presets, a chain such as
// Handlers().NoUnauthorizedChanges().NoMassAssignment() adds rules one by one,
// and [Package] starts a custom rule.
//
// Every rule is described in
// https://github.com/peakoss/tenken/blob/main/docs/rules.md.
package tenken

import (
	"fmt"
	"sync"
	"testing"

	"go.peakoss.com/tenken/internal/check"
)

// Test checks the application that holds the test against the rules, each in
// a subtest named after the rule.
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
	for i := range rules {
		t.Run(rules[i].Name, func(t *testing.T) {
			violations, skipped := app.Check(&rules[i])

			for _, violation := range violations {
				printLine(t, app.Format(violation, format))
			}
			switch {
			case len(violations) > 0:
				t.Fail()
			case skipped != "":
				printLine(t, skipped)
				t.SkipNow()
			}
		})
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

// printLine prints a line to the output of the test as it is, without the
// file and line of the call that t.Log adds.
func printLine(t *testing.T, line string) {
	t.Helper()

	if _, err := fmt.Fprintln(t.Output(), line); err != nil {
		t.Error(err)
	}
}
