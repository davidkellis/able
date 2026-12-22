package graal

import "able/interpreter-go/pkg/ast"

// Array, struct and interpolated-string literals do not expect a function,
// so a placeholder inside one makes the enclosing expression the lambda
// (`[@, 1]` is `{ x => [x, 1] }`, spec 7.6.3), as in the Go runtimes.
func placeholderLiteralParts(expr ast.Expression) ([]ast.Expression, bool) {
	switch n := expr.(type) {
	case *ast.ArrayLiteral:
		return n.Elements, true
	case *ast.StringInterpolation:
		return n.Parts, true
	case *ast.StructLiteral:
		parts := make([]ast.Expression, 0, len(n.Fields)+len(n.FunctionalUpdateSources))
		for _, field := range n.Fields {
			if field != nil {
				parts = append(parts, field.Value)
			}
		}
		return append(parts, n.FunctionalUpdateSources...), true
	}
	return nil, false
}

func rewritePlaceholderLiteral(expr ast.Expression, prefix string) (ast.Expression, bool) {
	rewrite := func(parts []ast.Expression) []ast.Expression {
		out := make([]ast.Expression, len(parts))
		for i, part := range parts {
			out[i] = rewriteNamedPlaceholder(part, prefix)
		}
		return out
	}
	switch n := expr.(type) {
	case *ast.ArrayLiteral:
		copy := *n
		copy.Elements = rewrite(n.Elements)
		return &copy, true
	case *ast.StringInterpolation:
		copy := *n
		copy.Parts = rewrite(n.Parts)
		return &copy, true
	case *ast.StructLiteral:
		copy := *n
		copy.Fields = make([]*ast.StructFieldInitializer, len(n.Fields))
		for i, field := range n.Fields {
			if field == nil {
				continue
			}
			rewritten := *field
			rewritten.Value = rewriteNamedPlaceholder(field.Value, prefix)
			copy.Fields[i] = &rewritten
		}
		copy.FunctionalUpdateSources = rewrite(n.FunctionalUpdateSources)
		return &copy, true
	}
	return nil, false
}

// A call whose only placeholders are in its callee keeps the callee as the
// lambda (`(@ > 2)(x)`), unless the callee is a member chain on a
// placeholder receiver (`@.len_bytes()`), which makes the call the lambda.
func placeholderCalleeOnly(call *ast.FunctionCall) bool {
	if ast.PlaceholderReceiver(call.Callee) || !containsPlaceholder(call.Callee) {
		return false
	}
	for _, arg := range call.Arguments {
		if containsPlaceholder(arg) {
			return false
		}
	}
	return true
}

func comparison(op string) bool {
	switch op {
	case "==", "!=", "<", "<=", ">", ">=":
		return true
	}
	return false
}

// constrainPlaceholderOperands types the operands of a binary placeholder
// expression. A bare placeholder takes the type of the other operand when that
// operand holds no placeholder and is not an untyped integer; otherwise the
// body does not determine the operand types and the lambda stays generic, as
// `{ x => x + 1 }` does.
func (g *gen) constrainPlaceholderOperands(n *ast.BinaryExpression, types []valType) (valType, error) {
	if n.Operator == "&&" || n.Operator == "||" {
		for _, side := range []ast.Expression{n.Left, n.Right} {
			if _, err := g.constrainPlaceholder(side, boolType(), types); err != nil {
				return valType{}, err
			}
		}
		return boolType(), nil
	}
	if !arithmetic(n.Operator) && !comparison(n.Operator) {
		return valType{}, g.fail(n, "this placeholder expression is not lowered yet")
	}
	var want valType
	open, known := n.Left, n.Right
	if !containsPlaceholder(open) {
		open, known = known, open
	}
	if !containsPlaceholder(known) && !untypedInteger(known) {
		typ, err := g.inferType(known)
		if err != nil {
			return valType{}, err
		}
		want = typ
		if _, bare := open.(*ast.PlaceholderExpression); !bare {
			// The placeholder side decides its own type, e.g. `@.len() > n`.
			got, err := g.constrainPlaceholder(open, valType{}, types)
			if err != nil {
				return valType{}, err
			}
			if comparison(n.Operator) {
				return boolType(), nil
			}
			return got, nil
		}
	}
	if want.kind == 0 {
		return valType{}, g.fail(n, "cannot infer the operand types of this placeholder expression")
	}
	for _, side := range []ast.Expression{n.Left, n.Right} {
		if containsPlaceholder(side) {
			if _, err := g.constrainPlaceholder(side, want, types); err != nil {
				return valType{}, err
			}
		}
	}
	if comparison(n.Operator) {
		return boolType(), nil
	}
	return want, nil
}

func placeholderTypesOpen(types []valType) bool {
	for _, typ := range types {
		if typ.kind == 0 {
			return true
		}
	}
	return false
}
