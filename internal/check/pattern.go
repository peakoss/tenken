package check

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// A pattern names code of the application from the root of its module: a
// directory, ./billing, a directory and everything below it, ./handlers/...,
// or one file, ./actions/legacy.go. Where a pattern names imports, a pattern
// that does not start with ./ is an import path, which may end in /... too.

// Everything is the pattern of the whole application.
const Everything = "./..."

// PatternProblems describes every pattern that can't name code of the
// application: one that leaves it, such as ../shared or /etc, or one that is
// not written from its root. With imports, a pattern may be an import path.
func PatternProblems(patterns []string, imports bool) []string {
	var problems []string
	for _, pattern := range patterns {
		if problem := patternProblem(pattern, imports); problem != "" {
			problems = append(problems, fmt.Sprintf("tenken: pattern %q %s", pattern, problem))
		}
	}

	return problems
}

func patternProblem(pattern string, imports bool) string {
	switch {
	case pattern == "" || strings.ContainsAny(pattern, "\\\x00"):
		return "is not a pattern"
	case strings.HasPrefix(pattern, "/") || slices.Contains(strings.Split(pattern, "/"), ".."):
		return "leaves the application"
	case pattern == "." || strings.HasPrefix(pattern, "./") || imports:
		return ""
	}

	return `should start with ./, as in "./` + pattern + `"`
}

// appName names a rule about the whole application.
const appName = "app"

// ScopeName names a rule for the packages that the patterns match, after every
// one of them, so rules about different packages never share a name:
// handlers for ./handlers/..., handlers,routes for ./handlers/... and ./routes.
func ScopeName(patterns []string) string {
	names := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		if name := PatternName([]string{pattern}); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	if len(names) == 0 || slices.Contains(names, appName) {
		return appName
	}

	return strings.Join(names, ",")
}

// PatternName names a rule for the packages that the patterns match, after the
// first of them: handlers for ./handlers/..., app for the whole application.
func PatternName(patterns []string) string {
	if len(patterns) == 0 {
		return appName
	}

	switch name := strings.TrimSuffix(strings.TrimPrefix(patterns[0], "./"), "/..."); name {
	case "...", ".", "":
		return appName
	default:
		return name
	}
}

// Within reports whether an import path is the module or below it.
func Within(importPath, module string) bool {
	return module != "" && (importPath == module || strings.HasPrefix(importPath, module+"/"))
}

// Dir returns the directory of a package of the module from its root.
func Dir(importPath, module string) string {
	return strings.TrimPrefix(strings.TrimPrefix(importPath, module), "/")
}

func MatchAny(patterns []string, dir string) bool {
	return slices.ContainsFunc(patterns, func(pattern string) bool { return matchDir(pattern, dir) })
}

func MatchAnyFile(patterns []string, file string) bool {
	return slices.ContainsFunc(patterns, func(pattern string) bool { return matchFile(pattern, file) })
}

func MatchImport(pattern, importPath, module string) bool {
	if pattern == "." || strings.HasPrefix(pattern, "./") {
		return Within(importPath, module) && matchDir(pattern, Dir(importPath, module))
	}
	if below, ok := strings.CutSuffix(pattern, "/..."); ok {
		return importPath == below || strings.HasPrefix(importPath, below+"/")
	}

	return importPath == pattern
}

func matchDir(pattern, dir string) bool {
	pattern = strings.TrimPrefix(path.Clean(pattern), "./")
	switch below, ok := strings.CutSuffix(pattern, "/..."); {
	case pattern == "...":
		return true
	case ok:
		return dir == below || strings.HasPrefix(dir, below+"/")
	case pattern == ".":
		return dir == ""
	}

	return dir == pattern
}

func matchFile(pattern, file string) bool {
	if strings.HasSuffix(pattern, ".go") {
		return strings.TrimPrefix(path.Clean(pattern), "./") == file
	}

	dir := path.Dir(file)
	if dir == "." {
		dir = ""
	}

	return matchDir(pattern, dir)
}
