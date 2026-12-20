package laravel

import (
	"go.peakoss.com/tenken/internal/laravelrules"
)

// DatabaseRules is the chain of rules that [Database] starts.
type DatabaseRules struct{ chain }

// Database starts a chain of rules about the tables of the database.
func Database() DatabaseRules { return DatabaseRules{} }

// NoUnknownTables adds database/no-unknown-tables: every table that code names
// exists, the table of db.Table, schema.Alter, rule.Unique and every other
// framework function with a table parameter, the table each model reads and
// the join table of a relationship. A table exists when a migration of
// migrations.All creates it, with schema.Create or CREATE TABLE, including a
// migration the framework ships, such as cache.CreateTables. Pass the tables
// that something else creates, or that the configuration renames, as
// external.
func (d DatabaseRules) NoUnknownTables(external ...string) DatabaseRules {
	return DatabaseRules{d.add(laravelrules.DatabaseNoUnknownTables(external))}
}

// All adds every built-in rule of the chain.
func (d DatabaseRules) All() DatabaseRules {
	return DatabaseRules{d.with(Database().NoUnknownTables().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (d DatabaseRules) Hint(hint string) DatabaseRules {
	return DatabaseRules{d.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (d DatabaseRules) Except(patterns ...string) DatabaseRules {
	return DatabaseRules{d.except(patterns)}
}
