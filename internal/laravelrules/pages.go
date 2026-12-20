package laravelrules

import (
	"path"
	"slices"
	"strings"

	"go.peakoss.com/tenken/internal/check"
)

const (
	pagesDirectory = "resources/js/pages"
	viewsDirectory = "resources/views"
)

var (
	pageExtensions = []string{".tsx", ".jsx", ".ts", ".js", ".vue", ".svelte"}
	viewExtensions = []string{".html", ".txt"}
)

// InertiaNoUnknownPages reports an Inertia page that code renders and no
// component has.
func InertiaNoUnknownPages() check.Rule {
	return check.Rule{
		Name:  "inertia/no-unknown-pages",
		Needs: []check.Symbol{routerInertia},
		Whole: func(run *check.Run) {
			pages, ok := named(run, pagesDirectory, pageExtensions, false)
			if !ok {
				run.Skipf("no %s directory", pagesDirectory)
				return
			}

			for _, pass := range run.Passes(check.Everything) {
				for _, page := range renderedPages(pass) {
					if !pages[page.Value] {
						pass.Reportf(page.At, "inertia page %q has no component in %s", page.Value, pagesDirectory)
					}
				}
			}
		},
	}
}

// renderedPages returns the Inertia pages that a package names: in a call of
// the inertia package or of route.Inertia, or as the constant that the
// Component method of a page type returns.
func renderedPages(pass *check.Pass) []check.String {
	var pages []check.String
	pass.Calls(func(c check.Call) {
		if c.Symbol.Pkg != inertiaPath && c.Symbol != routerInertia {
			return
		}
		if component, ok := c.String("component"); ok {
			pages = append(pages, component)
		}
	})

	for _, function := range check.Functions(pass.Files) {
		if function.Recv != nil && function.Name.Name == "Component" {
			if component, ok := check.ReturnedString(pass.TypesInfo, function); ok {
				pages = append(pages, component)
			}
		}
	}

	return pages
}

// ViewsNoUnknownViews reports a view that code renders and no file has.
func ViewsNoUnknownViews() check.Rule {
	return check.Rule{
		Name:  "views/no-unknown-views",
		Needs: viewers,
		Whole: func(run *check.Run) {
			views, ok := named(run, viewsDirectory, viewExtensions, true)
			if !ok {
				run.Skipf("no %s directory", viewsDirectory)
				return
			}

			for _, pass := range run.Passes(check.Everything) {
				pass.Calls(func(c check.Call) {
					name, ok := c.String("name")
					if ok && slices.Contains(viewers, c.Symbol) && !strings.Contains(name.Value, "::") && !views[name.Value] {
						pass.Reportf(name.At, "view %q has no file in %s", name.Value, viewsDirectory)
					}
				})
			}
		},
	}
}

// named returns the names of the files of a directory with one of the
// extensions, without it: Posts/Index for Posts/Index.tsx. With dots, a slash
// is a dot, as the framework names views: admin.profile for
// admin/profile.html. It returns false when there is no such directory.
func named(run *check.Run, dir string, extensions []string, dots bool) (map[string]bool, bool) {
	files, ok := run.App().Files(dir)
	names := map[string]bool{}
	for _, file := range files {
		if extension := path.Ext(file); slices.Contains(extensions, extension) {
			name := strings.TrimSuffix(file, extension)
			if dots {
				name = strings.ReplaceAll(name, "/", ".")
			}
			names[name] = true
		}
	}

	return names, ok
}
