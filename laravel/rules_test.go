package laravel

import (
	"cmp"
	"flag"
	"fmt"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/internal/check"
)

var update = flag.Bool("update", false, "rewrite the golden files with what the rules report now")

// The applications in testdata. The first two follow every rule of their
// presets, broken breaks every rule, and skipped gives most rules nothing to
// check.
const (
	defaultApp    = "default"
	actionPattern = "action-pattern"
	broken        = "broken"
	skipped       = "skipped"
)

// optional are the rules of no preset.
func optional() tenken.Preset {
	return tenken.Preset{}.With(tenken.App().NoPrint())
}

// everyRule is every rule of Tenken: Strict, the action pattern and the rules
// of no preset.
func everyRule() tenken.Preset {
	return Strict().With(ActionPattern(), optional())
}

// defaultRules are the rules that the default application follows: every
// rule but those of the action pattern.
func defaultRules() tenken.Preset {
	return everyRule().Without(ActionPattern())
}

func TestAppsFollowTheirRules(t *testing.T) {
	t.Parallel()

	apps := []struct {
		name  string
		rules tenken.Set
	}{
		{defaultApp, defaultRules()},
		{actionPattern, everyRule()},
	}
	for _, a := range apps {
		t.Run(a.name, func(t *testing.T) {
			t.Parallel()

			for _, s := range lint(loadApp(t, a.name), a.rules) {
				violations := slices.DeleteFunc(s.lines, func(line string) bool { return strings.HasPrefix(line, "skipped: ") })
				if len(violations) > 0 {
					t.Errorf("testdata/%s breaks %s:\n%s", a.name, s.name, strings.Join(violations, "\n"))
				}
			}
		})
	}
}

func TestBrokenBreaksEveryRule(t *testing.T) {
	t.Parallel()

	sections := lint(loadApp(t, broken), everyRule())
	for _, s := range sections {
		if len(s.lines) == 0 || strings.HasPrefix(s.lines[0], "skipped: ") {
			t.Errorf("testdata/broken breaks no rule %s", s.name)
		}
	}
	golden(t, broken, sections)
}

