package rules

import (
	"go/types"

	"go.peakoss.com/tenken/internal/check"
)

const (
	handlersPattern   = "./handlers/..."
	migrationsPattern = "./database/migrations"
	modelsPattern     = "./models/..."
)

// What the rules look for in Laravel Go. A rule names the symbols it
// looks for as its needs, so one that the installed framework renamed fails
// the rule instead of passing unseen.
const (
	laravelPath = "go.laravel.com"
	cryptPath   = laravelPath + "/crypt"
	dbPath      = laravelPath + "/db"
	inertiaPath = laravelPath + "/inertia"
	routingPath = laravelPath + "/routing"
	schemaPath  = laravelPath + "/schema"
	webPath     = laravelPath + "/web"
)

var frameworkHTTP = []string{webPath, inertiaPath, routingPath, laravelPath + "/session", laravelPath + "/cookie"}

var (
	schemaCreate = check.Symbol{Pkg: schemaPath, Name: "Create"}
	schemaRename = check.Symbol{Pkg: schemaPath, Name: "Rename"}
	dbTable      = check.Symbol{Pkg: dbPath, Name: "Table"}
)

var columnDefaults = []check.Symbol{
	{Pkg: dbPath, Name: "Column.Default"},
	{Pkg: dbPath, Name: "Column.UseCurrent"},
	{Pkg: dbPath, Name: "Column.UseCurrentOnUpdate"},
}

// isHandler reports whether a signature is func(*web.Request) *web.Response.
func isHandler(signature *types.Signature) bool {
	params, results := signature.Params(), signature.Results()

	return signature.Recv() == nil && signature.TypeParams().Len() == 0 &&
		params.Len() == 1 && check.IsPointerTo(params.At(0).Type(), webPath, "Request") &&
		results.Len() == 1 && check.IsPointerTo(results.At(0).Type(), webPath, "Response")
}
