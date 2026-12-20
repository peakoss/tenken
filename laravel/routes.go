package laravel

import (
	"go.peakoss.com/tenken"
	"go.peakoss.com/tenken/internal/laravelrules"
)

// RouteRules is the chain of rules that [Routes] starts.
type RouteRules struct{ tenken.PackageRules }

// Routes starts a chain of rules about the routes package and the route names
// code links to.
func Routes() RouteRules { return RouteRules{part("routes", "./routes/...")} }

// NoUnknownNames adds routes/no-unknown-names: every route name that code links
// or redirects to, with urls.Route, web.RedirectRoute and the signed URLs, is
// the name of a route, one that Name gives, with the prefixes of the groups
// around it, or one that Resource gives. The rule skips itself when a route is
// named with something other than a constant, as it then can't know every name.
func (r RouteRules) NoUnknownNames() RouteRules {
	return RouteRules{addPart(r.PackageRules, laravelrules.RoutesNoUnknownNames())}
}

// OnlyImportedByBootstrap adds routes/only-imported-by-bootstrap: only
// bootstrap imports the routes.
func (r RouteRules) OnlyImportedByBootstrap() RouteRules {
	return RouteRules{addPart(r.PackageRules, laravelrules.RoutesOnlyImportedByBootstrap())}
}

// All adds every built-in rule of the chain.
func (r RouteRules) All() RouteRules {
	return RouteRules{withPart(r.PackageRules, Routes().NoUnknownNames().OnlyImportedByBootstrap().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (r RouteRules) Hint(hint string) RouteRules {
	return RouteRules{r.PackageRules.Hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (r RouteRules) Except(patterns ...string) RouteRules {
	return RouteRules{r.PackageRules.Except(patterns...)}
}
