package check

import (
	"fmt"
	"strings"
)

// A Result is what one rule found.
type Result struct {
	Rule       string
	Violations []Violation
	Skipped    string
}

// Failed reports whether the rule found a violation.
func (r Result) Failed() bool {
	return len(r.Violations) > 0
}

// Report writes the rules that passed, the violations of the others and the
// counts:
//
//	✓ handlers/no-mass-assignment
//	- views/no-unknown-views: no resources/views directory
//
//	error[routes/no-unknown-names]: no route is named "posts.list"
//	   --> handlers/posts/posts.go:115:27
//
//	1 passed, 1 failed, 1 skipped
func (a *App) Report(results []Result, color bool) string {
	paint := painter(color)

	var rules, sections []string
	var failed, skipped int
	for _, result := range results {
		switch {
		case result.Failed():
			failed++
			for _, violation := range result.Violations {
				sections = append(sections, strings.TrimSuffix(a.Format(result.Rule, violation, color), "\n"))
			}
		case result.Skipped != "":
			skipped++
			rules = append(rules, paint(yellow, "-")+" "+result.Rule+": "+result.Skipped)
		default:
			rules = append(rules, paint(green, "✓")+" "+result.Rule)
		}
	}
	if len(rules) > 0 {
		sections = append([]string{strings.Join(rules, "\n")}, sections...)
	}
	sections = append(sections, fmt.Sprintf("%d passed, %d failed, %d skipped", len(results)-failed-skipped, failed, skipped))

	lines := strings.Split(strings.Join(sections, "\n\n"), "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = "  " + line
		}
	}

	return "\n" + strings.Join(lines, "\n") + "\n\n"
}
