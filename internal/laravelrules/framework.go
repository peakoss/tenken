// Package laravelrules holds the rules of Tenken for Laravel Go
// applications. A rule is a function that returns a [check.Rule], named after
// the part of the application it is about and what it bans, such as
// HandlersNoMassAssignment for handlers/no-mass-assignment.
package laravelrules

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"

	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/rules"
)

// actionsDirectory holds the actions: the exported functions of its package,
// and of the packages below it in an application that has them.
const actionsDirectory = "actions"

const (
	actionsPattern    = "./" + actionsDirectory + "/..."
	bootstrapPattern  = "./bootstrap/..."
	factoriesPattern  = "./database/factories/..."
	handlersPattern   = "./handlers/..."
	migrationsPattern = "./database/migrations"
	modelsPattern     = "./models/..."
	policiesPattern   = "./policies/..."
	routesPattern     = "./routes/..."
	seedersPattern    = "./database/seeders/..."
	testsPattern      = "./tests/..."
)

// What the rules look for in Laravel Go. A rule names the symbols it
// looks for as its needs, so one that the installed framework renamed fails
// the rule instead of passing unseen.
const (
	laravelPath = "go.laravel.com"
	authPath    = laravelPath + "/auth"
	cryptPath   = laravelPath + "/crypt"
	dbPath      = laravelPath + "/db"
	inertiaPath = laravelPath + "/inertia"
	modelPath   = laravelPath + "/model"
	routingPath = laravelPath + "/routing"
	schemaPath  = laravelPath + "/schema"
	urlsPath    = laravelPath + "/urls"
	viewPath    = laravelPath + "/view"
	webPath     = laravelPath + "/web"
)

var frameworkHTTP = []string{webPath, inertiaPath, routingPath, laravelPath + "/session", laravelPath + "/cookie"}

var authorizations = []check.Symbol{{Pkg: authPath, Name: "Authorize"}, {Pkg: authPath, Name: "AuthorizeFor"}}

// typeArgument marks a reader that fills its type argument, as in
// r.Validate[Form](), rather than one of its arguments.
const typeArgument = -1

// A reader is a method of web.Request that fills a value from the request:
// one of its arguments, or its type argument. It validates the value, or it
// reads input that a user sent, or both.
type reader struct {
	fills     int
	validates bool
	input     bool
}

var readers = map[check.Symbol]reader{
	{Pkg: webPath, Name: "Request.Validate"}:        {fills: typeArgument, validates: true, input: true},
	{Pkg: webPath, Name: "Request.ValidateIn"}:      {fills: typeArgument, validates: true, input: true},
	{Pkg: webPath, Name: "Request.ValidateInto"}:    {fills: 0, validates: true, input: true},
	{Pkg: webPath, Name: "Request.ValidateIntoBag"}: {fills: 1, validates: true, input: true},
	{Pkg: webPath, Name: "Request.Query"}:           {fills: typeArgument, validates: true},
	{Pkg: webPath, Name: "Request.QueryInto"}:       {fills: 0, validates: true},
	{Pkg: webPath, Name: "Request.Bind"}:            {fills: typeArgument, input: true},
	{Pkg: webPath, Name: "Request.BindInto"}:        {fills: 0, input: true},
	{Pkg: webPath, Name: "Request.JSON"}:            {fills: typeArgument, input: true},
	{Pkg: webPath, Name: "Request.JSONInto"}:        {fills: 0, input: true},
}

// fields reports whether a call of the reader passes rules of its own, as
// r.ValidateInto(&form, rule.Field(...)) does, after the value it fills.
func (r reader) fields(call *ast.CallExpr) bool {
	return r.fills != typeArgument && len(call.Args) > r.fills+1
}

var readerSymbols = slices.SortedFunc(maps.Keys(readers), check.Symbol.Compare)

func (r reader) filled(info *types.Info, ident *ast.Ident, call *ast.CallExpr) types.Type {
	switch {
	case r.fills == typeArgument:
		if arguments := info.Instances[ident].TypeArgs; arguments.Len() > 0 {
			return arguments.At(0)
		}
	case r.fills < len(call.Args):
		return info.TypeOf(call.Args[r.fills])
	}

	return nil
}

