package laravel

import (
	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/internal/laravelrules"
)

// JobRules is the chain of rules that [Jobs] starts.
type JobRules struct{ tenken.PackageRules }

// Jobs starts a chain of rules about the queued jobs in the packages under
// jobs.
func Jobs() JobRules { return JobRules{part("jobs", "./jobs/...")} }

// NoUnregisteredJobs adds jobs/no-unregistered-jobs: every job of the jobs
// package is listed in jobs.All. Dispatching a job that is not fails when the
// application runs.
func (j JobRules) NoUnregisteredJobs() JobRules {
	return JobRules{addPart(j.PackageRules, laravelrules.JobsNoUnregisteredJobs())}
}

// NoHTTP adds jobs/no-http: the jobs import no HTTP packages.
func (j JobRules) NoHTTP() JobRules {
	return JobRules{addPart(j.PackageRules, laravelrules.JobsNoHTTP())}
}

// All adds every built-in rule of the chain.
func (j JobRules) All() JobRules {
	return JobRules{withPart(j.PackageRules, Jobs().NoUnregisteredJobs().NoHTTP().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (j JobRules) Hint(hint string) JobRules {
	return JobRules{j.PackageRules.Hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (j JobRules) Except(patterns ...string) JobRules {
	return JobRules{j.PackageRules.Except(patterns...)}
}

// ListenerRules is the chain of rules that [Listeners] starts.
type ListenerRules struct{ tenken.PackageRules }

// Listeners starts a chain of rules about the event listeners in the packages
// under listeners.
func Listeners() ListenerRules { return ListenerRules{part("listeners", "./listeners/...")} }

// NoUnregisteredListeners adds listeners/no-unregistered-listeners: every
// listener of the listeners package is listed in listeners.All. The framework
// never calls a listener that is not, and nothing says so.
func (l ListenerRules) NoUnregisteredListeners() ListenerRules {
	return ListenerRules{addPart(l.PackageRules, laravelrules.ListenersNoUnregisteredListeners())}
}

// NoHTTP adds listeners/no-http: the listeners import no HTTP packages.
func (l ListenerRules) NoHTTP() ListenerRules {
	return ListenerRules{addPart(l.PackageRules, laravelrules.ListenersNoHTTP())}
}

// All adds every built-in rule of the chain.
func (l ListenerRules) All() ListenerRules {
	return ListenerRules{withPart(l.PackageRules, Listeners().NoUnregisteredListeners().NoHTTP().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (l ListenerRules) Hint(hint string) ListenerRules {
	return ListenerRules{l.PackageRules.Hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (l ListenerRules) Except(patterns ...string) ListenerRules {
	return ListenerRules{l.PackageRules.Except(patterns...)}
}

// CommandRules is the chain of rules that [Commands] starts.
type CommandRules struct{ tenken.PackageRules }

// Commands starts a chain of rules about the console commands in the packages
// under commands.
func Commands() CommandRules { return CommandRules{part("commands", "./commands/...")} }

// NoUnregisteredCommands adds commands/no-unregistered-commands: every
// command of the commands package is listed in commands.All. A command that
// is not can't be run.
func (c CommandRules) NoUnregisteredCommands() CommandRules {
	return CommandRules{addPart(c.PackageRules, laravelrules.CommandsNoUnregisteredCommands())}
}

// NoHTTP adds commands/no-http: the commands import no HTTP packages.
func (c CommandRules) NoHTTP() CommandRules {
	return CommandRules{addPart(c.PackageRules, laravelrules.CommandsNoHTTP())}
}

// All adds every built-in rule of the chain.
func (c CommandRules) All() CommandRules {
	return CommandRules{withPart(c.PackageRules, Commands().NoUnregisteredCommands().NoHTTP().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (c CommandRules) Hint(hint string) CommandRules {
	return CommandRules{c.PackageRules.Hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (c CommandRules) Except(patterns ...string) CommandRules {
	return CommandRules{c.PackageRules.Except(patterns...)}
}
