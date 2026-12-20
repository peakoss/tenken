package laravel

import (
	"go.peakoss.com/tenken/internal/laravelrules"
)

// AppRules are the rules about every package of the application that the
// framework has a package for. The other rules about every package are those
// of tenken.App.
type AppRules struct{ chain }

// App starts a chain of rules about every package of the application that ask
// for a package of the framework instead of one of the standard library.
func App() AppRules { return AppRules{} }

// NoWallClock adds app/no-wall-clock: nothing calls time.Now, or time.Since
// and time.Until, which call it. date.Now(ctx) reads the clock, so a test can
// travel in time.
func (a AppRules) NoWallClock() AppRules {
	return AppRules{a.add(laravelrules.AppNoWallClock())}
}

// NoHTTPClient adds app/no-http-client: nothing calls http.Get, http.Head,
// http.Post or http.PostForm or uses http.DefaultClient. The httpclient
// package of the framework makes requests that a test can fake.
func (a AppRules) NoHTTPClient() AppRules {
	return AppRules{a.add(laravelrules.AppNoHTTPClient())}
}

// NoExec adds app/no-exec: nothing calls exec.Command or exec.CommandContext.
// The process package of the framework runs programs that a test can fake.
func (a AppRules) NoExec() AppRules {
	return AppRules{a.add(laravelrules.AppNoExec())}
}

// All adds every built-in rule of the chain.
func (a AppRules) All() AppRules {
	return AppRules{a.with(App().NoWallClock().NoHTTPClient().NoExec().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (a AppRules) Hint(hint string) AppRules {
	return AppRules{a.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (a AppRules) Except(patterns ...string) AppRules {
	return AppRules{a.except(patterns)}
}
