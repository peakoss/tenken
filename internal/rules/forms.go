package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/types/typeutil"

	"go.peakoss.com/tenken/internal/check"
)

const (
	validationPath     = laravelPath + "/validation"
	validationRulePath = validationPath + "/rule"
	numericPath        = laravelPath + "/numeric"
	hashPath           = laravelPath + "/hash"
)

var (
	fieldRule = check.Symbol{Pkg: validationRulePath, Name: "Field"}

	formRules = check.Symbol{Pkg: validationPath, Name: "For"}
)

var limitSymbols = check.Symbols(map[string][]string{
	validationPath:     {"For"},
	validationRulePath: {"Field", "Each", "Required", "Min", "Max", "Between", "Size", "In"},
})

// A limit is which ends of a field its rules limit: its smallest value, length
// or number of items, its largest, or both.
type limit struct{ min, max bool }

var both = limit{min: true, max: true}

// stringLimits are the rules that limit the length of a string. Required
// limits it below, as the framework turns an empty string into null. A rule
// that fixes the shape of the value, such as In, UUID or Email, limits both
// ends. A method of a rule starts with a dot, as the Max of rule.Password.
var stringLimits = map[string]limit{
	"Required": {min: true}, "Min": {min: true}, "Max": {max: true}, "Between": both, "Size": both,
	"In": both, "Same": both, "Digits": both, "DigitsBetween": both, "MinDigits": {min: true}, "MaxDigits": {max: true},
	"UUID": both, "UUIDVersion": both, "ULID": both, "Email": both,
	"Date": both, "DateTime": both, "DateFormat": both, "Timezone": both,
	"IP": both, "IPv4": both, "IPv6": both, "MACAddress": both, "HexColor": both,
	"Boolean": both, "Accepted": both, "Declined": both,
	"Password": {min: true}, ".Min": {min: true}, ".Max": {max: true}, "hash.Password": {max: true},
}

var numberLimits = map[string]limit{
	"Min": {min: true}, "Max": {max: true}, "Between": both, "Size": both, "In": both, "Same": both,
	"GT": {min: true}, "GTE": {min: true}, "LT": {max: true}, "LTE": {max: true},
	"Digits": both, "DigitsBetween": both, "MinDigits": {min: true}, "MaxDigits": {max: true},
	"Boolean": both, "Accepted": both, "Declined": both,
}

// FormsNoUnboundedStrings reports a string of a form without a maximum length.
func FormsNoUnboundedStrings() check.Rule {
	return fieldsRule("forms/no-unbounded-strings", func(pass *check.Pass, f field) {
		switch {
		case isText(f.holds) && !f.limit(stringLimits).max:
			pass.Reportf(f.at, "%s is a string with no maximum length: add rule.Max or rule.Between", f.name)
		case isText(itemType(f.holds)) && !f.itemLimit(stringLimits).max:
			pass.Reportf(f.at, "the items of %s are strings with no maximum length: add rule.Each(rule.Max(n))", f.name)
		}
	})
}

// FormsNoUnboundedNumbers reports a number of a form without a maximum.
func FormsNoUnboundedNumbers() check.Rule {
	return fieldsRule("forms/no-unbounded-numbers", func(pass *check.Pass, f field) {
		switch {
		case isNumber(f.holds) && !f.limit(numberLimits).max:
			pass.Reportf(f.at, "%s is a number with no maximum: add rule.Max or rule.Between", f.name)
		case isNumber(itemType(f.holds)) && !f.itemLimit(numberLimits).max:
			pass.Reportf(f.at, "the items of %s are numbers with no maximum: add rule.Each(rule.Max(n))", f.name)
		}
	})
}

// FormsNoMissingMinimums reports a string or a number of a form without a
// minimum.
func FormsNoMissingMinimums() check.Rule {
	return fieldsRule("forms/no-missing-minimums", func(pass *check.Pass, f field) {
		switch {
		case isText(f.holds) && !f.limit(stringLimits).min && !saysWhenEmpty(f.holds):
			pass.Reportf(f.at, "%s is a string with no minimum length: add rule.Required, rule.Min or rule.Between", f.name)
		case isNumber(f.holds) && !f.limit(numberLimits).min && !isUnsigned(f.holds):
			pass.Reportf(f.at, "%s is a number with no minimum: add rule.Min or rule.Between", f.name)
		}
	})
}

