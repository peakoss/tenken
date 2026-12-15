package rules

import (
	"go/types"
	"reflect"
	"strings"

	"go.laravel.com/db"

	"go.peakoss.com/tenken/internal/check"
)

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
