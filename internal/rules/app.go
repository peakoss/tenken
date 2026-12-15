package rules

import (
	"maps"
	"slices"

	"go.peakoss.com/tenken/internal/check"
)

// AppNoInit reports an init function.
func AppNoInit() check.Rule {
	return NoInit("app/no-init", nil)
}

// AppNoWallClock reports a read of the wall clock.
func AppNoWallClock() check.Rule {
	replacements := map[string]string{
		"Now":   "date.Now(ctx)",
		"Since": "date.Now(ctx).Sub(t)",
		"Until": "t.Sub(date.Now(ctx))",
	}

	return check.Rule{
		Name:  "app/no-wall-clock",
		Needs: check.Symbols(map[string][]string{"time": slices.Collect(maps.Keys(replacements))}),
		Check: func(pass *check.Pass) {
			for _, file := range pass.Files {
				for _, use := range check.Uses(pass.TypesInfo, file) {
					if replacement, ok := replacements[use.Symbol.Name]; ok && use.Symbol.Pkg == "time" {
						pass.Reportf(use.Ident.Pos(), "should use %s instead of %s", replacement, use.Symbol)
					}
				}
			}
		},
	}
}

// AppNoSleep reports a call of time.Sleep outside main.
func AppNoSleep() check.Rule {
	return outsideMain(NoUsesOf("app/no-sleep",
		"should wait on a timer and ctx.Done(), or dispatch a delayed job, instead of calling %s", "time.Sleep"))
}

// AppNoPrint reports a call that prints debugging output.
func AppNoPrint() check.Rule {
	return NoUsesOf("app/no-print", "should use log/slog instead of %s",
		"fmt.Print", "fmt.Printf", "fmt.Println", "print", "println", "runtime/debug.PrintStack", "runtime.Breakpoint")
}

// AppNoExit reports a call that ends the process outside main.
func AppNoExit() check.Rule {
	return outsideMain(NoUsesOf("app/no-exit", "should return an error instead of calling %s",
		"os.Exit", "log.Fatal", "log.Fatalf", "log.Fatalln"))
}

// AppNoBackgroundContext reports a context that code outside main starts
// itself.
func AppNoBackgroundContext() check.Rule {
	return outsideMain(NoUsesOf("app/no-background-context", "should pass on the caller's context instead of calling %s",
		"context.Background", "context.TODO"))
}

// AppNoHTTPClient reports a request made with net/http instead of the
// framework.
func AppNoHTTPClient() check.Rule {
	return NoUsesOf("app/no-http-client", "should use go.laravel.com/httpclient instead of %s",
		"net/http.Get", "net/http.Head", "net/http.Post", "net/http.PostForm", "net/http.DefaultClient")
}

// AppNoExec reports a program run with os/exec instead of the framework.
func AppNoExec() check.Rule {
	return NoUsesOf("app/no-exec", "should use go.laravel.com/process instead of %s", "os/exec.Command", "os/exec.CommandContext")
}

// AppNoWeakCrypto reports an import of a broken hash or cipher.
func AppNoWeakCrypto() check.Rule {
	rule := NoImportsOf("app/no-weak-crypto", nil, "crypto/md5", "crypto/sha1", "crypto/des", "crypto/rc4")
	rule.Hint = "use crypto/sha256, or hash/fnv when it only compares values"

	return rule
}

// AppNoMathRand reports an import of math/rand outside database.
func AppNoMathRand() check.Rule {
	rule := NoImportsOf("app/no-math-rand", nil, "math/rand", "math/rand/v2")
	rule.Hint = "use crypto/rand"
	rule.Except = []string{"./database/..."}

	return rule
}

// AppNoUnsafe reports an import of unsafe or plugin.
func AppNoUnsafe() check.Rule {
	return NoImportsOf("app/no-unsafe", nil, "unsafe", "plugin")
}

func outsideMain(rule check.Rule) check.Rule {
	rule.Except = []string{"."}

	return rule
}
