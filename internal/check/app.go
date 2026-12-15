// Package check loads an application and checks it against rules. It also
// holds what a rule reads the code with: patterns, symbols, calls and
// constants.
package check

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"golang.org/x/mod/modfile"
	"golang.org/x/tools/go/packages"
)

var (
	errNoModule       = errors.New("no go.mod")
	errDoesNotCompile = errors.New("doesn't compile, so its architecture can't be checked")
	errNoPackages     = errors.New("holds no Go packages")
)

// An App is an application, loaded and type checked.
type App struct {
	root     string
	module   string
	fset     *token.FileSet
	packages []*packages.Package

	// modules are the application's module and the modules it requires.
	modules []string

	// imported and sources are the packages that the application imports
	// directly and their files.
	imported map[string]*types.Package
	sources  map[string][]string

	generated map[string]bool
	functions map[*types.Func]Function

	mu           sync.Mutex
	dependencies map[string]dependency
}

// A Function is the declaration of a function of the application.
type Function struct {
	Info        *types.Info
	Declaration *ast.FuncDecl
}

// ModuleRoot returns the directory of the go.mod of dir, or of the closest
// directory above it.
func ModuleRoot(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", fmt.Errorf("tenken: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		dir = resolved
	}

	for at := dir; ; at = filepath.Dir(at) {
		if _, err := os.Stat(filepath.Join(at, "go.mod")); err == nil {
			return at, nil
		}
		if at == filepath.Dir(at) {
			return "", fmt.Errorf("tenken: %w in %s or the directories above it", errNoModule, dir)
		}
	}
}

// Load loads the application whose go.mod is in root.
func Load(root string) (*App, error) {
	found, err := packages.Load(&packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports |
			packages.NeedTypes | packages.NeedTypesSizes | packages.NeedSyntax | packages.NeedTypesInfo | packages.NeedModule,
		Dir: root,
	}, "./...")
	if err != nil {
		return nil, fmt.Errorf("tenken: loading %s: %w", root, err)
	}

	a := &App{
		root:         root,
		imported:     map[string]*types.Package{},
		sources:      map[string][]string{},
		generated:    map[string]bool{},
		functions:    map[*types.Func]Function{},
		dependencies: map[string]dependency{},
	}

	var problems []string
	for _, pkg := range found {
		for _, problem := range pkg.Errors {
			problems = append(problems, problem.Error())
		}
		if pkg.Module != nil && pkg.Module.Main {
			a.module = pkg.Module.Path
		}
	}
	if len(problems) > 0 {
		return nil, fmt.Errorf("tenken: %s %w:\n%s", root, errDoesNotCompile, strings.Join(problems, "\n"))
	}
	if a.module == "" {
		return nil, fmt.Errorf("tenken: %s %w", root, errNoPackages)
	}

	a.modules = a.requiredModules()
	for _, pkg := range found {
		if pkg.Types != nil && pkg.TypesInfo != nil {
			a.add(pkg)
		}
	}
	slices.SortFunc(a.packages, func(x, y *packages.Package) int { return cmp.Compare(x.PkgPath, y.PkgPath) })

	if err := watch(root); err != nil {
		return nil, err
	}

	return a, nil
}

func (a *App) Module() string {
	return a.module
}

// Function returns the declaration of a function of the application, when it
// has a body.
func (a *App) Function(function *types.Func) (Function, bool) {
	if function == nil {
		return Function{}, false
	}
	declared, ok := a.functions[function.Origin()]

	return declared, ok && declared.Declaration.Body != nil
}

// Sources returns the files of a package that the application imports.
func (a *App) Sources(importPath string) []string {
	return a.sources[importPath]
}

// Position returns the file, from the root of the application, and the line
// of pos.
func (a *App) Position(pos token.Pos) (string, int) {
	position := a.fset.Position(pos)

	return a.relative(position.Filename), position.Line
}

// The files of the application that are not Go, such as .env.example or the
// views, are read through an [os.Root], so a name that code writes, such as
// the view "../../secrets", never reads outside the application.

// ReadFile returns the content of a file of the application, named from its
// root, and whether it could be read.
func (a *App) ReadFile(name string) ([]byte, bool) {
	var content []byte
	ok := a.inRoot(func(root *os.Root) bool {
		var err error
		content, err = root.ReadFile(name)

		return err == nil
	})

	return content, ok
}

// Files returns the files below a directory of the application, named from
// that directory, and false when there is no such directory.
func (a *App) Files(dir string) ([]string, bool) {
	var files []string
	ok := a.inRoot(func(root *os.Root) bool {
		err := fs.WalkDir(root.FS(), dir, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				files = append(files, strings.TrimPrefix(path, dir+"/"))
			}

			return err
		})

		return err == nil
	})

	return files, ok
}

// inRoot runs read with the root of the application, which it closes after,
// and reports whether both succeeded.
func (a *App) inRoot(read func(root *os.Root) bool) bool {
	root, err := os.OpenRoot(a.root)
	if err != nil {
		return false
	}
	ok := read(root)

	return root.Close() == nil && ok
}

// add adds a package of the application, with the packages it imports, its
// generated files and its functions.
func (a *App) add(pkg *packages.Package) {
	a.fset = pkg.Fset
	a.packages = append(a.packages, pkg)

	for _, dependency := range pkg.Types.Imports() {
		if source, direct := pkg.Imports[dependency.Path()]; direct {
			a.imported[dependency.Path()] = dependency
			a.sources[dependency.Path()] = source.GoFiles
		}
	}
	for _, file := range pkg.Syntax {
		if ast.IsGenerated(file) {
			a.generated[a.fset.Position(file.Package).Filename] = true
		}
	}
	for _, declaration := range Functions(pkg.Syntax) {
		if object, ok := pkg.TypesInfo.Defs[declaration.Name].(*types.Func); ok {
			a.functions[object] = Function{Info: pkg.TypesInfo, Declaration: declaration}
		}
	}
}

// requiredModules returns the module of the application and the modules its
// go.mod requires.
func (a *App) requiredModules() []string {
	definition, ok := a.ReadFile("go.mod")
	if !ok {
		return nil
	}
	file, err := modfile.ParseLax("go.mod", definition, nil)
	if err != nil {
		return nil
	}

	var modules []string
	if file.Module != nil {
		modules = append(modules, file.Module.Mod.Path)
	}
	for _, requirement := range file.Require {
		modules = append(modules, requirement.Mod.Path)
	}

	return modules
}

func (a *App) relative(filename string) string {
	relative, err := filepath.Rel(a.root, filename)
	if err != nil {
		return filepath.ToSlash(filename)
	}

	return filepath.ToSlash(relative)
}

// watch lists every directory of the application in this process. go test
// reuses a passing result until a file or directory the test itself opened
// changes, and it can't see what the go command read to find the packages,
// so a new file would otherwise go unchecked.
func watch(root string) error {
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		if entry.IsDir() && path != root && (strings.HasPrefix(name, ".") || name == "node_modules" || name == "vendor") {
			return filepath.SkipDir
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("tenken: reading %s: %w", root, err)
	}

	return nil
}
