package graal

import "able/interpreter-go/pkg/ast"

// Infer an otherwise untyped generic factory result (`m := HashMap.new()`)
// from later method calls and index forms on the local in this lexical block, the way
// inferMemberReceiver infers `HashMap.new().set(k, v)`. Every call must agree
// on one receiver type. This changes only typing; evaluation order and the
// ordinary checks of each call are unchanged.
func (g *gen) methodCallContext(name string, initializer ast.Expression, following []ast.Statement) (valType, bool) {
	if structure, union := g.receiverFactoryOwner(initializer); structure == nil && union == nil {
		return valType{}, false
	}
	previous, hinted := g.hint, g.hinted
	g.hinted = false
	defer func() { g.hint, g.hinted = previous, hinted }()
	var selected valType
	have, conflict := false, false
	note := func(typ valType) bool {
		conflict = have && (!selected.same(typ) || conflictingTypeEvidence(selected, typ))
		if !conflict {
			selected, have = typ, true
		}
		return !conflict
	}
	var visit func(node ast.Node) bool
	visit = func(node ast.Node) bool {
		if conflict {
			return false
		}
		switch value := node.(type) {
		case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression, *ast.RescueExpression:
			return false
		case *ast.BlockExpression:
			for _, child := range value.Body {
				if declaration, ok := child.(*ast.AssignmentExpression); ok && declaration.Operator == ast.AssignmentDeclare && patternNames(declaration.Left, name) {
					return false
				}
			}
		case *ast.ForLoop:
			if patternNames(value.Pattern, name) {
				return false
			}
			// Give the loop variable its element type while probing the body,
			// so `for w in words { m.set(w, 1) }` determines m.
			if loopName, ok := value.Pattern.(*ast.Identifier); ok && value.Body != nil {
				if elem, known := g.forProbeElement(value.Iterable); known {
					ast.Walk(value.Iterable, visit)
					saved := g.overlay
					g.overlay = g.withOverlay(loopName.Name, binding{slot: -1, typ: elem})
					ast.Walk(value.Body, visit)
					g.overlay = saved
					return false
				}
			}
		case *ast.MatchClause:
			if patternNames(value.Pattern, name) {
				return false
			}
		case *ast.FunctionCall:
			member, ok := value.Callee.(*ast.MemberAccessExpression)
			if !ok || member.Safe {
				break
			}
			owner, ok := member.Object.(*ast.Identifier)
			if !ok || owner.Name != name {
				break
			}
			probe := &ast.MemberAccessExpression{Object: initializer, Member: member.Member}
			ast.SetSpan(probe, member.Span())
			typ, err := g.inferMemberReceiver(probe, value)
			delete(g.receiverContexts, probe)
			if err != nil {
				// An argument that depends on the local itself (the word-count
				// shape `m.set(w, (m.get(w) or { 0 }) + 1)`) is probed through
				// the literal that fixes its type. The real call is still
				// compiled and checked against the inferred type.
				call, ok := selfFreeProbeCall(value, name)
				if !ok {
					break
				}
				typ, err = g.inferMemberReceiver(probe, call)
				delete(g.receiverContexts, probe)
				if err != nil {
					break
				}
			}
			return note(typ)
		case *ast.AssignmentExpression:
			if owner, ok := g.indexAssignmentOwner(name, initializer, value); ok {
				return note(owner)
			}
		case *ast.IndexExpression:
			if isIdentifierNamed(value.Object, name) {
				if owner, ok := g.indexUseOwner(initializer, "Index", "get", []ast.Expression{value.Index}); ok {
					return note(owner)
				}
			}
		}
		return true
	}
	for _, statement := range following {
		ast.Walk(statement, visit)
	}
	if conflict || !have {
		return valType{}, false
	}
	return selected, true
}

// forProbeElement is the element type of an array or range iterable, for
// typing a loop variable during methodCallContext's probe.
func (g *gen) forProbeElement(iterable ast.Expression) (valType, bool) {
	typ, err := g.inferType(iterable)
	if err != nil {
		return valType{}, false
	}
	switch typ.kind {
	case kindArray:
		if typ.elem != nil {
			return *typ.elem, true
		}
	case kindStruct:
		return rangeElement(typ)
	}
	return valType{}, false
}

// selfFreeProbeCall copies call, replacing each argument that mentions name
// by the literal its type comes from; ok is false when some such argument has
// none.
func selfFreeProbeCall(call *ast.FunctionCall, name string) (*ast.FunctionCall, bool) {
	copied := *call
	copied.Arguments = append([]ast.Expression(nil), call.Arguments...)
	changed := false
	for i, arg := range copied.Arguments {
		if !patternNames(arg, name) {
			continue
		}
		literal := typeFixingLiteral(arg, name)
		if literal == nil {
			return nil, false
		}
		copied.Arguments[i], changed = literal, true
	}
	return &copied, changed
}

// typeFixingLiteral finds, in an expression that mentions name, a literal that
// determines its type: either operand of arithmetic, or an `or` default.
func typeFixingLiteral(expr ast.Expression, name string) ast.Expression {
	switch e := expr.(type) {
	case *ast.IntegerLiteral, *ast.FloatLiteral, *ast.StringLiteral, *ast.BooleanLiteral, *ast.CharLiteral:
		return e
	case *ast.BinaryExpression:
		switch e.Operator {
		case "+", "-", "*", "/", "//", "%":
			for _, side := range []ast.Expression{e.Right, e.Left} {
				if !patternNames(side, name) {
					if literal := typeFixingLiteral(side, name); literal != nil {
						return literal
					}
				}
			}
			for _, side := range []ast.Expression{e.Left, e.Right} {
				if literal := typeFixingLiteral(side, name); literal != nil {
					return literal
				}
			}
		}
	case *ast.OrElseExpression:
		if e.Handler != nil && len(e.Handler.Body) > 0 {
			if last, ok := e.Handler.Body[len(e.Handler.Body)-1].(ast.Expression); ok {
				return typeFixingLiteral(last, name)
			}
		}
	}
	return nil
}
