package rules

import (
	"go/ast"
	"go/types"
	"path/filepath"
	"strings"

	"go.peakoss.com/tenken/internal/check"
)

// A migration is an element of migrations.All.
type migration struct {
	name     string
	at       ast.Expr
	run      ast.Expr
	function *types.Func
}

// A migrationList is migrations.All and the files of the migrations, by the
// name of the file.
type migrationList struct {
	entries []migration
	files   map[string]*ast.File
}

func migrationRule(name string, inspect func(pass *check.Pass, list *migrationList)) check.Rule {
	return check.Rule{
		Name:  name,
		Scope: []string{migrationsPattern},
		Check: func(pass *check.Pass) {
			if list := readMigrations(pass); list != nil {
				inspect(pass, list)
			}
		},
	}
}

// readMigrations reads migrations.All, or returns nil in a package without
// one.
func readMigrations(pass *check.Pass) *migrationList {
	all, declaring := check.AllLiteral(pass.Files)
	if all == nil {
		return nil
	}

	list := &migrationList{files: map[string]*ast.File{}}
	for _, file := range pass.Files {
		if file != declaring {
			list.files[strings.TrimSuffix(filepath.Base(pass.Filename(file.Package)), ".go")] = file
		}
	}
	for _, element := range all.Elts {
		list.entries = append(list.entries, readMigration(pass.TypesInfo, element))
	}

	return list
}

func readMigration(info *types.Info, element ast.Expr) migration {
	entry := migration{at: element}
	literal, ok := element.(*ast.CompositeLit)
	if !ok {
		return entry
	}

	fields, _ := info.TypeOf(literal).Underlying().(*types.Struct)
	for i, field := range literal.Elts {
		key, value := "", field
		if pair, ok := field.(*ast.KeyValueExpr); ok {
			if ident, ok := pair.Key.(*ast.Ident); ok {
				key, value = ident.Name, pair.Value
			}
		} else if fields != nil && i < fields.NumFields() {
			key = fields.Field(i).Name()
		}

		switch key {
		case "Name":
			entry.at = value
			entry.name, _ = check.StringConstant(info, value)
		case "Run":
			entry.run = value
			switch value := ast.Unparen(value).(type) {
			case *ast.Ident:
				entry.function, _ = info.Uses[value].(*types.Func)
			case *ast.SelectorExpr:
				entry.function, _ = info.Uses[value.Sel].(*types.Func)
			}
		}
	}

	return entry
}
