package laravel

import (
	"go.peakoss.com/tenken/internal/laravelrules"
)

// EnvRules is the chain of rules that [Env] starts.
type EnvRules struct{ chain }

// Env starts a chain of rules about reading the environment.
func Env() EnvRules { return EnvRules{} }

// OnlyReadInBootstrap adds env/only-read-in-bootstrap: nothing outside main,
// bootstrap and services calls os.Getenv, os.LookupEnv or os.Environ.
// Everything else reads the typed configuration with config.From(ctx) or a
// service.
func (e EnvRules) OnlyReadInBootstrap() EnvRules {
	return EnvRules{e.add(laravelrules.EnvOnlyReadInBootstrap())}
}

// All adds every built-in rule of the chain.
func (e EnvRules) All() EnvRules {
	return EnvRules{e.with(Env().OnlyReadInBootstrap().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (e EnvRules) Hint(hint string) EnvRules {
	return EnvRules{e.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (e EnvRules) Except(patterns ...string) EnvRules {
	return EnvRules{e.except(patterns)}
}
