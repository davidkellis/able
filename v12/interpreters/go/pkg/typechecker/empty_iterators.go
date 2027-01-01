package typechecker

import (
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

// usesIteratorDriver reports a yield in the literal, or a use of its driver
// that may hold one (`fill(g)`).
func usesIteratorDriver(literal *ast.IteratorLiteral) bool {
	driver := "gen"
	if literal.Binding != nil && literal.Binding.Name != "" {
		driver = literal.Binding.Name
	}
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
