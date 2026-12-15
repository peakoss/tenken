package tenken

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func TestWithReplacesTheRuleOfTheSameName(t *testing.T) {
	t.Parallel()

	preset := Preset{}.With(Rule{Name: "a"}, Rule{Name: "b"}).With(Rule{Name: "a"}.Hint("replaced"))

	if got := names(preset); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("With gave the preset the rules %v, want a and b", got)
	}
	if got := preset.Rules()[0].rule.Hint; got != "replaced" {
		t.Errorf("With gave the rule a the hint %q, want replaced", got)
	}
}

func TestWithoutReportsARuleThePresetNeverHad(t *testing.T) {
	t.Parallel()

	preset := Preset{}.With(Rule{Name: "a"}, Rule{Name: "b"}).Without(Rule{Name: "b"}, Rule{Name: "c"})

	if got := names(preset); !slices.Equal(got, []string{"a"}) {
		t.Errorf("Without left the rules %v, want a", got)
	}
	if !slices.Equal(preset.unknown, []string{"c"}) {
		t.Errorf("Without reported %v as unknown, want c", preset.unknown)
	}
}

func TestStrictHoldsTheRulesOfTheOtherPresets(t *testing.T) {
	t.Parallel()

	strict := names(Strict())
	for _, preset := range []Preset{Essentials(), Security()} {
		for _, name := range names(preset) {
			if !slices.Contains(strict, name) {
				t.Errorf("Strict has no rule %s", name)
			}
		}
	}
}

func TestEveryRuleIsDescribedInTheDocs(t *testing.T) {
	t.Parallel()

	docs, err := os.ReadFile("docs/rules.md")
	if err != nil {
		t.Fatal(err)
	}

	for _, name := range names(everyRule()) {
		if !strings.Contains(string(docs), "| `"+name+"` ") {
			t.Errorf("docs/rules.md has no row for %s", name)
		}
	}
}

func TestTheReadmeCountsTheRules(t *testing.T) {
	t.Parallel()

	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}

	counts := []string{
		"| `tenken.Essentials()`    | " + strconv.Itoa(len(Essentials().Rules())) + " ",
		"| `tenken.Security()`      | " + strconv.Itoa(len(Security().Rules())) + " ",
		"| `tenken.Strict()`        | " + strconv.Itoa(len(Strict().Rules())) + " ",
		"| `tenken.ActionPattern()` | " + strconv.Itoa(len(ActionPattern().Rules())) + " ",
		"Four presets, " + strconv.Itoa(len(everyRule().Rules())) + " rules",
	}
	for _, count := range counts {
		if !strings.Contains(string(readme), count) {
			t.Errorf("README.md does not say %q", count)
		}
	}
}
