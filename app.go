package tenken

import (
	"go.peakoss.com/tenken/internal/rules"
)

// AppRules is the chain of rules that [App] starts.
type AppRules struct{ PackageRules }

func App() AppRules { return AppRules{} }

// NoInit adds app/no-init: no package declares an init function, which runs
// before the application is configured and in an order nobody chose.
func (a AppRules) NoInit() AppRules {
	return AppRules{a.add(rules.AppNoInit())}
}

// NoWallClock adds app/no-wall-clock: nothing calls time.Now, or time.Since
// and time.Until, which call it. date.Now(ctx) reads the clock, so a test can
// travel in time.
func (a AppRules) NoWallClock() AppRules {
	return AppRules{a.add(rules.AppNoWallClock())}
}

// NoSleep adds app/no-sleep: nothing outside main calls time.Sleep, which
// holds a request or a worker and can't be canceled. Wait on a timer and
// ctx.Done(), or dispatch a delayed job.
func (a AppRules) NoSleep() AppRules {
	return AppRules{a.add(rules.AppNoSleep())}
}

// NoPrint adds app/no-print: nothing prints debugging output with fmt.Print,
// fmt.Printf, fmt.Println, print, println, debug.PrintStack or
// runtime.Breakpoint. The application logs with log/slog or another logger.
// No preset has it, as a program may print on purpose.
func (a AppRules) NoPrint() AppRules {
	return AppRules{a.add(rules.AppNoPrint())}
}

// NoExit adds app/no-exit: nothing outside main calls os.Exit or log.Fatal,
// a function returns an error.
func (a AppRules) NoExit() AppRules {
	return AppRules{a.add(rules.AppNoExit())}
}

// NoBackgroundContext adds app/no-background-context: nothing outside main
// calls context.Background or context.TODO. Code passes on the context it
// was given, which carries the request, its transaction and its deadline.
func (a AppRules) NoBackgroundContext() AppRules {
	return AppRules{a.add(rules.AppNoBackgroundContext())}
}

// NoHTTPClient adds app/no-http-client: nothing calls http.Get, http.Head,
// http.Post or http.PostForm or uses http.DefaultClient. The httpclient
// package of the framework makes requests that a test can fake.
func (a AppRules) NoHTTPClient() AppRules {
	return AppRules{a.add(rules.AppNoHTTPClient())}
}

// NoExec adds app/no-exec: nothing calls exec.Command or exec.CommandContext.
// The process package of the framework runs programs that a test can fake.
func (a AppRules) NoExec() AppRules {
	return AppRules{a.add(rules.AppNoExec())}
}

// NoWeakCrypto adds app/no-weak-crypto: nothing imports crypto/md5,
// crypto/sha1, crypto/des or crypto/rc4. A hash that must be secure is
// crypto/sha256. One that only compares values, such as settings before and
// after, is hash/fnv, or hash/maphash within one process.
func (a AppRules) NoWeakCrypto() AppRules {
	return AppRules{a.add(rules.AppNoWeakCrypto())}
}

// NoMathRand adds app/no-math-rand: nothing outside database, where factories
// and seeders make up data, imports math/rand, whose numbers can be
// predicted. Tokens and codes come from crypto/rand.
func (a AppRules) NoMathRand() AppRules {
	return AppRules{a.add(rules.AppNoMathRand())}
}

// NoUnsafe adds app/no-unsafe: nothing imports unsafe or plugin.
func (a AppRules) NoUnsafe() AppRules {
	return AppRules{a.add(rules.AppNoUnsafe())}
}

// NoCallsTo adds a rule that nothing calls the functions and methods, written
// as their import path and name: "database/sql.Open" or
// "net/http.Request.FormValue". It is [PackageRules.NoCallsTo] for every
// package.
func (a AppRules) NoCallsTo(functions ...string) AppRules {
	return AppRules{a.PackageRules.NoCallsTo(functions...)}
}

// NoUsesOf adds a rule that nothing uses the types, variables, constants and
// functions, written as their import path and name: "database/sql.DB" or
// "net/http.DefaultClient". It is [PackageRules.NoUsesOf] for every package.
func (a AppRules) NoUsesOf(names ...string) AppRules {
	return AppRules{a.PackageRules.NoUsesOf(names...)}
}

// NoImportsOf adds a rule that nothing imports the packages, such as
// "./billing/..." or "github.com/stripe/stripe-go/...". It is
// [PackageRules.NoImportsOf] for every package.
func (a AppRules) NoImportsOf(paths ...string) AppRules {
	return AppRules{a.PackageRules.NoImportsOf(paths...)}
}

// All adds every built-in rule of the chain.
func (a AppRules) All() AppRules {
	all := App().NoInit().
		NoWallClock().NoSleep().NoPrint().NoExit().NoBackgroundContext().NoHTTPClient().NoExec().
		NoWeakCrypto().NoMathRand().NoUnsafe()

	return AppRules{a.with(all.rules...)}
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
