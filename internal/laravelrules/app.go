package laravelrules

import (
	"maps"
	"slices"

	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/rules"
)

// AppNoWallClock reports a read of the wall clock.
func AppNoWallClock() check.Rule {
	replacements := map[string]string{
		"Now":   "date.Now(ctx)",
		"Since": "date.Now(ctx).Sub(t)",
		"Until": "t.Sub(date.Now(ctx))",
	}

	return check.Rule{
		Name:  "app/no-wall-clock",
		Needs: check.Symbols(map[string][]string{"time": slices.Collect(maps.Keys(replacements))}),
		Check: func(pass *check.Pass) {
			for _, file := range pass.Files {
				for _, use := range check.Uses(pass.TypesInfo, file) {
					if replacement, ok := replacements[use.Symbol.Name]; ok && use.Symbol.Pkg == "time" {
						pass.Reportf(use.Ident.Pos(), "should use %s instead of %s", replacement, use.Symbol)
					}
				}
			}
		},
	}
}

// AppNoHTTPClient reports a request made with net/http instead of the
// framework.
func AppNoHTTPClient() check.Rule {
	return rules.NoUsesOf("app/no-http-client", "should use go.laravel.com/httpclient instead of %s",
		"net/http.Get", "net/http.Head", "net/http.Post", "net/http.PostForm", "net/http.DefaultClient")
}

// AppNoExec reports a program run with os/exec instead of the framework.
func AppNoExec() check.Rule {
	return rules.NoUsesOf("app/no-exec", "should use go.laravel.com/process instead of %s", "os/exec.Command", "os/exec.CommandContext")
}
