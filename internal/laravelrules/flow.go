package laravelrules

import (
	"cmp"
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"go.peakoss.com/tenken/internal/check"
)

// A handler is a function that answers a request, with the steps it takes.
type handler struct {
	name  string
	steps []step
}

// A step is a call of a handler that the authorization rules care about, in
// the order it runs.
type step struct {
	name  string
	at    token.Pos
	order token.Pos

	authorizes bool
	input      bool
	action     bool
	change     bool
	authorized bool

	conditional bool
	discarded   bool
}

func handlerRule(name string, inspect func(pass *check.Pass, handler handler)) check.Rule {
	return check.Rule{
		Name:  name,
		Scope: []string{handlersPattern, routesPattern},
		Needs: slices.Concat(authorizations, readerSymbols, changes),
		Check: func(pass *check.Pass) {
			for _, handler := range handlers(pass) {
				inspect(pass, handler)
			}
		},
	}
}

// handlers returns the exported handlers of a package under handlers, or the
// handlers that a route file declares or writes inline.
func handlers(pass *check.Pass) []handler {
	f := &flow{pass: pass, cache: map[*ast.BlockStmt][]step{}}

	var found []handler
	add := func(name string, body *ast.BlockStmt) {
		if body != nil {
			found = append(found, handler{name: name, steps: f.walk(pass.TypesInfo, body, map[*ast.BlockStmt]bool{})})
		}
	}

	for _, file := range pass.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch node := node.(type) {
			case *ast.FuncDecl:
				object, ok := pass.TypesInfo.Defs[node.Name].(*types.Func)
				if ok && isHandler(object.Signature()) && (object.Exported() || pass.In(routesPattern)) {
					add(object.Name(), node.Body)
				}
			case *ast.FuncLit:
				if signature, ok := pass.TypesInfo.TypeOf(node).(*types.Signature); ok && isHandler(signature) && pass.In(routesPattern) {
					add("route handler", node.Body)
				}
			}

			return true
		})
	}

	return found
}

// A flow follows a handler into the functions of the application it calls,
// so a check in a helper counts as the handler's own.
type flow struct {
	pass  *check.Pass
	cache map[*ast.BlockStmt][]step
}

func (f *flow) walk(info *types.Info, body *ast.BlockStmt, visiting map[*ast.BlockStmt]bool) []step {
	if cached, ok := f.cache[body]; ok {
		return cached
	}
	if visiting[body] {
		return nil
	}
	visiting[body] = true
	defer delete(visiting, body)

	var steps []step
	check.References(info, body, func(ident *ast.Ident, object types.Object, stack []ast.Node) {
		steps = append(steps, f.stepsAt(info, ident, object, stack, visiting)...)
	})
	slices.SortStableFunc(steps, func(x, y step) int { return cmp.Compare(x.order, y.order) })
	f.cache[body] = steps

	return steps
}

// stepsAt returns the steps of one reference of a handler: the call of an
// action, the steps of a function of the application it calls, or a call of
// the framework that authorizes, reads input or changes something.
func (f *flow) stepsAt(info *types.Info, ident *ast.Ident, object types.Object, stack []ast.Node, visiting map[*ast.BlockStmt]bool) []step {
	call := check.CalledAt(stack)
	at := step{at: ident.Pos(), order: ident.End(), conditional: check.Conditional(stack)}
	if call != nil {
		at.order = call.Rparen
		at.discarded = check.Discarded(stack, call)
	}

	if callee, ok := object.(*types.Func); ok {
		if f.isAction(callee) {
			return f.actionSteps(callee, at, visiting)
		}
		if called, declared := f.pass.Run().App().Function(callee); declared {
			return f.calledSteps(called, at, visiting)
		}
	}

	s, ok := check.SymbolOf(object)
	if !ok {
		return nil
	}

	at.name = s.String()
	at.authorizes = slices.Contains(authorizations, s)
	at.change = slices.Contains(changes, s)
	if read, reads := readers[s]; reads {
		at.input = read.input
		if read.validates && call != nil && authorizesItself(read.filled(info, ident, call)) {
			at.authorizes, at.input = true, false
		}
	}
	if !at.authorizes && !at.input && !at.change {
		return nil
	}

	return []step{at}
}

// actionSteps returns the call of an action, after the authorization of the
// action when it authorizes first, which makes the call authorized wherever
// it runs.
func (f *flow) actionSteps(action *types.Func, at step, visiting map[*ast.BlockStmt]bool) []step {
	at.name = action.Pkg().Name() + "." + action.Name()
	at.action = true
	if !f.authorizesFirst(action, visiting) {
		return []step{at}
	}
	at.authorized = true

	authorizes := step{name: at.name, at: at.at, order: at.order - 1, conditional: at.conditional, authorizes: true}

	return []step{authorizes, at}
}

// calledSteps returns the steps of a function of the application as steps of
// the call at, so what the function does counts as the caller's own. A step
// is discarded when the function drops its result, or the caller drops what
// the function returns.
func (f *flow) calledSteps(called check.Function, at step, visiting map[*ast.BlockStmt]bool) []step {
	inner := f.walk(called.Info, called.Declaration.Body, visiting)
	dropped := at.discarded && called.Declaration.Type.Results.NumFields() > 0
	steps := make([]step, len(inner))
	for i, s := range inner {
		s.at, s.order = at.at, at.order
		s.conditional = s.conditional || at.conditional
		s.discarded = s.discarded || dropped
		steps[i] = s
	}

	return steps
}

// authorizesFirst reports whether an action authorizes before it changes
// anything. The framework lets any function that has the context authorize,
// so an action that does counts as an authorization of the handler.
func (f *flow) authorizesFirst(action *types.Func, visiting map[*ast.BlockStmt]bool) bool {
	called, declared := f.pass.Run().App().Function(action)
	if !declared {
		return false
	}

	steps := f.walk(called.Info, called.Declaration.Body, visiting)
	first := slices.IndexFunc(steps, func(s step) bool { return s.authorizes || s.action || s.change })

	return first >= 0 && steps[first].authorizes && !steps[first].conditional && !steps[first].discarded
}

func (f *flow) isAction(function *types.Func) bool {
	return function.Pkg() != nil && function.Signature().Recv() == nil && f.pass.Imports(actionsPattern, function.Pkg().Path())
}