func TestRulesDoWhatTheyAreTold(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		sets []tenken.Set
	}{
		{
			name: "a migration is named with the verbs the rule is given",
			sets: []tenken.Set{Migrations().NoMalformedNames("create", "drop")},
		},
		{
			name: "a table that something else creates is external",
			sets: []tenken.Set{Database().NoUnknownTables("legacy_orders", "audit_log")},
		},
		{
			name: "a secret is what the rule is told",
			sets: []tenken.Set{Models().NoExposedSecrets("email")},
		},
		{
			name: "a handler is named as the rule is told",
			sets: []tenken.Set{Handlers().OnlyResourceNames("Index", "Show", "Publish").Except("./handlers/drafts", "./handlers/publications")},
		},
		{
			name: "a rule leaves out what it is told to",
			sets: []tenken.Set{
				Handlers().OnlyResourceNames().Except("./handlers/api", "./handlers/posts/publish.go").NoSideEffects().Except("./handlers/..."),
				Actions().All().Except("./actions/..."),
				tenken.App().NoPrint().Hint("this app logs with log/slog").NoExit().Except("./actions/denied.go"),
			},
		},
		{
			name: "the application calls, uses and imports none of what it is told",
			sets: []tenken.Set{
				tenken.App().NoCallsTo("go.laravel.com/model.Find").NoUsesOf("go.laravel.com/crypt.Encrypted").NoImportsOf("go.laravel.com/mail").Hint("this app sends no mail"),
			},
		},
		{
			name: "a preset leaves out what it is told to and what it is told without",
			sets: []tenken.Set{Security().Except("./handlers/...", "./routes/...").Without(tenken.App().NoUnsafe())},
		},
		{
			name: "a package keeps to what it is given",
			sets: []tenken.Set{
				tenken.Package("./events").OnlyImports("time"),
				tenken.Package("./policies").OnlyImportedBy("./handlers/...").Hint("only a handler checks a policy"),
			},
		},
		{
			name: "a part has the rules of its packages",
			sets: []tenken.Set{
				Events().OnlyImports("time"),
				Jobs().NoImportsOf("go.laravel.com/inertia"),
				Migrations().NoCallsTo("go.laravel.com/db.Blueprint.Timestamps"),
			},
		},
		{
			name: "a rule denies the calls and the uses it is told",
			sets: []tenken.Set{
				tenken.Package("./...").NoCallsTo("go.laravel.com/db.Blueprint.Timestamps").Hint("name the columns"),
				tenken.Package("./jobs/...").NoCallsTo("go.laravel.com/model.Find", "go.laravel.com.Listen"),
				tenken.Package("./...").NoCallsTo("go.laravel.com/model.Find", "go.laravel.com.Listen").Except("./jobs/...", "./listeners/listeners.go"),
				tenken.Package("./models/...").NoUsesOf("int", "uint", "go.laravel.com/crypt.Encrypted").Hint("an ID is an int64"),
			},
		},
		{
			name: "a rule that denies what doesn't exist fails",
			sets: []tenken.Set{
				tenken.Package("./...").NoUsesOf(
					"go.laravel.com/model.Fnd", "context.Context.Deadlin", "recovr", "tme.Now", "go.laravel.com/modle.Create", //nolint:misspell // a misspelled package fails the rule
					"time.Now", "recover", "os/exec.Command", "go.laravel.com/sms.Texter.Send",
					"example.com/unused.Call",
				),
				tenken.Package("./...").NoCallsTo("time.Duration", "uint", "net/http.DefaultClient", "time.Now"),
			},
		},
		{
			name: "a rule keeps one package from importing another",
			sets: []tenken.Set{
				tenken.Package("./handlers/...").NoImportsOf("./jobs", "go.laravel.com/inertia").Hint("handlers answer with JSON here"),
				tenken.Package("./policies").OnlyImportedBy("./handlers/...").Hint("only a handler checks a policy"),
				tenken.Package("./models/...").OnlyImportedBy("./..."),
				tenken.Package("./...").NoImportsOf("go.laravel.com/mail"),
			},
		},
		{
			name: "a pattern that leaves the application fails the rule",
			sets: []tenken.Set{
				tenken.Package("../shared").OnlyImports("time"),
				tenken.Package("events").OnlyImports("time"),
				tenken.Package("./events").NoImportsOf("/etc", "github.com/stripe/stripe-go/..."),
				tenken.Package("./jobs").OnlyImportedBy("./../tools").Except("./handlers/../../legacy"),
			},
		},
		{
			name: "a custom rule reports through its pass",
			sets: []tenken.Set{
				tenken.Rule{Name: "api/no-map-responses", Scope: []string{"./handlers/..."}, Check: noMapResponses},
				tenken.Rule{Name: "custom/misscoped", Scope: []string{"handlers"}, Check: func(*tenken.Pass) {}},
				tenken.Rule{Name: "custom/misspelled", Check: func(pass *tenken.Pass) {
					for range pass.CallsTo("go.laravel.com/web.JSN") {
						pass.Reportf(0, "never found")
					}
				}},
				tenken.Rule{Name: "custom/no-check"},
				tenken.Rule{Name: "custom/no-panic", Check: func(pass *tenken.Pass) {
					if !pass.In("./actions/...", "./handlers/...") {
						return
					}

					for call := range pass.CallsTo("panic") {
						pass.Reportf(call.Pos(), "panic is a builtin that a pass finds too")
					}
				}},
			},
		},
	}

	app := loadApp(t, broken)
	sections := make([]section, len(tests))
	for i, test := range tests {
		sections[i].name = test.name
		for _, s := range lint(app, test.sets...) {
			sections[i].lines = append(sections[i].lines, s.lines...)
		}
	}
	golden(t, "configured", sections)
}

