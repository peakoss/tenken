package check

import "testing"

func TestParseSymbol(t *testing.T) {
	t.Parallel()

	tests := map[string]Symbol{
		"time.Now":                    {"time", "Now"},
		"net/http.Request.FormValue":  {"net/http", "Request.FormValue"},
		"go.laravel.com.Listen":       {"go.laravel.com", "Listen"},
		"go.laravel.com/model.Create": {"go.laravel.com/model", "Create"},
		"panic":                       {"", "panic"},
	}

	for text, want := range tests {
		if got := ParseSymbol(text); got != want {
			t.Errorf("ParseSymbol(%q) = %v, want %v", text, got, want)
		}
	}
}
