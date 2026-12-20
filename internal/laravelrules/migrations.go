package laravelrules

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/str"

	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/rules"
)

var (
	migrationName = regexp.MustCompile(`^\d{4}_\d{2}_\d{2}_\d{6}_([a-z][a-z0-9]*)(_[a-z0-9]+)+$`)
	migrationTime = regexp.MustCompile(`^\d{4}_\d{2}_\d{2}_\d{6}_`)
	defaultInSQL  = regexp.MustCompile(`(?is)\b(create|alter)\s+table\b.*\bdefault\b`)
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

// MigrationsNoUnregisteredMigrations reports a migration file that
// migrations.All does not list under its name.
func MigrationsNoUnregisteredMigrations() check.Rule {
	return check.Rule{
		Name:  "migrations/no-unregistered-migrations",
		Scope: []string{migrationsPattern},
		Check: func(pass *check.Pass) {
			list := readMigrations(pass)
			if list == nil {
				if len(pass.Files) > 0 {
					pass.Reportf(pass.Files[0].Name.Pos(), "migrations.All should be a []db.Migration literal that lists every migration")
				}

				return
			}

			listed := map[string]bool{}
			for _, migration := range list.entries {
				if migration.name == "" {
					pass.Reportf(migration.at.Pos(), `migration should be written as {Name: "...", Run: ...}`)

					continue
				}
				listed[migration.name] = true
				runsItsFile(pass, migration)
			}

			for _, name := range slices.Sorted(maps.Keys(list.files)) {
				if !listed[name] {
					pass.Reportf(firstFunction(list.files[name]), "migration %q is not listed in migrations.All", name)
				}
			}
		},
	}
}

// runsItsFile reports a migration of the package that does not run the
// function its own file declares under its name.
func runsItsFile(pass *check.Pass, migration migration) {
	file := migration.name + ".go"
	switch {
	case migration.function == nil:
		at := migration.at
		if migration.run != nil {
			at = migration.run
		}
		pass.Reportf(at.Pos(), "migration %q should run a function declared in %s", migration.name, file)
	case migration.function.Pkg() == pass.Pkg:
		if declared := filepath.Base(pass.Filename(migration.function.Pos())); declared != file {
			pass.Reportf(migration.run.Pos(), "%s should be declared in %s, not %s", migration.function.Name(), file, declared)
		}
		if expected := migrationFunction(migration.name); expected != "" && migration.function.Name() != expected {
			pass.Reportf(migration.run.Pos(), "%s should be named %s, after its migration", migration.function.Name(), expected)
		}
	}
}

// migrationFunction returns the name of the function that runs a migration:
// createPostsTable for 2026_11_10_120000_create_posts_table.
func migrationFunction(name string) string {
	prefix := migrationTime.FindString(name)
	if prefix == "" {
		return ""
	}

	return str.Camel(name[len(prefix):])
}

// firstFunction returns where the first function of a file is declared, or
// its package clause when it declares none.
func firstFunction(file *ast.File) token.Pos {
	for _, decl := range file.Decls {
		if function, ok := decl.(*ast.FuncDecl); ok && function.Recv == nil {
			return function.Name.Pos()
		}
	}

	return file.Name.Pos()
}

// MigrationsOnlyOneTable reports a migration that changes more than one
// table.
func MigrationsOnlyOneTable() check.Rule {
	return check.Rule{
		Name:  "migrations/only-one-table",
		Scope: []string{migrationsPattern},
		Check: func(pass *check.Pass) {
			for _, function := range check.Functions(pass.Files) {
				if migration, ok := pass.TypesInfo.Defs[function.Name].(*types.Func); ok && isMigration(migration) {
					oneTable(pass, function)
				}
			}
		},
	}
}

// oneTable reports every table after the first that a migration changes.
func oneTable(pass *check.Pass, function *ast.FuncDecl) {
	first := ""
	check.References(pass.TypesInfo, function.Body, func(_ *ast.Ident, object types.Object, stack []ast.Node) {
		called, ok := object.(*types.Func)
		expr := check.CalledAt(stack)
		if !ok || expr == nil {
			return
		}

		symbol, _ := check.SymbolOf(called)
		table, ok := tableChangedBy(check.Call{Expr: expr, Function: called, Symbol: symbol, Info: pass.TypesInfo})
		switch {
		case !ok || table == first:
		case first == "":
			first = table
		default:
			pass.Reportf(expr.Pos(), "migration should change one table: move %s to a migration of its own", table)
		}
	})
}

// tableChangedBy returns the table that a call changes: the table that a
// function of the framework names, or the tables of another migration, such
// as session.CreateTable.
func tableChangedBy(c check.Call) (string, bool) {
	if isMigration(c.Function) {
		return c.Symbol.String(), true
	}
	if !check.Within(c.Symbol.Pkg, laravelPath) || c.Function.Signature().Recv() != nil {
		return "", false
	}

	parameters := []string{tableParameter, "from"}
	if c.Symbol == dbTable {
		parameters = []string{"name"}
	}
	table := c.Argument(parameters...)
	if table == nil {
		return "", false
	}
	if name, ok := check.StringConstant(c.Info, table); ok {
		return strconv.Quote(name), true
	}

	return types.ExprString(table), true
}

// MigrationsNoColumnDefaults reports a migration that gives a column a
// default.
func MigrationsNoColumnDefaults() check.Rule {
	return check.Rule{
		Name:  "migrations/no-column-defaults",
		Scope: []string{migrationsPattern},
		Needs: columnDefaults,
		Check: func(pass *check.Pass) {
			for _, file := range pass.Files {
				for _, use := range check.Uses(pass.TypesInfo, file) {
					if slices.Contains(columnDefaults, use.Symbol) {
						pass.Reportf(use.Ident.Pos(), "migration should not set a column default with %s", use.Ident.Name)
					}
				}
				for _, sql := range check.Strings(pass.TypesInfo, file) {
					if defaultInSQL.MatchString(sql.Value) {
						pass.Reportf(sql.At, "migration should not set a column default in SQL")
					}
				}
			}
		},
	}
}

// MigrationsNoAppImports reports a migration that imports a package of the
// application.
func MigrationsNoAppImports() check.Rule {
	return check.Rule{
		Name:  "migrations/no-app-imports",
		Scope: []string{migrationsPattern},
		Check: func(pass *check.Pass) {
			for _, spec := range rules.Imports(pass) {
				if imported := check.ImportPath(spec); pass.Inside(imported) {
					pass.Reportf(spec.Pos(), "migration should not import %s", imported)
				}
			}
		},
	}
}