// A field is a field of a form, with the rules that rule.Field binds to it.
// A field that no rule.Field names has none.
type field struct {
	name  string
	at    token.Pos
	holds types.Type
	rules []ast.Expr
	info  *types.Info
}

// fieldsRule returns a rule that inspects every field of a form: the fields
// that rule.Field binds rules to, and the fields that no rule.Field names. A
// form that spreads a slice into validation.For can't be read for the latter.
func fieldsRule(name string, inspect func(pass *check.Pass, f field)) check.Rule {
	return check.Rule{
		Name:  name,
		Needs: limitSymbols,
		Check: func(pass *check.Pass) {
			bound := map[*types.Var]bool{}
			var forms []*types.Named

			pass.Calls(func(c check.Call) {
				switch {
				case len(c.Expr.Args) == 0:
				case c.Symbol == formRules:
					form := check.NamedType(c.Info.TypeOf(c.Expr.Args[0]))
					if form != nil && !c.Expr.Ellipsis.IsValid() && !slices.Contains(forms, form) {
						forms = append(forms, form)
					}
				case c.Symbol == fieldRule:
					if f, ok := boundField(c); ok {
						bound[fieldVariable(c.Info, c.Expr.Args[0])] = true
						inspect(pass, f)
					}
				}
			})

			for _, form := range forms {
				for _, unbound := range unboundFields(pass, form, bound) {
					inspect(pass, unbound)
				}
			}
		},
	}
}

// boundField returns the field that a call of rule.Field binds rules to, and
// false for a call that spreads a slice of rules, which can't be read.
func boundField(c check.Call) (field, bool) {
	arguments := c.Info.Instances[c.Ident].TypeArgs
	if arguments.Len() == 0 || c.Expr.Ellipsis.IsValid() {
		return field{}, false
	}

	pointer := c.Expr.Args[0]
	at := pointer.Pos()
	if unary, ok := ast.Unparen(pointer).(*ast.UnaryExpr); ok {
		at = unary.X.Pos()
	}

	return field{name: fieldName(c.Info, pointer), at: at, holds: arguments.At(0), rules: c.Expr.Args[1:], info: c.Info}, true
}

// unboundFields returns the fields of a form of the package that a request
// fills and no rule.Field of the package names.
func unboundFields(pass *check.Pass, form *types.Named, bound map[*types.Var]bool) []field {
	structure, ok := form.Underlying().(*types.Struct)
	if !ok || form.Obj().Pkg() != pass.Pkg {
		return nil
	}

	var fields []field
	for i := range structure.NumFields() {
		variable := structure.Field(i)
		name, _, _ := strings.Cut(reflect.StructTag(structure.Tag(i)).Get("json"), ",")
		if variable.Exported() && !variable.Embedded() && name != "-" && !bound[variable] {
			fields = append(fields, field{name: form.Obj().Name() + "." + variable.Name(), at: variable.Pos(), holds: variable.Type(), info: pass.TypesInfo})
		}
	}

	return fields
}

func fieldVariable(info *types.Info, pointer ast.Expr) *types.Var {
	unary, ok := ast.Unparen(pointer).(*ast.UnaryExpr)
	if !ok {
		return nil
	}
	selector, ok := ast.Unparen(unary.X).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	variable, _ := info.Uses[selector.Sel].(*types.Var)

	return variable
}

func (f field) limit(limits map[string]limit) limit {
	return limitOf(f.info, f.rules, limits)
}

func (f field) itemLimit(limits map[string]limit) limit {
	var have limit
	for _, rule := range f.rules {
		each := limitOf(f.info, eachRules(f.info, rule), limits)
		have = limit{min: have.min || each.min, max: have.max || each.max}
	}

	return have
}

func limitOf(info *types.Info, rules []ast.Expr, limits map[string]limit) limit {
	var have limit
	for _, rule := range rules {
		for _, name := range ruleNames(info, rule) {
			have.min = have.min || limits[name].min
			have.max = have.max || limits[name].max
		}
	}

	return have
}

// ruleNames names the rule of the framework that an argument of rule.Field
// is, through rule.Message, followed by the methods called on it, each with a
// dot before its name: Password and .Max for rule.Password.Max(72). A rule in
// rule.When holds only sometimes and limits nothing.
func ruleNames(info *types.Info, expr ast.Expr) []string {
	expr = ast.Unparen(expr)
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return ruleVariable(info, expr)
	}

	function, _ := typeutil.Callee(info, call).(*types.Func)
	if function == nil || function.Pkg() == nil {
		return nil
	}
	if function.Signature().Recv() != nil {
		if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
			if names := ruleNames(info, selector.X); len(names) > 0 {
				return append(names, "."+function.Name())
			}
		}

		return nil
	}

	switch {
	case function.Pkg().Path() != validationRulePath:
	case function.Name() == "Message" && len(call.Args) > 0:
		return ruleNames(info, call.Args[0])
	case function.Name() != "When":
		return []string{function.Name()}
	}

	return nil
}

