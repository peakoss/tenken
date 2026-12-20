package laravelrules

import (
	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/rules"
)

// PoliciesOnlyAbilities reports a policy that does not return an ability.
func PoliciesOnlyAbilities() check.Rule {
	return check.Rule{
		Name:  "policies/only-abilities",
		Scope: []string{policiesPattern},
		Check: func(pass *check.Pass) {
			for _, function := range check.ExportedFunctions(pass.Pkg) {
				results := function.Signature().Results()
				returns := "nothing"
				switch {
				case results.Len() == 1:
					result := results.At(0).Type()
					if check.IsNamed(result, authPath, "Ability") || check.IsNamed(result, authPath, "GuestAbility") {
						continue
					}
					returns = check.TypeString(result)
				case results.Len() > 1:
					returns = check.TypeString(results)
				}
				pass.Reportf(function.Pos(), "policy %s should return an auth.Ability or auth.GuestAbility, not %s", function.Name(), returns)
			}
		},
	}
}

// PoliciesNoUpwardImports reports a policy that imports a package that uses
// the policies.
func PoliciesNoUpwardImports() check.Rule {
	return rules.NoImportsOf("policies/no-upward-imports", []string{policiesPattern},
		layer("actions", "bootstrap", "commands", "database", "handlers", "jobs", "listeners", "routes")...)
}

// EventsNoUpwardImports reports an event that imports a package that uses the
// events.
func EventsNoUpwardImports() check.Rule {
	return rules.NoImportsOf("events/no-upward-imports", []string{"./events/..."}, layer(dependents...)...)
}
