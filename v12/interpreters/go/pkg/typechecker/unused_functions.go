package typechecker

import (
	"fmt"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// A function that a statement makes or names, and that nothing uses, does
// nothing: most often an argument or the call itself is missing (spec 7.5). It
// is a warning, since the program means something.

// noteUnusedFunction notes expr, whose value nothing uses, where it gives a
// function without a call having run.
func (c *Checker) noteUnusedFunction(expr ast.Expression, typ Type) {
	if c.unusedFunctions == nil {
		return
	}
	delete(c.unusedFunctions, expr) // an earlier check may have known less
	if message := c.unusedFunctionMessage(expr, typ); message != "" {
		c.unusedFunctions[expr] = message
	}
}

func (c *Checker) unusedFunctionMessage(expr ast.Expression, typ Type) string {
	text := ast.ExpressionLabel(expr)
	makes := text + " makes a function, and nothing uses it"
	fn, function := typ.(FunctionType)
	switch e := expr.(type) {
	case *ast.LambdaExpression:
		return "this is a function, and nothing uses it: a block that runs here is `do { ... }`"
	case *ast.Identifier, *ast.MemberAccessExpression, *ast.ImplicitMemberExpression:
		if !namesFunction(typ) {
			return ""
		}
		call := "(...)"
		if function && len(fn.Params) == 0 {
			call = "()"
		}
		return fmt.Sprintf("%s is a function, and nothing uses it: `%s%s` calls it", text, text, call)
	case *ast.FunctionCall:
		if function {
			if missing := c.missingArguments(e, fn); missing != "" {
				return fmt.Sprintf("%s makes a function that still needs %s, and nothing uses it", text, missing)
			}
		}
	}
	if function && placeholderOutsideKeys(expr) {
		return makes
	}
	return ""
}

// placeholderOutsideKeys reports a placeholder that is not in the key of an
// index: such a key may be the function itself, `table[@ * 2]`, where the index
// takes a function, also where the checker doesn't know the indexed type.
func placeholderOutsideKeys(expr ast.Expression) bool {
	found := false
	ast.Walk(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.LambdaExpression:
			return false
		case *ast.PlaceholderExpression:
			found = true
		case *ast.IndexExpression:
			found = found || placeholderOutsideKeys(n.Object)
			return false
		}
		return !found
	})
	return found
}

// namesFunction reports the type of a declared function or method; a variable
// that holds a function is a value like any other.
func namesFunction(typ Type) bool {
	switch t := typ.(type) {
	case FunctionOverloadType:
		return true
	case FunctionType:
		return t.Definition != nil || t.external != nil
	}
	return false
}

// missingArguments lists the parameters that a partial call leaves, or nothing
// for a complete call, whose result is a function.
func (c *Checker) missingArguments(call *ast.FunctionCall, result FunctionType) string {
	callee, _ := c.infer.get(call.Callee)
	var params []Type
	var definition *ast.FunctionDefinition
	switch t := callee.(type) {
	case FunctionType:
		params, definition = t.Params, t.Definition
	case FunctionOverloadType:
		definition = c.callableSelections[call]
		for _, overload := range t.Overloads {
			if overload.Definition == definition && definition != nil {
				params = overload.Params
			}
		}
	}
	missing := len(params) - len(call.Arguments)
	if missing <= 0 || missing != len(result.Params) || missing == 1 && hasOptionalLastParam(params) {
		return ""
	}
	var names []string
	if definition != nil && len(definition.Params) >= missing {
		for _, param := range definition.Params[len(definition.Params)-missing:] {
			if name, ok := param.Name.(*ast.Identifier); ok {
				names = append(names, "`"+name.Name+"`")
			}
		}
	}
	switch {
	case missing == 1 && len(names) == 1:
		return names[0]
	case missing == 1:
		return "an argument"
	case len(names) != missing:
		return fmt.Sprintf("%d arguments", missing)
	}
	return strings.Join(names[:missing-1], ", ") + " and " + names[missing-1]
}

// unusedFunctionWarnings leaves out the places that have an error already.
func (c *Checker) unusedFunctionWarnings(errors []Diagnostic) []Diagnostic {
	failed := map[ast.Node]bool{}
	for _, diag := range errors {
		failed[diag.Node] = true
	}
	var diags []Diagnostic
	for expr, message := range c.unusedFunctions {
		if failed[expr] {
			continue
		}
		diags = append(diags, Diagnostic{Severity: SeverityWarning, Message: "typechecker: " + message, Node: expr})
	}
	slices.SortFunc(diags, func(a, b Diagnostic) int {
		x, y := a.Node.Span().Start, b.Node.Span().Start
		if x.Line != y.Line {
			return x.Line - y.Line
		}
		return x.Column - y.Column
	})
	return diags
}
