package rules

import (
	"go.peakoss.com/tenken/internal/check"
)

// AppNoInit reports an init function.
func AppNoInit() check.Rule {
	return NoInit("app/no-init", nil)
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

// AppNoWeakCrypto reports an import of a broken hash or cipher.
func AppNoWeakCrypto() check.Rule {
	rule := NoImportsOf("app/no-weak-crypto", nil, "crypto/md5", "crypto/sha1", "crypto/des", "crypto/rc4")
	rule.Hint = "use crypto/sha256, or hash/fnv when it only compares values"

	return rule
}

// AppNoMathRand reports an import of math/rand.
func AppNoMathRand() check.Rule {
	rule := NoImportsOf("app/no-math-rand", nil, "math/rand", "math/rand/v2")
	rule.Hint = "use crypto/rand"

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
