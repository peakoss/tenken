package laravel

import (
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.peakoss.com/tenken"
)

func TestStrictHoldsTheRulesOfTheOtherPresets(t *testing.T) {
	t.Parallel()

	strict := names(Strict())
	for _, preset := range []tenken.Preset{Essentials(), Security(), tenken.Strict()} {
		for _, name := range names(preset) {
			if !slices.Contains(strict, name) {
				t.Errorf("Strict has no rule %s", name)
			}
		}
	}
}

func TestThePresetsHoldThoseOfPackageTenken(t *testing.T) {
	t.Parallel()

	presets := []struct {
		name            string
		laravel, tenken tenken.Preset
	}{
		{"Security", Security(), tenken.Security()},
		{"Strict", Strict(), tenken.Strict()},
	}
	for _, p := range presets {
		held := names(p.laravel)
		for _, name := range names(p.tenken) {
			if !slices.Contains(held, name) {
				t.Errorf("laravel.%s has no rule %s of tenken.%s", p.name, name, p.name)
			}
		}
	}
}

func TestEveryRuleIsDescribedInTheDocs(t *testing.T) {
	t.Parallel()

	docs, err := os.ReadFile("../docs/rules.md")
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

	readme, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}

	count := func(preset tenken.Preset) string { return strconv.Itoa(len(preset.Rules())) }
	counts := []string{
		"| `laravel.Essentials()`    | " + count(Essentials()) + " ",
		"| `laravel.Security()`      | " + count(Security()) + " ",
		"| `laravel.Strict()`        | " + count(Strict()) + " ",
		"| `laravel.ActionPattern()` | " + count(ActionPattern()) + " ",
		"| `tenken.Security()`       | " + count(tenken.Security()) + " ",
		"| `tenken.Strict()`         | " + count(tenken.Strict()) + " ",
		"Six presets, " + count(everyRule()) + " rules",
	}
	for _, c := range counts {
		if !strings.Contains(string(readme), c) {
			t.Errorf("README.md does not say %q", c)
		}
	}
}

func names(set tenken.Set) []string {
	rules := set.Rules()
	names := make([]string, len(rules))
	for i := range rules {
		names[i] = rules[i].Name
	}

	return names
}
