package rules

import (
	"go.peakoss.com/tenken/internal/check"
)

const (
	migrationsPattern = "./database/migrations"
)

// What the rules look for in Laravel Go. A rule names the symbols it
// looks for as its needs, so one that the installed framework renamed fails
// the rule instead of passing unseen.
const (
	laravelPath = "go.laravel.com"
	dbPath      = laravelPath + "/db"
)

var columnDefaults = []check.Symbol{
	{Pkg: dbPath, Name: "Column.Default"},
	{Pkg: dbPath, Name: "Column.UseCurrent"},
	{Pkg: dbPath, Name: "Column.UseCurrentOnUpdate"},
}
