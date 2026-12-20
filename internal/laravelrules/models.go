package laravelrules

import (
	"go/types"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/db"

	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/rules"
)

// ModelsNoExposedSecrets reports a column of a model that holds a secret, by
// the words in its name or by its type, and is not tagged json:"-".
func ModelsNoExposedSecrets(words []string) check.Rule {
	return check.Rule{
		Name:  "models/no-exposed-secrets",
		Scope: []string{modelsPattern},
		Check: func(pass *check.Pass) {
			for _, model := range models(pass) {
				for _, column := range columns(model) {
					secret := slices.ContainsFunc(words, func(word string) bool {
						return strings.Contains("_"+column.name+"_", "_"+word+"_")
					})

					switch t := column.field.Type(); {
					case column.tag.Get("json") == "-":
					case check.IsNamed(t, cryptPath, "Encrypted"), check.IsPointerTo(t, cryptPath, "Encrypted"):
						pass.Reportf(column.field.Pos(), "%s.%s is encrypted and should be tagged json:\"-\"", model.Name(), column.field.Name())
					case secret:
						pass.Reportf(column.field.Pos(), "%s.%s is a secret and should be tagged json:\"-\"", model.Name(), column.field.Name())
					}
				}
			}
		},
	}
}

// ModelsNoUpwardImports reports a model that imports a package that uses the
// models.
func ModelsNoUpwardImports() check.Rule {
	return rules.NoImportsOf("models/no-upward-imports", []string{modelsPattern}, layer(dependents...)...)
}

func models(pass *check.Pass) []types.Object {
	return check.TypesWhere(pass.Pkg, func(named *types.Named) bool { return isModel(pass, named) })
}

// isModel reports whether a type of the models package is a model, a struct
// with an ID field.
func isModel(pass *check.Pass, named *types.Named) bool {
	object := named.Obj()
	if object.Pkg() == nil || !pass.Imports(modelsPattern, object.Pkg().Path()) {
		return false
	}
	if structure, ok := named.Underlying().(*types.Struct); ok {
		for field := range structure.Fields() {
			if field.Name() == "ID" {
				return true
			}
		}
	}

	return false
}

// modelIn returns the name of the model that t is or embeds, or "".
func modelIn(pass *check.Pass, t types.Type, seen map[*types.Named]bool) string {
	named := check.NamedType(t)
	if named == nil || seen[named] {
		return ""
	}
	seen[named] = true

	structure, ok := named.Underlying().(*types.Struct)
	if !ok {
		return ""
	}
	if isModel(pass, named) {
		return check.TypeString(named)
	}
	for field := range structure.Fields() {
		if field.Embedded() {
			if model := modelIn(pass, field.Type(), seen); model != "" {
				return model
			}
		}
	}

	return ""
}

// tableOf returns the table of a model: the constant its TableName method
// returns, or the name the framework derives from the type.
func tableOf(pass *check.Pass, model types.Object) string {
	if declared, ok := pass.Run().App().Function(check.Method(model.Type(), "TableName")); ok {
		if table, ok := check.ReturnedString(declared.Info, declared.Declaration); ok {
			return table.Value
		}
	}

	return db.TableName(model.Name())
}

// joinTables returns the join table of every relationship of a model that
// names one in its model tag, as in model:"belongs_to_many,table=post_tag".
func joinTables(model types.Object) map[*types.Var]string {
	tables := map[*types.Var]string{}
	structure, ok := model.Type().Underlying().(*types.Struct)
	if !ok {
		return tables
	}

	for i := range structure.NumFields() {
		_, options, _ := strings.Cut(reflect.StructTag(structure.Tag(i)).Get("model"), ",")
		for option := range strings.SplitSeq(options, ",") {
			if table, ok := strings.CutPrefix(option, "table="); ok {
				tables[structure.Field(i)] = table
			}
		}
	}

	return tables
}

// A column is a field of a model that the framework reads from a column.
type column struct {
	name  string
	field *types.Var
	tag   reflect.StructTag
}

// columns returns the columns of a model, those of the structs it embeds
// included.
func columns(model types.Object) []column {
	structure, ok := model.Type().Underlying().(*types.Struct)
	if !ok {
		return nil
	}

	return structColumns(structure, map[*types.Struct]bool{})
}

func structColumns(structure *types.Struct, seen map[*types.Struct]bool) []column {
	if seen[structure] {
		return nil
	}
	seen[structure] = true

	var found []column
	for i := range structure.NumFields() {
		field := structure.Field(i)
		tag := reflect.StructTag(structure.Tag(i))
		if _, relationship := tag.Lookup("model"); relationship || !field.Exported() && !field.Embedded() {
			continue
		}
		name, _, _ := strings.Cut(tag.Get("db"), ",")
		if name == "-" {
			continue
		}

		if field.Embedded() && name == "" {
			if inner, ok := embeddedStruct(field); ok {
				if inner != nil {
					found = append(found, structColumns(inner, seen)...)
				}

				continue
			}
		}
		if name == "" {
			name = db.ColumnName(field.Name())
		}
		found = append(found, column{name: name, field: field, tag: tag})
	}

	return found
}

// embeddedStruct returns the struct whose fields an embedded field adds to a
// model, nil for one that adds none, such as a type of the framework, and
// false for an embedded field that is a column of its own.
func embeddedStruct(field *types.Var) (*types.Struct, bool) {
	named := check.NamedType(field.Type())
	if named != nil && named.Obj().Pkg() != nil && check.Within(named.Obj().Pkg().Path(), laravelPath) {
		return nil, true
	}

	switch underlying := field.Type().Underlying().(type) {
	case *types.Struct:
		return underlying, true
	case *types.Pointer:
		inner, _ := underlying.Elem().Underlying().(*types.Struct)

		return inner, true
	}

	return nil, false
}
