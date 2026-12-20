package laravel

import (
	"go.peakoss.com/tenken/internal/laravelrules"
)

// InertiaRules is the chain of rules that [Inertia] starts.
type InertiaRules struct{ chain }

// Inertia starts a chain of rules about the Inertia pages that the application
// renders.
func Inertia() InertiaRules { return InertiaRules{} }

// NoUnknownPages adds inertia/no-unknown-pages: every page that inertia.Render,
// the Component method of a page type or route.Inertia names has a component in
// resources/js/pages, Posts/Index.tsx for "Posts/Index", as a .tsx, .jsx, .ts,
// .js, .vue or .svelte file. The name must match the file exactly, as it does
// on a Linux server.
func (i InertiaRules) NoUnknownPages() InertiaRules {
	return InertiaRules{i.add(laravelrules.InertiaNoUnknownPages())}
}

// All adds every built-in rule of the chain.
func (i InertiaRules) All() InertiaRules {
	return InertiaRules{i.with(Inertia().NoUnknownPages().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (i InertiaRules) Hint(hint string) InertiaRules {
	return InertiaRules{i.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (i InertiaRules) Except(patterns ...string) InertiaRules {
	return InertiaRules{i.except(patterns)}
}

// ViewRules is the chain of rules that [Views] starts.
type ViewRules struct{ chain }

// Views starts a chain of rules about the views that the application renders.
func Views() ViewRules { return ViewRules{} }

// NoUnknownViews adds views/no-unknown-views: every view that web.View,
// route.View, view.Render or view.Exists names has a file in resources/views,
// named as the framework names views: admin/profile.html is "admin.profile". A
// view of a package, such as "pagination::links", is the package's to ship.
func (v ViewRules) NoUnknownViews() ViewRules {
	return ViewRules{v.add(laravelrules.ViewsNoUnknownViews())}
}

// All adds every built-in rule of the chain.
func (v ViewRules) All() ViewRules {
	return ViewRules{v.with(Views().NoUnknownViews().Rules()...)}
}

// Hint adds a hint, such as what to use instead, to what the rules added by
// the method before it report.
func (v ViewRules) Hint(hint string) ViewRules {
	return ViewRules{v.hint(hint)}
}

// Except exempts the directories and files that the patterns match from the
// rules added by the method before it.
func (v ViewRules) Except(patterns ...string) ViewRules {
	return ViewRules{v.except(patterns)}
}