var (
	writes = check.Symbols(map[string][]string{
		modelPath: {
			"Attach", "AttachMissing", "AttachMissingTo", "AttachMissingWith", "AttachTo", "AttachWith",
			"Create", "CreateMany", "CreateManyRelated", "CreateRelated", "Decrement", "Delete", "Destroy",
			"Detach", "DetachFrom", "FirstOrCreate", "Increment", "InsertMany", "Save", "Update", "UpdateJoinRow",
			"UpdateOrCreate", "Upsert", "Builder.Decrement", "Builder.Delete", "Builder.Increment", "Builder.Update",
		},
		dbPath: {
			"Exec", "Unprepared", "DB.Exec", "DB.ExecContext", "DB.Unprepared",
			"Query.Decrement", "Query.Delete", "Query.DeleteReturning", "Query.DeleteReturningInto", "Query.Increment",
			"Query.Insert", "Query.InsertGetID", "Query.InsertOrIgnore", "Query.InsertReturning", "Query.InsertReturningInto",
			"Query.InsertUsing", "Query.Truncate", "Query.Update", "Query.UpdateOrInsert", "Query.UpdateReturning",
			"Query.UpdateReturningInto", "Query.Upsert", "Query.UpsertSet",
		},
	})

	transactions = check.Symbols(map[string][]string{
		dbPath: {"Transaction", "TransactionValue", "TransactionWithAttempts", "TransactionValueWithAttempts"},
	})

	// changes are the calls that a handler leaves to an action: writes,
	// transactions and anything that reaches outside the request.
	changes = slices.Concat(writes, transactions, check.Symbols(map[string][]string{
		dbPath: {"DB.Begin"},
		laravelPath + "/queue": {
			"Dispatch", "DispatchSync", "Queue.Dispatch", "Queue.DispatchSync",
			"PendingDispatch.Dispatch", "PendingBatch.Dispatch", "Chain.Dispatch",
		},
		laravelPath + "/event":        {"Dispatch"},
		laravelPath + "/mail":         {"Send", "Queue"},
		laravelPath + "/notification": {"Send", "SendAll", "Queue", "QueueAll"},
		laravelPath + "/broadcast":    {"Send", "SendNow"},
		laravelPath + "/sms":          {"Texter.Send", "Texter.Queue"},
	}))
)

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

var (
	routeName       = check.Symbol{Pkg: routingPath, Name: "Route.Name"}
	routerName      = check.Symbol{Pkg: routingPath, Name: "Router.Name"}
	routerGroup     = check.Symbol{Pkg: routingPath, Name: "Router.Group"}
	routerResource  = check.Symbol{Pkg: routingPath, Name: "Router.Resource"}
	routerSingleton = check.Symbol{Pkg: routingPath, Name: "Router.Singleton"}
	routerInertia   = check.Symbol{Pkg: routingPath, Name: "Router.Inertia"}
	routerView      = check.Symbol{Pkg: routingPath, Name: "Router.View"}
)

var routeLinkers = []check.Symbol{
	{Pkg: urlsPath, Name: "Route"},
	{Pkg: urlsPath, Name: "SignedRoute"},
	{Pkg: urlsPath, Name: "TemporarySignedRoute"},
	{Pkg: urlsPath, Name: "TemporarySignedRouteUntil"},
	{Pkg: webPath, Name: "RedirectRoute"},
}

var viewers = []check.Symbol{{Pkg: webPath, Name: "View"}, routerView, {Pkg: viewPath, Name: "Render"}, {Pkg: viewPath, Name: "Exists"}}

// isHandler reports whether a signature is func(*web.Request) *web.Response.
func isHandler(signature *types.Signature) bool {
	params, results := signature.Params(), signature.Results()

	return signature.Recv() == nil && signature.TypeParams().Len() == 0 &&
		params.Len() == 1 && check.IsPointerTo(params.At(0).Type(), webPath, "Request") &&
		results.Len() == 1 && check.IsPointerTo(results.At(0).Type(), webPath, "Response")
}

// authorizesItself reports whether a form has the method
// Authorize(*web.Request) error, which validation runs first.
func authorizesItself(form types.Type) bool {
	if form == nil {
		return false
	}

	authorize := check.Method(form, "Authorize")
	if authorize == nil {
		return false
	}
	params := authorize.Signature().Params()

	return params.Len() == 1 && check.IsPointerTo(params.At(0).Type(), webPath, "Request") && check.ReturnsError(authorize)
}

// dependents are the parts of an application that use the models and the
// events, which import none of them.
var dependents = []string{"actions", "bootstrap", "commands", "database", "handlers", "jobs", "listeners", "policies", "routes", "services"}

// layer returns the patterns of the directories and the HTTP packages of the
// framework, which a package below them imports none of.
func layer(directories ...string) []string {
	patterns := slices.Clone(frameworkHTTP)
	for _, directory := range directories {
		patterns = append(patterns, "./"+directory+"/...")
	}

	return patterns
}

func noHTTP(part string) check.Rule {
	return rules.NoImportsOf(part+"/no-http", []string{"./" + part + "/..."}, layer("bootstrap", "handlers", "routes")...)
}