func TestAPartNamesTheRulesOfItsPackages(t *testing.T) {
	t.Parallel()

	got := names(tenken.Preset{}.With(Handlers().OnlyImports("time"), Migrations().NoImportsOf("./models"), tenken.App().NoUsesOf("time.Now")))
	want := []string{"handlers/only-imports", "migrations/no-imports-of/models", "app/no-uses-of/time.Now"}
	if !slices.Equal(got, want) {
		t.Errorf("the rules are named %v, want %v", got, want)
	}
}

// noMapResponses is a custom rule written in Go.
func noMapResponses(pass *tenken.Pass) {
	for call := range pass.CallsTo("go.laravel.com/web.JSON") {
		if _, isMap := pass.TypesInfo.TypeOf(call.Args[0]).Underlying().(*types.Map); isMap {
			pass.Reportf(call.Args[0].Pos(), "%s of %s should respond with a struct instead of a map", pass.Dir(), pass.ModulePath())
		}
	}
}

func TestRulesWithNothingToCheckSayWhy(t *testing.T) {
	t.Parallel()

	rules := []tenken.Set{
		everyRule(),
		tenken.Rule{Name: "custom/skipped", Check: func(pass *tenken.Pass) { pass.Skipf("nothing to check in %s", pass.ModulePath()) }},
		tenken.Rule{Name: "custom/out-of-scope", Scope: []string{"./billing/..."}, Check: func(*tenken.Pass) {}},
	}
	sections := slices.DeleteFunc(lint(loadApp(t, skipped), rules...), func(s section) bool { return len(s.lines) == 0 })
	golden(t, skipped, sections)
}

func TestGoTestPrintsWhereARuleIsBroken(t *testing.T) {
	t.Parallel()

	root := copyApp(t, defaultApp, replace("handlers/posts/posts.go", `web.RedirectRoute("home")`, `web.RedirectRoute("hoem")`))

	output, err := goTest(t, root, "-count=1", "-run", "TestArch/(routes|views)/no-unknown-(names|views)")
	if err == nil {
		t.Fatalf("go test passed an application that breaks a rule:\n%s", output)
	}

	want := strings.Join([]string{
		"",
		"  ✓ views/no-unknown-views",
		"",
		`  error[routes/no-unknown-names]: no route is named "hoem"`,
		"     --> handlers/posts/posts.go:160:27",
		"      |",
		`  160 |     return web.RedirectRoute("hoem")`,
		"      |                              ^^^^^^",
		"",
		"  1 passed, 1 failed, 0 skipped",
		"",
		"--- FAIL: TestArch (s)",
		"FAIL",
		"FAIL\tapp/tests/arch\ts",
		"FAIL",
		"",
	}, "\n")
	if got := regexp.MustCompile(`\d+\.\d+s`).ReplaceAllString(output, "s"); got != want {
		t.Errorf("go test printed:\n%s\nwant:\n%s", got, want)
	}

	output, _ = goTest(t, root, "-count=1", "-json", "-run", "TestArch/routes/no-unknown-names")
	if want := `handlers/posts/posts.go:160:27: no route is named \"hoem\"`; !strings.Contains(output, want) {
		t.Errorf("go test -json printed:\n%s\nwant a line with:\n%s", output, want)
	}
}

func TestGoTestChecksAFileAddedAfterAPassingRun(t *testing.T) {
	t.Parallel()

	root := copyApp(t, actionPattern)
	past := time.Now().Add(-time.Hour)
	run := func() string {
		err := filepath.WalkDir(root, func(path string, _ os.DirEntry, err error) error {
			return cmp.Or(err, os.Chtimes(path, past, past))
		})
		if err != nil {
			t.Fatal(err)
		}
		output, _ := goTest(t, root, "-run", "TestArch/inertia")

		return output
	}

	if output := run(); !strings.HasPrefix(output, "ok") {
		t.Fatalf("go test failed an application that follows the rule:\n%s", output)
	}

	write("handlers/about/about.go", `
package about

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("About")
}
`)(t, root)

	if output := run(); !strings.Contains(output, `inertia page "About" has no component`) {
		t.Errorf("go test did not check the new file:\n%s", output)
	}
}

