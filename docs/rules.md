# Rules

A rule is named for what it bans: `laravel.Handlers().NoMassAssignment()` adds the rule `handlers/no-mass-assignment`. A rule that names what is allowed starts with `Only`.

`E` is Essentials, `Sec` is Security, `S` is Strict and `A` is ActionPattern. A rule of `tenken` is in that preset of `tenken` and of `laravel`, a rule of `laravel` is in that preset of `laravel` alone. A rule without a preset can be added by its method.

| Rule                                           | Method                                                   | Presets       | What Must Hold                                                                   |
| ---------------------------------------------- | -------------------------------------------------------- | ------------- | -------------------------------------------------------------------------------- |
| `migrations/no-malformed-names`                | `laravel.Migrations().NoMalformedNames(verbs ...string)` | `S`           | A migration is named `yyyy_mm_dd_hhmmss_verb_what`                               |
| `migrations/no-misordered-migrations`          | `laravel.Migrations().NoMisorderedMigrations()`          | `E` `S`       | `migrations.All` lists the migrations oldest first, each once                    |
| `migrations/no-unregistered-migrations`        | `laravel.Migrations().NoUnregisteredMigrations()`        | `E` `S`       | Every migration file is listed in `migrations.All`                               |
| `migrations/only-one-table`                    | `laravel.Migrations().OnlyOneTable()`                    | `S`           | A migration changes only one table                                               |
| `migrations/no-app-imports`                    | `laravel.Migrations().NoAppImports()`                    | `S`           | No migration imports a package of the application                                |
| `migrations/no-column-defaults`                | `laravel.Migrations().NoColumnDefaults()`                | `S`           | No migration gives a column a default                                            |
| `database/no-unknown-tables`                   | `laravel.Database().NoUnknownTables(external ...string)` | `E` `S`       | Every table that code or a model names exists                                    |
| `models/no-exposed-secrets`                    | `laravel.Models().NoExposedSecrets(words ...string)`     | `E` `Sec` `S` | Passwords, tokens and encrypted fields are tagged `json:"-"`                     |
| `models/no-upward-imports`                     | `laravel.Models().NoUpwardImports()`                     | `S`           | The models import none of the packages that use them                             |
| `handlers/only-resource-names`                 | `laravel.Handlers().OnlyResourceNames(names ...string)`  | `S`           | A handler is `Index`, `Create`, `Store`, `Show`, `Edit`, `Update` or `Destroy`   |
| `handlers/no-unauthorized-changes`             | `laravel.Handlers().NoUnauthorizedChanges()`             | `Sec` `S`     | A handler, its form or its action authorizes before anything changes             |
| `handlers/no-validation-before-authorization`  | `laravel.Handlers().NoValidationBeforeAuthorization()`   | `Sec` `S`     | A handler authorizes before it validates input                                   |
| `handlers/no-mass-assignment`                  | `laravel.Handlers().NoMassAssignment()`                  | `E` `Sec` `S` | A handler never fills a model directly from the request                          |
| `handlers/no-unvalidated-input`                | `laravel.Handlers().NoUnvalidatedInput()`                | `Sec` `S`     | A handler reads input through `r.Validate` and `r.Query`, into a form with rules |
| `handlers/only-imported-by-routes`             | `laravel.Handlers().OnlyImportedByRoutes()`              | `S`           | Only the routes import the handlers                                              |
| `handlers/no-multiple-actions`                 | `laravel.Handlers().NoMultipleActions()`                 | `A`           | A handler calls at most one action                                               |
| `handlers/no-side-effects`                     | `laravel.Handlers().NoSideEffects()`                     | `A`           | A handler never writes or dispatches, its action does                            |
| `forms/no-unbounded-strings`                   | `laravel.Forms().NoUnboundedStrings()`                   | `E` `Sec` `S` | Every string of a form has a maximum length                                      |
| `forms/no-unbounded-numbers`                   | `laravel.Forms().NoUnboundedNumbers()`                   | `E` `Sec` `S` | Every number of a form has a maximum                                             |
| `forms/no-missing-minimums`                    | `laravel.Forms().NoMissingMinimums()`                    | `S`           | Every string and number of a form has a minimum                                  |
| `policies/only-abilities`                      | `laravel.Policies().OnlyAbilities()`                     | `E` `S`       | A policy returns an `auth.Ability` or an `auth.GuestAbility`                     |
| `policies/no-upward-imports`                   | `laravel.Policies().NoUpwardImports()`                   | `S`           | The policies import none of the packages that use them                           |
| `events/no-upward-imports`                     | `laravel.Events().NoUpwardImports()`                     | `S`           | The events import none of the packages that use them                             |
| `jobs/no-unregistered-jobs`                    | `laravel.Jobs().NoUnregisteredJobs()`                    | `E` `S`       | Every job is listed in `jobs.All`                                                |
| `jobs/no-http`                                 | `laravel.Jobs().NoHTTP()`                                | `S`           | A job imports no HTTP package                                                    |
| `listeners/no-unregistered-listeners`          | `laravel.Listeners().NoUnregisteredListeners()`          | `E` `S`       | Every listener is listed in `listeners.All`                                      |
| `listeners/no-http`                            | `laravel.Listeners().NoHTTP()`                           | `S`           | A listener imports no HTTP package                                               |
| `commands/no-unregistered-commands`            | `laravel.Commands().NoUnregisteredCommands()`            | `E` `S`       | Every command is listed in `commands.All`                                        |
| `commands/no-http`                             | `laravel.Commands().NoHTTP()`                            | `S`           | A command imports no HTTP package                                                |
| `routes/no-unknown-names`                      | `laravel.Routes().NoUnknownNames()`                      | `E` `S`       | Every route name that code links to exists                                       |
| `routes/only-imported-by-bootstrap`            | `laravel.Routes().OnlyImportedByBootstrap()`             | `S`           | Only `bootstrap` imports the routes                                              |
| `inertia/no-unknown-pages`                     | `laravel.Inertia().NoUnknownPages()`                     | `E` `S`       | Every Inertia page that code renders has a component                             |
| `views/no-unknown-views`                       | `laravel.Views().NoUnknownViews()`                       | `E` `S`       | Every view that code renders has a file                                          |
| `bootstrap/only-imported-by-main-and-tests`    | `laravel.Bootstrap().OnlyImportedByMainAndTests()`       | `S`           | Only `main` and the tests import `bootstrap`                                     |
| `factories/only-imported-by-seeders-and-tests` | `laravel.Factories().OnlyImportedBySeedersAndTests()`    | `S`           | Only the seeders and the tests import the factories                              |
| `env/only-read-in-bootstrap`                   | `laravel.Env().OnlyReadInBootstrap()`                    | `S`           | Only `main`, `bootstrap` and `services` read the environment                     |
| `app/no-init`                                  | `tenken.App().NoInit()`                                  | `S`           | No package has an `init` function                                                |
| `app/no-wall-clock`                            | `laravel.App().NoWallClock()`                            | `S`           | Nothing calls `time.Now`, the clock is `date.Now(ctx)`                           |
| `app/no-sleep`                                 | `tenken.App().NoSleep()`                                 | `S`           | Nothing outside `main` calls `time.Sleep`                                        |
| `app/no-print`                                 | `tenken.App().NoPrint()`                                 |               | Nothing prints, the application logs with `log/slog` or a different logger       |
| `app/no-exit`                                  | `tenken.App().NoExit()`                                  | `S`           | Nothing outside `main` ends the process                                          |
| `app/no-background-context`                    | `tenken.App().NoBackgroundContext()`                     | `S`           | Nothing outside `main` starts a context of its own                               |
| `app/no-http-client`                           | `laravel.App().NoHTTPClient()`                           | `S`           | Requests go through the `httpclient` package of the framework                    |
| `app/no-exec`                                  | `laravel.App().NoExec()`                                 | `S`           | Programs run through the `process` package of the framework                      |
| `app/no-weak-crypto`                           | `tenken.App().NoWeakCrypto()`                            | `Sec` `S`     | Nothing imports MD5, SHA-1, DES or RC4                                           |
| `app/no-math-rand`                             | `tenken.App().NoMathRand()`                              | `Sec` `S`     | Nothing imports `math/rand`, outside `database` in `laravel`                     |
| `app/no-unsafe`                                | `tenken.App().NoUnsafe()`                                | `Sec` `S`     | Nothing imports `unsafe` or `plugin`                                             |
| `actions/only-functions`                       | `laravel.Actions().OnlyFunctions()`                      | `A`           | An action is a function, not a method of a type                                  |
| `actions/no-subpackages`                       | `laravel.Actions().NoSubpackages()`                      | `A`           | `actions` is one flat package                                                    |
| `actions/no-missing-context`                   | `laravel.Actions().NoMissingContext()`                   | `A`           | An action takes a `context.Context` first                                        |
| `actions/no-missing-error`                     | `laravel.Actions().NoMissingError()`                     | `A`           | An action returns an `error` last                                                |
| `actions/no-http`                              | `laravel.Actions().NoHTTP()`                             | `A`           | An action imports no HTTP package                                                |
| `actions/no-partial-writes`                    | `laravel.Actions().NoPartialWrites()`                    | `A`           | An action that writes more than once writes in `db.Transaction`                  |

