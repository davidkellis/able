package graal

import "able/interpreter-go/pkg/ast"

// Declared result/field contexts can supply a missing local initializer type.
// Resolved local types remain authoritative; retry only stalled inference.
func (g *gen) noteReturnedBindingContexts(body *ast.BlockExpression) {
	g.returnedBindings = map[string]valType{}
	conflicting := map[string]bool{}
	var result func(ast.Expression, valType)
	resultBlock := func(block *ast.BlockExpression, want valType) {
		if block != nil && len(block.Body) > 0 {
			if expression, ok := block.Body[len(block.Body)-1].(ast.Expression); ok {
				result(expression, want)
			}
		}
	}
	result = func(expression ast.Expression, want valType) {
		switch value := expression.(type) {
		case *ast.Identifier:
			if prior, exists := g.returnedBindings[value.Name]; exists && !prior.same(want) {
				delete(g.returnedBindings, value.Name)
				conflicting[value.Name] = true
			}
			if !conflicting[value.Name] {
				g.returnedBindings[value.Name] = want
			}
		case *ast.StructLiteral:
			previous, hinted := g.hint, g.hinted
			g.hint, g.hinted = want, true
			layout, typ := g.returnedStructContext(value, want)
			var err error
			if layout == nil {
				layout, err = g.structLayoutOf(value)
				if layout != nil {
					typ = g.structLiteralType(value, layout)
				}
			}
			g.hint, g.hinted = previous, hinted
			if err != nil || layout == nil {
				return
			}
			layout, err = g.valueStructLayout(typ, layout)
			if err != nil {
				return
			}
			for i, field := range value.Fields {
				for j, declaration := range layout.fields {
					if layout.positional && i == j || !layout.positional && field != nil && field.Name != nil && field.Name.Name == declaration.name {
						result(literalFieldValue(field), declaration.typ)
						break
					}
				}
			}
		case *ast.BlockExpression:
			resultBlock(value, want)
		case *ast.IfExpression:
			resultBlock(value.IfBody, want)
			for _, clause := range value.ElseIfClauses {
				resultBlock(clause.Body, want)
			}
			resultBlock(value.ElseBody, want)
		case *ast.MatchExpression:
			for _, clause := range value.Clauses {
				result(clause.Body, want)
			}
		case *ast.EnsureExpression:
			result(value.TryExpression, want)
		case *ast.RescueExpression:
			result(value.MonitoredExpression, want)
			for _, clause := range value.Clauses {
				result(clause.Body, want)
			}
		}
	}
	if g.fn.ret.kind != kindVoid {
		resultBlock(body, g.fn.ret)
	}
	aliases := map[string]string{}
	ast.Walk(body, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.IteratorLiteral:
			return false
		case *ast.ReturnStatement:
			if g.fn.ret.kind != kindVoid {
				result(value.Argument, g.fn.ret)
			}
		case *ast.FunctionCall:
			for i, parameter := range g.declaredArgumentContexts(value) {
				if i < len(value.Arguments) && parameter.kind != kindUnit && parameter.kind != kindVoid {
					result(value.Arguments[i], parameter)
				}
			}
		case *ast.AssignmentExpression:
			if member, ok := value.Left.(*ast.MemberAccessExpression); ok && value.Operator == ast.AssignmentAssign {
				owner, err := g.inferType(member.Object)
				if err == nil && owner.kind == kindStruct {
					if layout := g.layoutByClass(owner.class); layout != nil {
						if field, err := g.memberValueField(owner, layout, member.Member); err == nil {
							result(value.Right, field.typ)
						}
					}
				}
			}
			if value.Operator == ast.AssignmentDeclare {
				left, leftOK := value.Left.(*ast.Identifier)
				right, rightOK := value.Right.(*ast.Identifier)
				if leftOK && rightOK {
					aliases[left.Name] = right.Name
				}
			}
		}
		return true
	})
	for changed := true; changed; {
		changed = false
		for alias, original := range aliases {
			if _, known := g.returnedBindings[original]; !known && !conflicting[original] {
				if context, returned := g.returnedBindings[alias]; returned {
					g.returnedBindings[original] = context
					changed = true
				}
			}
		}
	}
}

// Only an unambiguous declared signature can constrain a stalled initializer.
// Overload selection and generic inference still run normally at the call site.
func (g *gen) declaredArgumentContexts(call *ast.FunctionCall) []valType {
	var group []*fnSig
	switch callee := call.Callee.(type) {
	case *ast.Identifier:
		if bound, exists := g.lookupBinding(callee.Name); exists {
			if bound.typ.kind == kindFunc {
				return functionShape(bound.typ).params
			}
			return nil
		}
		group = functionGroup(g.fns[callee.Name], g.generics[callee.Name])
	case *ast.MemberAccessExpression:
		owner, named := callee.Object.(*ast.Identifier)
		member, method := callee.Member.(*ast.Identifier)
		if !named || !method || callee.Safe {
			return nil
		}
		if _, exists := g.lookupBinding(owner.Name); exists {
			return nil
		}
		if pkg := g.aliases[owner.Name]; pkg != nil {
			group = functionGroup(pkg.fnByName[member.Name], pkg.generics[member.Name])
		}
	}
	if len(group) != 1 || group[0].generic || len(group[0].typeParams) != 0 {
		return nil
	}
	return group[0].params
}

// A known result alternative supplies field contexts before local initializers
// resolve. Constructor arguments are still checked by ordinary inference/emission.
func (g *gen) returnedStructContext(literal *ast.StructLiteral, want valType) (*structLayout, valType) {
	var found *structLayout
	var selected valType
	for _, variant := range patternAlternatives(want) {
		if variant.kind != kindStruct {
			continue
		}
		layout := g.layoutByClass(variant.class)
		if layout == nil {
			continue
		}
		if literal.StructType != nil && !g.patternNominalMatches(literal.StructType.Name, layout) {
			continue
		}
		if found != nil && found.className != layout.className {
			return nil, valType{}
		}
		found, selected = layout, variant
	}
	return found, selected
}