// ruleVariable names the rule that a variable of the framework is, such as
// rule.UUID, or hash.Password, which is named with its package.
func ruleVariable(info *types.Info, expr ast.Expr) []string {
	var ident *ast.Ident
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		ident = e.Sel
	case *ast.Ident:
		ident = e
	default:
		return nil
	}

	variable, ok := info.Uses[ident].(*types.Var)
	if !ok || variable.Pkg() == nil {
		return nil
	}
	switch variable.Pkg().Path() {
	case validationRulePath:
		return []string{variable.Name()}
	case hashPath:
		return []string{"hash." + variable.Name()}
	}

	return nil
}

func eachRules(info *types.Info, expr ast.Expr) []ast.Expr {
	for {
		call, ok := ast.Unparen(expr).(*ast.CallExpr)
		if !ok {
			return nil
		}
		function, _ := typeutil.Callee(info, call).(*types.Func)
		if function == nil || function.Pkg() == nil || function.Pkg().Path() != validationRulePath {
			return nil
		}
		if function.Signature().Recv() == nil {
			if function.Name() == "Each" {
				return call.Args
			}

			return nil
		}

		selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return nil
		}
		expr = selector.X
	}
}

// fieldName names the field that &f.Title points to as StorePost.Title.
func fieldName(info *types.Info, pointer ast.Expr) string {
	unary, ok := ast.Unparen(pointer).(*ast.UnaryExpr)
	if !ok {
		return types.ExprString(pointer)
	}
	selector, ok := ast.Unparen(unary.X).(*ast.SelectorExpr)
	if !ok {
		return types.ExprString(unary.X)
	}
	if named := check.NamedType(info.TypeOf(selector.X)); named != nil {
		return named.Obj().Name() + "." + selector.Sel.Name
	}

	return types.ExprString(unary.X)
}

// valueType returns the type of the value a field holds: t, or what it
// points to, or the T of a validation.Sometimes[T], which a PATCH form uses
// for a field the request may leave out.
func valueType(t types.Type) types.Type {
	for {
		switch u := types.Unalias(t).(type) {
		case *types.Pointer:
			t = u.Elem()
		case *types.Named:
			if !check.IsNamed(u, validationPath, "Sometimes") || u.TypeArgs().Len() != 1 {
				return t
			}
			t = u.TypeArgs().At(0)
		default:
			return t
		}
	}
}

// saysWhenEmpty reports whether a field tells an input that was left empty
// from an empty value: a pointer, or a validation.Sometimes of one.
func saysWhenEmpty(t types.Type) bool {
	for {
		switch u := types.Unalias(t).(type) {
		case *types.Pointer:
			return true
		case *types.Named:
			if !check.IsNamed(u, validationPath, "Sometimes") || u.TypeArgs().Len() != 1 {
				return false
			}
			t = u.TypeArgs().At(0)
		default:
			return false
		}
	}
}

func itemType(t types.Type) types.Type {
	switch list := valueType(t).Underlying().(type) {
	case *types.Slice:
		return list.Elem()
	case *types.Array:
		return list.Elem()
	case *types.Map:
		return list.Elem()
	}

	return nil
}

func isText(t types.Type) bool {
	if t == nil {
		return false
	}
	basic, ok := valueType(t).Underlying().(*types.Basic)

	return ok && basic.Info()&types.IsString != 0
}

func isNumber(t types.Type) bool {
	if t == nil {
		return false
	}
	t = valueType(t)
	if check.IsNamed(t, numericPath, "Decimal") || check.IsNamed(t, "math/big", "Int") {
		return true
	}
	basic, ok := t.Underlying().(*types.Basic)

	return ok && basic.Info()&(types.IsInteger|types.IsFloat) != 0
}

// isUnsigned reports whether a field holds an unsigned integer, whose type
// is its minimum.
func isUnsigned(t types.Type) bool {
	basic, ok := valueType(t).Underlying().(*types.Basic)

	return ok && basic.Info()&types.IsUnsigned != 0
}
