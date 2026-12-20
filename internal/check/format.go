package check

import (
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
)

// A Format is how Test prints what the rules found: one report, or under go
// test -json, where every rule is a subtest, one line a violation,
// file:line:column: message, for the tools that read it. go
// test pipes what a test prints, so the test can't see whether it writes to a
// terminal: the report is in color unless NO_COLOR or CI is set or TERM is
// dumb, and FORCE_COLOR turns color back on, such as in CI.
type Format struct {
	Line  bool
	Color bool
}

// FormatFromEnv returns the format for the environment of the test.
func FormatFromEnv() Format {
	if verbose := flag.Lookup("test.v"); verbose != nil && verbose.Value.String() == "test2json" {
		return Format{Line: true}
	}

	return Format{Color: colorFromEnv()}
}

func colorFromEnv() bool {
	forced := os.Getenv("FORCE_COLOR") != "" && os.Getenv("FORCE_COLOR") != "0"
	plain := os.Getenv("CI") != "" || os.Getenv("TERM") == "dumb"

	return os.Getenv("NO_COLOR") == "" && (forced || !plain)
}

const (
	reset  = "\x1b[0m"
	bold   = "\x1b[1m"
	red    = "\x1b[1;31m"
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	blue   = "\x1b[1;34m"
	cyan   = "\x1b[1;36m"
)

func painter(color bool) func(code, text string) string {
	return func(code, text string) string {
		if !color {
			return text
		}

		return code + text + reset
	}
}

// Format writes a violation of the rule in the format:
//
//	error[routes/no-unknown-names]: no route is named "posts.list"
//	   --> handlers/posts/posts.go:115:27
//	    |
//	115 |     return web.RedirectRoute("posts.list")
//	    |                              ^^^^^^^^^^^^
//	    = hint: ...
func (a *App) Format(rule string, v Violation, color bool) string {
	paint := painter(color)

	lines := []string{paint(red, "error["+rule+"]") + paint(bold, ": "+v.Message)}
	gutter := ""
	if v.File != "" {
		gutter = strings.Repeat(" ", len(strconv.Itoa(v.Line)))
		lines = append(lines, gutter+paint(blue, "--> ")+a.link(v, color))
		if source, ok := a.sourceLine(v.File, v.Line); ok {
			before, length := underline(source, v.Column)
			lines = append(lines,
				gutter+paint(blue, " |"),
				paint(blue, strconv.Itoa(v.Line)+" |")+" "+strings.ReplaceAll(source, "\t", "    "),
				gutter+paint(blue, " |")+" "+strings.Repeat(" ", before)+paint(red, strings.Repeat("^", length)),
			)
		}
	}
	if v.Hint != "" {
		lines = append(lines, gutter+paint(blue, " = ")+paint(cyan, "hint")+": "+v.Hint)
	}

	return strings.Join(lines, "\n") + "\n"
}

// link writes file:line:column, which editors and terminals open on a click
// when go test ran in the root of the application. In color, it is also a
// terminal hyperlink to the file, which opens wherever go test ran.
func (a *App) link(v Violation, color bool) string {
	text := fmt.Sprintf("%s:%d:%d", v.File, v.Line, v.Column)
	if !color {
		return text
	}

	path := filepath.ToSlash(filepath.Join(a.root, filepath.FromSlash(v.File)))
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	uri := (&url.URL{Scheme: "file", Path: path}).String()

	return "\x1b]8;;" + uri + "\x1b\\" + text + "\x1b]8;;\x1b\\"
}

func (a *App) sourceLine(file string, line int) (string, bool) {
	content, ok := a.ReadFile(file)
	if !ok {
		return "", false
	}

	lines := strings.Split(string(content), "\n")
	if line < 1 || line > len(lines) {
		return "", false
	}

	return strings.TrimRight(lines[line-1], "\r"), true
}

// underline returns how far the caret starts, with a tab as 4 spaces, and how
// long it is: a string literal, or a name such as actions.PublishPost.
func underline(source string, column int) (int, int) {
	at := min(max(column-1, 0), len(source))
	before := len(strings.ReplaceAll(source[:at], "\t", "    "))

	rest := source[at:]
	if rest == "" {
		return before, 1
	}
	if quote := rest[0]; quote == '"' || quote == '`' {
		if end := strings.IndexByte(rest[1:], quote); end >= 0 {
			return before, end + 2
		}
	}

	length := strings.IndexFunc(rest, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '.'
	})
	if length < 0 {
		length = len(rest)
	}

	return before, max(length, 1)
}
