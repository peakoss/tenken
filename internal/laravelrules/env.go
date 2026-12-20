package laravelrules

import (
	"go.peakoss.com/tenken/internal/check"
	"go.peakoss.com/tenken/internal/rules"
)

// EnvOnlyReadInBootstrap reports a read of the environment outside main,
// bootstrap and services.
func EnvOnlyReadInBootstrap() check.Rule {
	rule := rules.NoUsesOf("env/only-read-in-bootstrap", "should read settings in bootstrap or services instead of calling %s",
		"os.Getenv", "os.LookupEnv", "os.Environ")
	rule.Except = []string{".", bootstrapPattern, "./services/..."}

	return rule
}
