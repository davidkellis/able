package graal

import "able/interpreter-go/pkg/ast"

// A placeholder in an array, struct or interpolated-string literal makes the
// enclosing expression the lambda (`[@, 1]` is `{ x => [x, 1] }`, spec 7.6.3),
// unless the element or field itself expects a function (literalPartContexts).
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

// literalPartContexts is the type each of placeholderLiteralParts expects: an
// array's element type from its context, a struct field's declared type.
func (g *gen) literalPartContexts(expr ast.Expression, context valType) []valType {
	switch n := expr.(type) {
	case *ast.ArrayLiteral:
		for (context.kind == kindOption || context.kind == kindResult) && context.elem != nil {
			context = *context.elem
		}
		if context.kind != kindArray || context.elem == nil {
			return nil
		}
		contexts := make([]valType, len(n.Elements))
		for i := range contexts {
			contexts[i] = *context.elem
		}
		return contexts
	case *ast.StructLiteral:
		if n.StructType == nil {
			return nil
		}
		var contexts []valType
		template, layout := structTemplates[n.StructType.Name], g.namedStruct(n.StructType.Name)
		if template != nil && context.kind == kindStruct {
			if applied := g.layoutByClass(context.class); applied != nil && applied.name == template.name {
				template, layout = nil, applied
			}
		}
		for i, field := range n.Fields {
			var want valType
			switch {
			case field == nil:
				continue
			case template != nil:
				want = templateFieldContext(template, field.Name, i)
			case layout != nil:
				for at, declared := range layout.fields {
					if field.Name != nil && declared.name == field.Name.Name || field.Name == nil && at == i {
						want = declared.typ
					}
				}
			}
			contexts = append(contexts, want)
		}
		return contexts
	}
	return nil
}

// templateFieldContext knows only whether a generic struct's field is a function.
func templateFieldContext(template *structTemplate, name *ast.Identifier, index int) valType {
	for at, field := range template.fields {
		if name != nil && field.name != name.Name || name == nil && at != index {
			continue
		}
		if _, function := field.typ.(*ast.FunctionTypeExpression); function {
			return valType{kind: kindFunc}
		}
	}
	return valType{}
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
