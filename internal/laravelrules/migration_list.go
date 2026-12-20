package laravelrules

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"strconv"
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

// shippedTables returns the tables that the migrations of other packages in
// migrations.All create, such as cache.CreateTables of the framework. They
// are read from the source of the installed package.
func shippedTables(pass *check.Pass) []string {
	list := readMigrations(pass)
	if list == nil {
		return nil
	}

	var tables []string
	for _, migration := range list.entries {
		if migration.function != nil && migration.function.Pkg() != pass.Pkg {
			sources := pass.Run().App().Sources(migration.function.Pkg().Path())
			tables = append(tables, createdTables(sources, migration.function.Name())...)
		}
	}

	return tables
}

// createdTables returns the tables that a function of a package of another
// module creates with schema.Create, read from the files of the package.
func createdTables(filenames []string, function string) []string {
	declaration, constants, schema := findFunction(filenames, function)
	if declaration == nil {
		return nil
	}

	names := maps.Clone(constants)
	stringValues(declaration.Body, names)

	var tables []string
	ast.Inspect(declaration.Body, func(node ast.Node) bool {
		switch name := createdTable(node, schema).(type) {
		case *ast.BasicLit:
			if table, err := strconv.Unquote(name.Value); err == nil {
				tables = append(tables, table)
			}
		case *ast.Ident:
			if table, ok := names[name.Name]; ok {
				tables = append(tables, table)
			}
		}

		return true
	})

	return tables
}

// findFunction returns the declaration of a function in the files, the
// string constants of its package and the name its file imports the schema
// package under.
func findFunction(filenames []string, function string) (*ast.FuncDecl, map[string]string, string) {
	var found *ast.FuncDecl
	constants, schema := map[string]string{}, "schema"
	for _, filename := range filenames {
		file, err := parser.ParseFile(token.NewFileSet(), filename, nil, parser.SkipObjectResolution)
		if err != nil {
			continue
		}

		for _, decl := range file.Decls {
			switch decl := decl.(type) {
			case *ast.GenDecl:
				stringValues(decl, constants)
			case *ast.FuncDecl:
				if decl.Recv == nil && decl.Name.Name == function && decl.Body != nil {
					found, schema = decl, importedAs(file, schemaPath, schema)
				}
			}
		}
	}

	return found, constants, schema
}

func importedAs(file *ast.File, path, fallback string) string {
	for _, spec := range file.Imports {
		if check.ImportPath(spec) == path && spec.Name != nil {
			return spec.Name.Name
		}
	}

	return fallback
}

// createdTable returns the table argument of a call of schema.Create, under
// the name the file imports schema as, or nil for any other node.
func createdTable(node ast.Node, schema string) ast.Expr {
	call, ok := node.(*ast.CallExpr)
	if !ok || len(call.Args) < 2 {
		return nil
	}

	selector, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || selector.Sel.Name != schemaCreate.Name {
		return nil
	}
	if receiver, ok := selector.X.(*ast.Ident); !ok || receiver.Name != schema {
		return nil
	}

	return call.Args[1]
}

// stringValues adds the string literals that root assigns to a name.
func stringValues(root ast.Node, values map[string]string) {
	set := func(name, value ast.Expr) {
		ident, isIdent := name.(*ast.Ident)
		literal, isLiteral := value.(*ast.BasicLit)
		if !isIdent || !isLiteral || literal.Kind != token.STRING {
			return
		}
		if text, err := strconv.Unquote(literal.Value); err == nil {
			values[ident.Name] = text
		}
	}

	ast.Inspect(root, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.ValueSpec:
			for i, name := range node.Names {
				if i < len(node.Values) {
					set(name, node.Values[i])
				}
			}
		case *ast.AssignStmt:
			if node.Tok == token.DEFINE && len(node.Lhs) == len(node.Rhs) {
				for i, name := range node.Lhs {
					set(name, node.Rhs[i])
				}
			}
		}

		return true
	})
}
