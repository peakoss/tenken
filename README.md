# Tenken

![Tests](https://img.shields.io/github/actions/workflow/status/peakoss/tenken/tests.yaml?branch=main&label=tests)
![Go Reference](https://pkg.go.dev/badge/go.peakoss.com/tenken.svg)
![License](https://img.shields.io/github/license/peakoss/tenken)

## Introduction

Tenken is a security and architecture linter for Go that runs as a test in your application. For now it is primarily designed for [Laravel Go](https://laravel.com/go/docs?utm_source=https://github.com/peakoss/tenken) applications, but some of the rules and the fluent custom rule builder work for any Go application.

A strict `AGENTS.md` is followed by AI agents, most of the time. A test or lint rule is a guarantee. Tenken aims to give you built-in rules, presets for one-line configuration and a fluent custom rule builder to create any rule you can imagine. Just create a new rule for a mistake an agent repeats or a convention you want to enforce.

> [!IMPORTANT]
> Tenken is currently **v0** and subject to breaking changes prior to `v1.0.0`. It requires Go 1.27 and follows only the latest release of Laravel Go.

### What Makes Tenken Different?

- ✅ Security: Finds missing authorization, mass assignment, exposed secrets, unbounded input and weak cryptography
- ✅ Typos Fail the Test: Route names, Inertia pages, views and tables must exist
- ✅ Nothing Forgotten: A migration, job, listener or command that is not registered fails the test
- ✅ Clean Architecture: Resourceful handlers, validated input and the action pattern
- ✅ Just a Test: No binary, no configuration file, no CI step
- ✅ Fully Configurable: Six presets, 53 rules and exemptions (many more coming soon)
- ✅ Custom Rule Builder: Create any custom lint rule you see fit with the built-in fluent rule builder (more coming soon)

## Getting Started

1. Add Tenken to your application:

```sh
go get go.peakoss.com/tenken
```

2. Add a test to your application:

```go
// tests/arch/arch_test.go
package arch

import (
	"testing"

	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/laravel"
)

func TestArch(t *testing.T) {
	tenken.Test(t, laravel.Strict(), laravel.ActionPattern())
}
```

An application without Laravel Go can import `go.peakoss.com/tenken` alone and run `tenken.Strict()` for basic linting.

Run it and see the result of every rule:

```console
$ go -C tests/arch test

  ✓ database/no-unknown-tables
  ✓ routes/no-unknown-names
  ...

  error[handlers/no-unauthorized-changes]: Destroy calls actions.DeletePost without calling auth.Authorize first
    --> handlers/posts/posts.go:42:12
     |
  42 |     if err := actions.DeletePost(r, &post); err != nil {
     |               ^^^^^^^^^^^^^^^^^^

  51 passed, 1 failed, 0 skipped

--- FAIL: TestArch (0.41s)
FAIL
exit status 1
FAIL	app/tests/arch	0.62s
```

`go test ./...` runs it with your own tests and prints the report when a rule fails. `go test -json` reports every rule as a subtest, with one line per violation, for agents and editors.

## Presets

| Preset                    | Rules | Best For                                                       |
| ------------------------- | ----- | -------------------------------------------------------------- |
| `laravel.Essentials()`    | 14    | Every Laravel Go application, with the conventions of the docs |
| `laravel.Security()`      | 10    | Just the security rules of a Laravel Go application            |
| `laravel.Strict()`        | 44    | Laravel Go applications with strict conventions (recommended)  |
| `laravel.ActionPattern()` | 8     | Laravel Go applications that use the action pattern            |
| `tenken.Security()`       | 3     | Just the security rules of any Go application                  |
| `tenken.Strict()`         | 7     | Any Go application with strict conventions                     |

A preset of `laravel` holds the preset of `tenken` with the same name. `Strict` includes `Essentials` and `Security`.

If you are using the action pattern, add `ActionPattern` to it:

```go
tenken.Test(t, laravel.Strict(), laravel.ActionPattern())
```

## Configuration

A rule is named for what it bans. Change a preset with `With`, `Without` or `Except`:

```go
tenken.Test(t, laravel.Strict().
	With(tenken.App().NoPrint()).
	Without(laravel.App().NoWallClock()).
	Except("./internal/legacy/..."),
)
```

`Except` exempts code from the rule before it, or from a whole preset:

- `./handlers/api`: the package in that directory
- `./handlers/...`: that directory and every directory below it
- `./actions/legacy.go`: one file

Or pick each rule yourself:

```go
tenken.Test(t,
	laravel.Handlers().NoUnauthorizedChanges().NoMassAssignment(),
	laravel.Models().NoExposedSecrets(),
	laravel.Forms().NoUnboundedStrings().Except("./handlers/webhooks"),
)
```

Check out the [rules](docs/rules.md) documentation for more details.

## Custom Rules

Custom rules allow you to create any rule you can imagine:

```go
tenken.Test(t, laravel.Strict(),
	tenken.App().NoCallsTo("fmt.Println").Hint("log with log/slog"),
	laravel.Models().NoImportsOf("./handlers/..."),
	tenken.Package("./billing/...").OnlyImportedBy("./actions"),
)
```

Check out the [custom rules](docs/custom-rules.md) documentation for more details.

## Releases

Tenken follows semantic versioning, every release is listed in [CHANGELOG.md](CHANGELOG.md).

## The Name

Tenken (点検, said *ten-ken*) is Japanese for an inspection. It stands for a routine check of a train, a machine or a building that makes sure it is safe to run. Tenken does the same for your code, every time you run `go test`.

## Trademarks

Tenken is built and published by PeakOSS. Laravel and all other product names are trademarks of their respective owners and are used solely for identification. No affiliation, sponsorship or endorsement is implied.
