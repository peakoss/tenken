package check

import "testing"

func TestMatchAnyFile(t *testing.T) {
	t.Parallel()

	tests := []struct {
		pattern, file string
		want          bool
	}{
		{"./...", "main.go", true},
		{".", "main.go", true},
		{".", "handlers/posts/posts.go", false},
		{"./handlers", "handlers/handlers.go", true},
		{"./handlers", "handlers/posts/posts.go", false},
		{"./handlers/...", "handlers/posts/posts.go", true},
		{"./handlers/...", "handlersx/posts.go", false},
		{"./actions/legacy.go", "actions/legacy.go", true},
		{"./actions/legacy.go", "actions/posts.go", false},
	}

	for _, test := range tests {
		if got := MatchAnyFile([]string{test.pattern}, test.file); got != test.want {
			t.Errorf("MatchAnyFile(%q, %q) = %v, want %v", test.pattern, test.file, got, test.want)
		}
	}
}

func TestMatchImport(t *testing.T) {
	t.Parallel()

	tests := []struct {
		pattern, importPath string
		want                bool
	}{
		{"./models/...", "app/models", true},
		{"./models/...", "app/models/scopes", true},
		{"./models", "app/models/scopes", false},
		{".", "app", true},
		{"./...", "example.com/other", false},
		{"go.laravel.com/web", "go.laravel.com/web", true},
		{"github.com/stripe/stripe-go/...", "github.com/stripe/stripe-go/charge", true},
		{"github.com/stripe/stripe-go/...", "github.com/stripe/stripe-gox", false},
	}

	for _, test := range tests {
		if got := MatchImport(test.pattern, test.importPath, "app"); got != test.want {
			t.Errorf("MatchImport(%q, %q) = %v, want %v", test.pattern, test.importPath, got, test.want)
		}
	}
}

func TestPatternProblem(t *testing.T) {
	t.Parallel()

	tests := []struct {
		pattern string
		imports bool
		want    string
	}{
		{"./billing", false, ""},
		{"./handlers/...", false, ""},
		{".", false, ""},
		{"./actions/legacy.go", false, ""},
		{"github.com/stripe/stripe-go/...", true, ""},
		{"billing", false, `should start with ./, as in "./billing"`},
		{"../shared", false, "leaves the application"},
		{"./../shared", true, "leaves the application"},
		{"./handlers/../../shared", false, "leaves the application"},
		{"/etc", true, "leaves the application"},
		{`.\handlers`, false, "is not a pattern"},
		{"", true, "is not a pattern"},
	}

	for _, test := range tests {
		if got := patternProblem(test.pattern, test.imports); got != test.want {
			t.Errorf("patternProblem(%q, %v) = %q, want %q", test.pattern, test.imports, got, test.want)
		}
	}
}

func TestScopeName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		patterns []string
		want     string
	}{
		{nil, "app"},
		{[]string{"./handlers/..."}, "handlers"},
		{[]string{"./handlers/...", "./routes"}, "handlers,routes"},
		{[]string{"./handlers", "./handlers/..."}, "handlers"},
		{[]string{"./handlers", "./..."}, "app"},
	}

	for _, test := range tests {
		if got := ScopeName(test.patterns); got != test.want {
			t.Errorf("ScopeName(%q) = %q, want %q", test.patterns, got, test.want)
		}
	}
}

func TestPatternName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		patterns []string
		want     string
	}{
		{nil, "app"},
		{[]string{"./..."}, "app"},
		{[]string{"."}, "app"},
		{[]string{"./handlers/...", "./routes"}, "handlers"},
		{[]string{"./handlers/api"}, "handlers/api"},
		{[]string{"github.com/stripe/stripe-go/..."}, "github.com/stripe/stripe-go"},
	}

	for _, test := range tests {
		if got := PatternName(test.patterns); got != test.want {
			t.Errorf("PatternName(%q) = %q, want %q", test.patterns, got, test.want)
		}
	}
}