// loadApp loads an application in testdata.
func loadApp(t *testing.T, name string) *check.App {
	t.Helper()

	root, err := filepath.Abs(filepath.Join("..", "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	app, err := check.Load(root)
	if err != nil {
		t.Fatal(err)
	}

	return app
}

// copyApp copies an application in testdata to a temporary directory and
// makes the changes.
func copyApp(t *testing.T, name string, changes ...func(t *testing.T, root string)) string {
	t.Helper()

	module, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	copyOver(t, filepath.Join("..", "testdata", name), root)
	replace("go.mod", "=> ../..", "=> "+module)(t, root)
	for _, change := range changes {
		change(t, root)
	}

	return root
}

func copyOver(t *testing.T, dir, root string) {
	t.Helper()

	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		return writeFile(filepath.Join(root, relative), content)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func writeFile(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}

	return os.WriteFile(path, content, 0o600)
}

func write(name, content string) func(t *testing.T, root string) {
	return func(t *testing.T, root string) {
		t.Helper()

		if err := writeFile(filepath.Join(root, filepath.FromSlash(name)), []byte(strings.TrimLeft(content, "\n"))); err != nil {
			t.Fatal(err)
		}
	}
}

func replace(name, old, replacement string) func(t *testing.T, root string) {
	return func(t *testing.T, root string) {
		t.Helper()

		path := filepath.Join(root, filepath.FromSlash(name))
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(content), old); n != 1 {
			t.Fatalf("%s holds %q %d times, and the test replaces exactly one", name, old, n)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(content), old, replacement, 1)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// A section is what a rule, or a case of several, reports.
type section struct {
	name  string
	lines []string
}

// lint checks the application against the rules and returns what each
// rule reports, and why the rule had nothing to check when it was skipped.
func lint(app *check.App, sets ...tenken.Set) []section {
	rules := tenkenHooks.Checks(tenken.Preset{}.With(sets...).Rules())
	app.Resolve(rules...)

	sections := make([]section, len(rules))
	for i := range rules {
		sections[i].name = rules[i].Name
		violations, skipped := app.Check(&rules[i])
		for _, violation := range violations {
			line := violation.Text()
			if violation.File != "" {
				line = fmt.Sprintf("%s:%d: %s", violation.File, violation.Line, violation.Text())
			}
			sections[i].lines = append(sections[i].lines, line)
		}
		if skipped != "" {
			sections[i].lines = append(sections[i].lines, "skipped: "+skipped)
		}
	}

	return sections
}

// golden compares the sections with testdata/golden/name.golden, or writes
// them there with -update.
func golden(t *testing.T, name string, sections []section) {
	t.Helper()

	file := filepath.Join("..", "testdata", "golden", name+".golden")
	var text strings.Builder
	for i, s := range sections {
		if i > 0 {
			text.WriteString("\n")
		}
		fmt.Fprintf(&text, "== %s\n%s\n", s.name, cmp.Or(strings.Join(s.lines, "\n"), "(nothing)"))
	}

	if *update {
		if err := writeFile(file, []byte(text.String())); err != nil {
			t.Fatal(err)
		}

		return
	}

	want, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if got := text.String(); got != string(want) {
		t.Errorf("%s differs, run go test -update and review the diff:\n%s", file, diff(string(want), got))
	}
}

// diff returns the lines that only want or only got has.
func diff(want, got string) string {
	wanted, gotten := strings.Split(want, "\n"), strings.Split(got, "\n")

	var lines []string
	for _, line := range wanted {
		if !slices.Contains(gotten, line) {
			lines = append(lines, "- "+line)
		}
	}
	for _, line := range gotten {
		if !slices.Contains(wanted, line) {
			lines = append(lines, "+ "+line)
		}
	}

	return strings.Join(lines, "\n")
}

func goTest(t *testing.T, root string, args ...string) (string, error) {
	t.Helper()

	command := exec.CommandContext(t.Context(), "go", slices.Concat([]string{"test"}, args, []string{"./tests/arch"})...)
	command.Dir = root
	command.Env = append(os.Environ(), "GOWORK=off", "NO_COLOR=1")
	output, err := command.CombinedOutput()

	return string(output), err
}
