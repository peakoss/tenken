package rules

import (
	"regexp"
	"slices"
	"strings"

	"go.peakoss.com/tenken/internal/check"
)

var (
	migrationName = regexp.MustCompile(`^\d{4}_\d{2}_\d{2}_\d{6}_([a-z][a-z0-9]*)(_[a-z0-9]+)+$`)
)

// MigrationsNoMalformedNames reports a migration that is not named
// yyyy_mm_dd_hhmmss_verb_what, with one of the verbs.
func MigrationsNoMalformedNames(verbs []string) check.Rule {
	return migrationRule("migrations/no-malformed-names", func(pass *check.Pass, list *migrationList) {
		for _, migration := range list.entries {
			if migration.name == "" {
				continue
			}

			switch match := migrationName.FindStringSubmatch(migration.name); {
			case match == nil:
				pass.Reportf(migration.at.Pos(), "migration name %q should have the form yyyy_mm_dd_hhmmss_verb_what", migration.name)
			case !slices.Contains(verbs, match[1]):
				pass.Reportf(migration.at.Pos(), "migration name %q should start with one of: %s", migration.name, strings.Join(verbs, ", "))
			}
		}
	})
}

// MigrationsNoMisorderedMigrations reports a migration that migrations.All
// lists before an older one, or twice.
func MigrationsNoMisorderedMigrations() check.Rule {
	return migrationRule("migrations/no-misordered-migrations", func(pass *check.Pass, list *migrationList) {
		seen := map[string]bool{}
		latest := ""
		for _, migration := range list.entries {
			switch {
			case migration.name == "":
				continue
			case seen[migration.name]:
				pass.Reportf(migration.at.Pos(), "migration %q is listed twice", migration.name)
			case migration.name < latest:
				pass.Reportf(migration.at.Pos(), "migration %q should be listed before %q", migration.name, latest)
			default:
				latest = migration.name
			}
			seen[migration.name] = true
		}
	})
}
