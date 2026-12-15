package rules

import (
	"go.peakoss.com/tenken/internal/check"
)

// EnvOnlyReadInBootstrap reports a read of the environment outside main,
// bootstrap and services.
func EnvOnlyReadInBootstrap() check.Rule {
	rule := NoUsesOf("env/only-read-in-bootstrap", "should read settings in bootstrap or services instead of calling %s",
		"os.Getenv", "os.LookupEnv", "os.Environ")
	rule.Except = []string{".", bootstrapPattern, "./services/..."}

	return rule
}
