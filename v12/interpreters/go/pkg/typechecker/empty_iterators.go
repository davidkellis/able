package typechecker

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// emptyIterators reports iterators that yield nothing and whose element type
// nothing says.
func (c *Checker) emptyIterators(earlier []Diagnostic) []Diagnostic {
	var diags []Diagnostic
	for node, typ := range c.infer {
		literal, ok := node.(*ast.IteratorLiteral)
		if !ok {
			continue
		}
		if wrong := c.driverArguments(literal); len(wrong) != 0 {
			diags = append(diags, wrong...)
			continue
		}
		iterator, ok := typ.(IteratorType)
		if !ok || !isUnknownType(iterator.Element) || usesIteratorDriver(literal) ||
			slices.ContainsFunc(earlier, func(diag Diagnostic) bool { return diag.Node == node }) {
			continue
		}
		diags = append(diags, Diagnostic{Node: literal, Message: "typechecker: cannot infer the element type of this iterator, which yields nothing; write `Iterator T { ... }`"})
	}
	slices.SortFunc(diags, func(a, b Diagnostic) int {
		at, other := a.Node.Span().Start, b.Node.Span().Start
		if at.Line != other.Line {
			return at.Line - other.Line
		}
		return at.Column - other.Column
	})
	return diags
}

func iteratorDriver(literal *ast.IteratorLiteral) string {
	if literal.Binding != nil && literal.Binding.Name != "" {
		return literal.Binding.Name
	}
	return "gen"
}

// driverArguments reports calls of the driver with a wrong number of arguments:
// `yield` takes one value and `stop` none (spec 6.7).
func (c *Checker) driverArguments(literal *ast.IteratorLiteral) []Diagnostic {
	var diags []Diagnostic
	driver := iteratorDriver(literal)
	for _, stmt := range literal.Body {
		ast.Walk(stmt, func(node ast.Node) bool {
			if nested, ok := node.(*ast.IteratorLiteral); ok && iteratorDriver(nested) == driver {
				return false
			}
			call, ok := node.(*ast.FunctionCall)
			if !ok {
				return true
			}
			member, ok := call.Callee.(*ast.MemberAccessExpression)
			if !ok {
				return true
			}
			object, named := member.Object.(*ast.Identifier)
			method, _ := member.Member.(*ast.Identifier)
			if !named || method == nil || object.Name != driver || !isUnknownType(c.infer[object]) {
				return true
			}
			switch {
			case method.Name == "yield" && len(call.Arguments) != 1:
				diags = append(diags, Diagnostic{Node: call, Message: fmt.Sprintf("typechecker: %s.yield takes one value, got %d", driver, len(call.Arguments))})
			case method.Name == "stop" && len(call.Arguments) != 0:
				diags = append(diags, Diagnostic{Node: call, Message: fmt.Sprintf("typechecker: %s.stop takes no argument, got %d", driver, len(call.Arguments))})
			}
			return true
		})
	}
	return diags
}

// usesIteratorDriver reports a yield in the literal, or a use of its driver
// that may hold one (`fill(g)`).
func usesIteratorDriver(literal *ast.IteratorLiteral) bool {
	driver := iteratorDriver(literal)
	used := false
	for _, stmt := range literal.Body {
		ast.Walk(stmt, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.YieldStatement:
				used = true
			case *ast.MemberAccessExpression:
				if object, ok := n.Object.(*ast.Identifier); ok && object.Name == driver {
					member, _ := n.Member.(*ast.Identifier)
					used = used || member == nil || member.Name != "stop"
					return false
				}
			case *ast.Identifier:
				used = used || n.Name == driver
			}
			return !used
		})
	}
	return used
}
