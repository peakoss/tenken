package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormat(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "posts.go"), []byte("package posts\n\n\treturn web.RedirectRoute(\"posts.list\")\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	app := &App{root: root}
	v := Violation{File: "posts.go", Line: 3, Column: 27, Message: `no route is named "posts.list"`, Hint: "name a route"}
	link := "\x1b]8;;file://" + filepath.ToSlash(filepath.Join(root, "posts.go")) + "\x1b\\posts.go:3:27\x1b]8;;\x1b\\"

	tests := []struct {
		color bool
		want  string
	}{
		{false, "error[routes/no-unknown-names]: no route is named \"posts.list\"\n" +
			" --> posts.go:3:27\n" +
			"  |\n" +
			"3 |     return web.RedirectRoute(\"posts.list\")\n" +
			"  |                              ^^^^^^^^^^^^\n" +
			"  = hint: name a route\n"},
		{true, "\x1b[1;31merror[routes/no-unknown-names]\x1b[0m\x1b[1m: no route is named \"posts.list\"\x1b[0m\n" +
			" \x1b[1;34m--> \x1b[0m" + link + "\n" +
			" \x1b[1;34m |\x1b[0m\n" +
			"\x1b[1;34m3 |\x1b[0m     return web.RedirectRoute(\"posts.list\")\n" +
			" \x1b[1;34m |\x1b[0m                              \x1b[1;31m^^^^^^^^^^^^\x1b[0m\n" +
			" \x1b[1;34m = \x1b[0m\x1b[1;36mhint\x1b[0m: name a route\n"},
	}

	for _, test := range tests {
		if got := app.Format("routes/no-unknown-names", v, test.color); got != test.want {
			t.Errorf("Format(%t) =\n%q\nwant:\n%q", test.color, got, test.want)
		}
	}
	if got, want := v.String(), `posts.go:3:27: no route is named "posts.list": name a route`; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestReport(t *testing.T) {
	t.Parallel()

	app := &App{root: t.TempDir()}
	results := []Result{
		{Rule: "views/no-unknown-views", Skipped: "no resources/views directory"},
		{Rule: "routes/no-unknown-names", Violations: []Violation{{Message: `no route is named "posts.list"`}}},
		{Rule: "handlers/no-mass-assignment"},
	}

	want := strings.Join([]string{
		"",
		"  - views/no-unknown-views: no resources/views directory",
		"  ✓ handlers/no-mass-assignment",
		"",
		`  error[routes/no-unknown-names]: no route is named "posts.list"`,
		"",
		"  1 passed, 1 failed, 1 skipped",
		"",
		"",
	}, "\n")
	if got := app.Report(results, false); got != want {
		t.Errorf("Report() =\n%s\nwant:\n%s", got, want)
	}

	want = "\n  \x1b[32m✓\x1b[0m handlers/no-mass-assignment\n\n  1 passed, 0 failed, 0 skipped\n\n"
	if got := app.Report(results[2:], true); got != want {
		t.Errorf("Report() in color =\n%q\nwant:\n%q", got, want)
	}
}

func TestUnderline(t *testing.T) {
	t.Parallel()

	tests := []struct {
		source         string
		column         int
		before, length int
	}{
		{"\tif err := actions.PublishPost(r, &post); err != nil {", 12, 14, 19},
		{"\t\"crypto/md5\"", 2, 4, 12},
		{"x := f(&post)", 8, 7, 1},
		{"ok", 9, 2, 1},
	}

	for _, test := range tests {
		if before, length := underline(test.source, test.column); before != test.before || length != test.length {
			t.Errorf("underline(%q, %d) = %d, %d, want %d, %d", test.source, test.column, before, length, test.before, test.length)
		}
	}
}

func TestFormatFromEnv(t *testing.T) { //nolint:paralleltest // t.Setenv changes the environment of the whole process
	tests := []struct {
		noColor, ci, forceColor string
		color                   bool
	}{
		{"", "", "", true},
		{"1", "", "", false},
		{"", "true", "", false},
		{"", "true", "1", true},
		{"", "true", "0", false},
		{"1", "true", "1", false},
	}

	for _, test := range tests {
		t.Setenv("NO_COLOR", test.noColor)
		t.Setenv("CI", test.ci)
		t.Setenv("FORCE_COLOR", test.forceColor)
		t.Setenv("TERM", "xterm-256color")
		if got := FormatFromEnv().Color; got != test.color {
			t.Errorf("NO_COLOR=%q CI=%q FORCE_COLOR=%q: color is %v, want %v", test.noColor, test.ci, test.forceColor, got, test.color)
		}
	}
}
