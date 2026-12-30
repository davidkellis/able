package graal

import "able/interpreter-go/pkg/ast"

// A method's result context belongs to the call, not directly to its receiver.
// If the receiver is an unspecialized factory, infer its nominal arguments from
// the method's other arguments, then retry the factory in that concrete context.
func (g *gen) inferMemberReceiverOnce(mem *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, error) {
	if native, known := g.localDynamicReceiver(mem.Object); known {
		return native, nil
	}
	if g.inDynamicRealm() && g.directDynamicResult(mem.Object) {
		return fieldValueType(), nil
	}
	if want, ok := g.receiverContexts[mem]; ok {
		return g.inferReceiverExpected(mem.Object, want)
	}
	leave := g.withoutValueContext()
	typ, original := g.memberObjectType(mem)
	leave()
	if original == nil {
		return g.dynamicMemberReceiver(typ, mem, call)
	}
	name, ok := mem.Member.(*ast.Identifier)
	if !ok {
		return valType{}, original
	}
	var owners []valType
	structure, union := g.receiverFactoryOwner(mem.Object)
	for _, method := range methodTargetsNamed(name.Name) {
		if method.static || method.fn.ID.Name != name.Name || !g.methodSetVisible(method) || len(method.fn.Params) == 0 {
			continue
		}
		if (structure != nil || union != nil) && !method.hasGenericOwner(structure, union) {
			continue
		}
		bound := map[string]valType{}
		sourceParameters := explicitTypeParameters(method.fn.GenericParams)
		if len(call.TypeArguments) != 0 && len(call.TypeArguments) != len(sourceParameters) {
			continue
		}
		valid := true
		for i, argument := range call.TypeArguments {
			value, err := g.typeOf(argument)
			if err != nil {
				valid = false
				break
			}
			bound[sourceParameters[i].Name.Name] = value
		}
		if !valid {
			continue
		}
		parameters := append([]*ast.GenericParameter(nil), method.ownerParams...)
		parameters = append(parameters, method.fn.GenericParams...)
		inferred, err := g.inferMethodTargetArguments(method, 1, parameters, bound, call.Arguments, nil)
		if err != nil {
			continue
		}
		structs, ifaces, leave := method.enter()
		owner, err := resolveTypeEnv(method.target, structs, ifaces, inferred)
		leave()
		if err != nil {
			continue
		}
		duplicate := false
		for _, existing := range owners {
			duplicate = duplicate || existing.same(owner)
		}
		if !duplicate {
			owners = append(owners, owner)
		}
	}
	// Never commit a tentative lambda/factory specialization from an arbitrary
	// candidate. Ordinary callable selection still validates the unique owner.
	if len(owners) != 1 {
		return valType{}, original
	}
	typ, err := g.inferReceiverExpected(mem.Object, owners[0])
	if mem.Safe && err != nil {
		typ, err = g.inferReceiverExpected(mem.Object, outcomeType(kindOption, owners[0]))
	}
	receiver := typ
	if mem.Safe && typ.kind == kindOption && typ.elem != nil {
		receiver = *typ.elem
	}
	if err != nil || !receiver.same(owners[0]) {
		return valType{}, original
	}
	if _, found, err := g.memberCallable(receiver, name.Name, call.Arguments, call.TypeArguments, mem); err != nil || !found {
		return valType{}, original
	}
	if g.receiverContexts == nil {
		g.receiverContexts = map[*ast.MemberAccessExpression]valType{}
	}
	g.receiverContexts[mem] = typ
	return typ, nil
}

func (g *gen) receiverFactoryOwner(expr ast.Expression) (*structTemplate, *unionTemplate) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok {
		return nil, nil
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return nil, nil
	}
	owner, ok := member.Object.(*ast.Identifier)
	if !ok {
		return nil, nil
	}
	if bound, exists := g.lookupBinding(owner.Name); exists && bound.typ.kind != kindDefinition {
		return nil, nil
	}
	if definition, copied := g.definitionFactoryTarget(owner.Name); copied {
		return definition.structure, definition.union
	}
	return factoryNominalOwner(ast.Ty(owner.Name), map[ast.TypeExpression]bool{})
}

func (g *gen) inferReceiverExpected(expr ast.Expression, want valType) (valType, error) {
	saved, hinted := g.hint, g.hinted
	g.hint, g.hinted = want, true
	defer func() { g.hint, g.hinted = saved, hinted }()
	return g.inferHandleType(expr)
}

