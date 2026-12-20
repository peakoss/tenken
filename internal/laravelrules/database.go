package laravelrules

import (
	"go/types"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"

	"go.peakoss.com/tenken/internal/check"
)

var (
	createTable = regexp.MustCompile(`(?i)\bcreate\s+table\s+(?:if\s+not\s+exists\s+)?["` + "`" + `]?([a-z_][a-z0-9_]*)`)
	tableName   = regexp.MustCompile(`^[a-z_][a-z0-9_]*$`)
)

// tableParameter is the parameter of a function of the framework that names
// a table.
const tableParameter = "table"

// DatabaseNoUnknownTables reports a table that code or a model names and
// neither a migration nor external creates.
func DatabaseNoUnknownTables(external []string) check.Rule {
	return check.Rule{
		Name:  "database/no-unknown-tables",
		Scope: []string{migrationsPattern},
		Needs: []check.Symbol{schemaCreate, schemaRename, dbTable},
		Whole: func(run *check.Run) {
			tables, ok := createdByMigrations(run)
			if !ok {
				return
			}
			tables = append(tables, external...)

			for _, pass := range run.Passes(check.Everything) {
				for _, named := range namedTables(pass) {
					table, _, _ := strings.Cut(named.Value, " ")
					if tableName.MatchString(table) && !slices.Contains(tables, table) {
						pass.Reportf(named.At, "no migration creates table %q", table)
					}
				}
			}
			for _, pass := range run.Passes(modelsPattern) {
				modelTablesExist(pass, tables)
			}
		},
	}
}

// createdByMigrations returns the tables that the migrations create, and
// false when a migration creates a table whose name isn't a constant, so the
// rule can't know every table.
func createdByMigrations(run *check.Run) ([]string, bool) {
	var tables []string
	known := true

	for _, pass := range run.Passes(migrationsPattern) {
		tables = append(tables, shippedTables(pass)...)

		pass.Calls(func(c check.Call) {
			parameter := tableParameter
			switch {
			case c.Symbol == schemaRename:
				parameter = "to"
			case c.Symbol == schemaCreate:
			case c.Symbol.Pkg == dbPath:
				if query, ok := c.String("query", "sql"); ok {
					for _, match := range createTable.FindAllStringSubmatch(query.Value, -1) {
						tables = append(tables, strings.ToLower(match[1]))
					}
				}

				return
			default:
				if isMigration(c.Function) && !pass.Inside(c.Symbol.Pkg) {
					tables = append(tables, createdTables(run.App().Sources(c.Symbol.Pkg), c.Function.Name())...)
				}

				return
			}

			table, ok := c.String(parameter)
			if !ok {
				file, line := run.App().Position(table.At)
				run.Skipf("a migration creates a table whose name isn't a constant, at %s:%d", file, line)
				known = false

				return
			}
			tables = append(tables, table.Value)
		})
	}

	return tables, known
}

// isMigration reports whether a function has the signature of a migration,
// func(context.Context) error, as session.CreateTable of the framework has.
func isMigration(function *types.Func) bool {
	return function.Signature().Recv() == nil && check.TakesContext(function, 1) && check.ReturnsError(function)
}

// namedTables returns the tables that a package names as a constant in a
// call of the framework, as the table of db.Table, schema.Alter or any other
// function with a table parameter.
func namedTables(pass *check.Pass) []check.String {
	var tables []check.String
	pass.Calls(func(c check.Call) {
		if !check.Within(c.Symbol.Pkg, laravelPath) || c.Symbol == schemaCreate {
			return
		}

		parameter := tableParameter
		switch c.Symbol {
		case schemaRename:
			parameter = "from"
		case dbTable:
			parameter = "name"
		}
		if table, ok := c.String(parameter); ok {
			tables = append(tables, table)
		}
	})

	return tables
}

func modelTablesExist(pass *check.Pass, tables []string) {
	for _, model := range models(pass) {
		if table := tableOf(pass, model); !slices.Contains(tables, table) {
			pass.Reportf(model.Pos(), "no migration creates table %q of model %s", table, model.Name())
		}
		for field, table := range joinTables(model) {
			if !slices.Contains(tables, table) {
				pass.Reportf(field.Pos(), "no migration creates join table %q of relationship %s", table, db.ColumnName(field.Name()))
			}
		}
	}
}