## Running One Rule

The name of a rule is the name of its subtest:

```sh
go test ./tests/arch -run TestArch/handlers
go test ./tests/arch -run TestArch/handlers/no-mass-assignment
```

## Arguments

A rule that takes arguments has defaults:

- `NoMalformedNames(verbs ...string)`: `laravel.MigrationVerbs`, which are `add`, `backfill`, `change`, `create`, `drop`, `index` and `rename`
- `NoExposedSecrets(words ...string)`: `laravel.SecretWords`, which are `password`, `secret` and `token`
- `OnlyResourceNames(names ...string)`: `laravel.ResourceNames`
- `NoUnknownTables(external ...string)`: the tables that no migration creates, such as `"legacy_orders"`

## Forms

```go
rule.Field(&f.Title, rule.Required, rule.Between(3, 255))
```

- A maximum is `rule.Max`, `rule.Between`, `rule.Size`, or a rule that fixes the shape, such as `rule.In`, `rule.UUID` or `rule.Email`
- A minimum is `rule.Required`, `rule.Min` or `rule.Between`. A `*string` and an unsigned number need none
- The items of a list have theirs in `rule.Each`
- A field without a `rule.Field` has neither

## Actions in Packages

`ActionPattern` keeps `actions` one flat package. To group actions in packages such as `actions/billing`, leave that rule out:

```go
tenken.Test(t, laravel.Strict(), laravel.ActionPattern().Without(laravel.Actions().NoSubpackages()))
```

## Skipped Rules

A rule with nothing to check is skipped and says why, such as a rule about policies in an application without a `policies` package.
