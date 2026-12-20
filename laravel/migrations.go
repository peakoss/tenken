package laravel

import (
	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/internal/laravelrules"
)

// MigrationRules is the chain of rules that [Migrations] starts.
type MigrationRules struct{ tenken.PackageRules }

// Migrations starts a chain of rules about the migrations in
// database/migrations and the migrations.All list that registers them.
func Migrations() MigrationRules { return MigrationRules{part("migrations", "./database/migrations")} }

// MigrationVerbs are the words a migration's name may start with after its
// time.
var MigrationVerbs = []string{"add", "backfill", "change", "create", "drop", "index", "rename"}

// NoMalformedNames adds migrations/no-malformed-names: every migration in
// migrations.All is named for its time and what it does,
// yyyy_mm_dd_hhmmss_verb_what. The verb is one of the verbs, or of
// [MigrationVerbs] when none are given.
func (m MigrationRules) NoMalformedNames(verbs ...string) MigrationRules {
	if len(verbs) == 0 {
		verbs = MigrationVerbs
	}

	return MigrationRules{addPart(m.PackageRules, laravelrules.MigrationsNoMalformedNames(verbs))}
}

// NoMisorderedMigrations adds migrations/no-misordered-migrations:
// migrations.All lists the migrations in the order of their time, oldest
// first, and none twice.
func (m MigrationRules) NoMisorderedMigrations() MigrationRules {
	return MigrationRules{addPart(m.PackageRules, laravelrules.MigrationsNoMisorderedMigrations())}
}

// NoUnregisteredMigrations adds migrations/no-unregistered-migrations: every
// file in database/migrations is a migration that migrations.All lists under
// the name of the file, and it runs the function the file declares under the
// name of the migration: 2026_11_10_120000_create_posts_table.go declares
// createPostsTable. A file that All does not list never runs, and nothing
// says so.
func (m MigrationRules) NoUnregisteredMigrations() MigrationRules {
	return MigrationRules{addPart(m.PackageRules, laravelrules.MigrationsNoUnregisteredMigrations())}
}

// OnlyOneTable adds migrations/only-one-table: a migration creates, changes
// or drops one table. It calls the schema builder for one table, or it calls
// one migration of the framework, such as session.CreateTable. MySQL and
// MariaDB commit each change of a table, so a migration of two tables that
// fails leaves the first one changed.
func (m MigrationRules) OnlyOneTable() MigrationRules {
	return MigrationRules{addPart(m.PackageRules, laravelrules.MigrationsOnlyOneTable())}
}

// NoColumnDefaults adds migrations/no-column-defaults: no migration gives a
// column a default, with Default, UseCurrent and UseCurrentOnUpdate or in SQL.
// The code that writes a row sets every value, so a new default is a code
// change and a forgotten value is an error of the database. Only Strict has
// it: the documentation of the framework uses column defaults.
func (m MigrationRules) NoColumnDefaults() MigrationRules {
	return MigrationRules{addPart(m.PackageRules, laravelrules.MigrationsNoColumnDefaults())}
}

// NoAppImports adds migrations/no-app-imports: a migration imports none of
// the packages of the application, so it does years later what it did on the
// first day, whatever happened to the models since.
func (m MigrationRules) NoAppImports() MigrationRules {
	return MigrationRules{addPart(m.PackageRules, laravelrules.MigrationsNoAppImports())}
}

// All adds every built-in rule of the chain.
func (m MigrationRules) All() MigrationRules {
	all := Migrations().NoMalformedNames().NoMisorderedMigrations().NoUnregisteredMigrations().OnlyOneTable().NoColumnDefaults().NoAppImports()

	return MigrationRules{withPart(m.PackageRules, all.Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (m MigrationRules) Hint(hint string) MigrationRules {
	return MigrationRules{m.PackageRules.Hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (m MigrationRules) Except(patterns ...string) MigrationRules {
	return MigrationRules{m.PackageRules.Except(patterns...)}
}
