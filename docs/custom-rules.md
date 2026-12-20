# Custom Rules

Tenken has two ways to add rules of your own: the custom rule builder, and your own rules written in Go for anything the builder doesn't have built in.

## Custom Rule Builder

Start with a part of a Laravel Go application like `laravel.Models()`, or with `tenken.Package()` and the patterns of your own packages. After that, chain any method to create a custom rule:

```go
func TestArch(t *testing.T) {
	tenken.Test(t,
		laravel.Strict(),
		laravel.Models().NoImportsOf("./handlers/..."),
		tenken.Package("./billing/...").OnlyImportedBy("./actions"),
	)
}
```

```text
error[models/no-imports-of/handlers]: models should not import app/handlers/posts
 --> models/post.go:7:2
```

### Parts

- `tenken.App()`: every package of the application
- `tenken.Package(patterns ...string)`: the packages that the patterns match, such as `./billing/...`
- `laravel.Actions()`, `laravel.Bootstrap()`, `laravel.Commands()`, `laravel.Events()`, `laravel.Factories()`, `laravel.Handlers()`, `laravel.Jobs()`, `laravel.Listeners()`, `laravel.Migrations()`, `laravel.Models()`, `laravel.Policies()` and `laravel.Routes()`: the packages of that part of a Laravel Go application

### Methods

| Method                               | What Must Hold                                                        |
| ------------------------------------ | --------------------------------------------------------------------- |
| `NoCallsTo(functions ...string)`     | The packages call none of the functions or methods                    |
| `NoUsesOf(names ...string)`          | The packages use none of the types, variables, constants or functions |
| `NoImportsOf(imports ...string)`     | The packages import none of the packages                              |
| `OnlyImports(imports ...string)`     | The packages import only the standard library and the given packages  |
| `OnlyImportedBy(patterns ...string)` | Only the given packages import the packages                           |
| `Hint(hint string)`                  | The rule before it adds the hint to what it reports                   |
| `Except(patterns ...string)`         | The rule before it leaves out the code that the patterns match        |

### Patterns

A pattern matches code from the root of the module:

- `./billing`: the package in that directory
- `./handlers/...`: the package in that directory and every package below it
- `./...`: the whole application
- `./actions/legacy.go`: one file, which only `Except` takes

`NoImportsOf` and `OnlyImports` also take packages of other modules: `github.com/stripe/stripe-go` or `github.com/stripe/stripe-go/...`.

### Names

`NoCallsTo` and `NoUsesOf` take the import path of a package and a name in it:

- `time.Now`: a function
- `net/http.Request.FormValue`: a method
- `net/http.DefaultClient`: a variable
- `database/sql.DB`: a type
- `panic` and `uint64`: builtins, without a package

### Examples

Nothing calls print functions, with a hint that says what to do instead:

```go
tenken.App().NoCallsTo("fmt.Println", "log.Printf").Hint("log with log/slog")
```

No unsigned integers in the models:

```go
laravel.Models().NoUsesOf("uint", "uint32", "uint64")
```

## Your Own Rules

For a rule that isn't built into the custom rule builder, create your own `tenken.Rule` in Go. A rule has a name, a scope and a check, and `Check` runs once for each package in the scope:

```go
// tests/arch/arch_test.go
package arch

import (
	"go/types"
	"testing"

	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/laravel"
)

var noMapResponses = tenken.Rule{
	Name:  "api/no-map-responses",
	Scope: []string{"./handlers/api/..."},
	Check: func(pass *tenken.Pass) {
		for call := range pass.CallsTo("go.laravel.com/web.JSON") {
			if _, isMap := pass.TypesInfo.TypeOf(call.Args[0]).Underlying().(*types.Map); isMap {
				pass.Reportf(call.Args[0].Pos(), "should respond with a struct instead of a map")
			}
		}
	},
}

func TestArch(t *testing.T) {
	tenken.Test(t,
		laravel.Strict(),
		noMapResponses.Except("./handlers/api/legacy"),
	)
}
```

```text
error[api/no-map-responses]: should respond with a struct instead of a map
  --> handlers/api/posts/posts.go:24:18
```

Without a scope, `Check` runs for every package of the application. `Except` and `Hint` work on your own rule like on any other.

A `tenken.Pass` is an [`analysis.Pass`](https://pkg.go.dev/golang.org/x/tools/go/analysis#Pass) with these methods added:

| Method                                   | Returns                                                       |
| ---------------------------------------- | ------------------------------------------------------------- |
| `pass.CallsTo(functions ...string)`      | Every call in the package of one of the functions and methods |
| `pass.In(patterns ...string)`            | Whether the package matches one of the patterns               |
| `pass.Dir()`                             | The directory of the package from the root of the application |
| `pass.ModulePath()`                      | The module path of the application                            |
| `pass.Skipf(format string, args ...any)` | Nothing, it records why the rule had nothing to check         |

A message follows the Go convention: no capital at the start, no period at the end.