// inferComparedOperand infers a binary expression's right operand. Under
// `==`/`!=` it is the argument of the left operand's eq (Self), so the left
// type is its expected type when it cannot be inferred alone, as in
// `map == PersistentMap.new()`.
func (g *gen) inferComparedOperand(expr *ast.BinaryExpression, left valType) (valType, error) {
	right, err := g.inferType(expr.Right)
	if err == nil || (expr.Operator != "==" && expr.Operator != "!=") {
		return right, err
	}
	saved, hinted := g.hint, g.hinted
	g.hint, g.hinted = left, true
	defer func() { g.hint, g.hinted = saved, hinted }()
	if hintedType, hintErr := g.inferType(expr.Right); hintErr == nil {
		return hintedType, nil
	}
	return right, err
}

func (g *gen) emitMemberReceiver(mem *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, error) {
	if _, err := g.inferMemberReceiver(mem, call); err != nil {
		return valType{}, err
	}
	saved, hinted := g.hint, g.hinted
	g.hint, g.hinted = g.receiverContexts[mem]
	defer func() { g.hint, g.hinted = saved, hinted }()
	want, err := g.inferMemberReceiver(mem, call)
	if err != nil {
		return valType{}, err
	}
	got, err := g.emitHandle(mem.Object)
	if err != nil {
		return valType{}, err
	}
	if got.kind == kindFuture && want.kind != kindFuture {
		return want, g.joinFuture(want)
	}
	if !got.same(want) {
		err = g.coerce(got, want, mem.Object)
	}
	return want, err
}

// Keep explicit callables on the Result receiver in the ordinary pool. Only
// payload-specific runtime calls request a checked projection of that carrier.
func (g *gen) dynamicMemberReceiver(value valType, mem *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, error) {
	view := g.dynamicOperatorType(value)
	if view.same(value) {
		return value, nil
	}
	if name, ok := mem.Member.(*ast.Identifier); ok {
		if _, found, err := g.memberCallable(value, name.Name, call.Arguments, call.TypeArguments, mem); found || err != nil {
			return value, err
		}
	}
	return view, nil
}

// A method the handle itself does not have is called on the task's value:
// `task.area()` evaluates the Future as any other operand would (§12.3.1).
func (g *gen) evaluatedFutureReceiver(typ valType, mem *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, error) {
	name, named := mem.Member.(*ast.Identifier)
	if typ.kind != kindFuture || !named || mem.Safe || call == nil || futureHandleMethod(name.Name) {
		return typ, nil
	}
	if _, found, err := g.memberCallable(typ, name.Name, call.Arguments, call.TypeArguments, mem); found || err != nil {
		return typ, err
	}
	return typ.futureResult(), nil
}

func futureHandleMethod(name string) bool {
	switch name {
	case "status", "value", "cancel", "is_ready", "register", "commit", "is_default":
		return true
	}
	return false
}

// typeComparedLiteral gives an array or map literal the type of the value it is
// compared with, if it fits or has no type alone (`xs == []`).
func (g *gen) typeComparedLiteral(operand ast.Expression, other valType) {
	var context valType
	empty := false
	switch literal := operand.(type) {
	case *ast.ArrayLiteral:
		array, ok := arrayLiteralContext(other)
		if !ok {
			return
		}
		context, empty = array, len(literal.Elements) == 0
	case *ast.MapLiteral:
		context, empty = g.mapLiteralContext(other), len(literal.Elements) == 0
		if _, ok := g.mapValueArgs(context); !ok {
			return
		}
	default:
		return
	}
	if !empty {
		// `json == ["a"]` compares two values of `Array Json`.
		if typ, err := g.inferReceiverExpected(operand, context); err != nil || !typ.same(context) {
			if _, err := g.inferType(operand); err == nil {
				return
			}
		}
	}
	if g.comparedLiterals == nil {
		g.comparedLiterals = map[ast.Expression]valType{}
	}
	g.comparedLiterals[operand] = context
}

// typeComparedLiterals does so for either operand of a comparison.
func (g *gen) typeComparedLiterals(expr *ast.BinaryExpression) {
	if !isComparison(expr.Operator) {
		return
	}
	operands := [2]ast.Expression{expr.Left, expr.Right}
	for i, operand := range operands {
		switch operand.(type) {
		case *ast.ArrayLiteral, *ast.MapLiteral:
			if other, err := g.inferType(operands[1-i]); err == nil {
				g.typeComparedLiteral(operand, other)
			}
		}
	}
}
