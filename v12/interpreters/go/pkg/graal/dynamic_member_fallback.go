package graal

import "able/interpreter-go/pkg/ast"

type openMemberCallPlan struct {
	member       *ast.MemberAccessExpression
	call         *ast.FunctionCall
	fallback     ast.Expression
	name         string
	receiver     binding
	scanned      bool
	boundDynamic string
	variants     []*openMemberVariant
	hasFallback  bool
	scoped       bool
	contracts    []string // see openMemberContracts
	imported     bool     // An in-scope dynimport name takes the receiver.
}

// Keep the ordinary statically representable UFCS pool available when an open
// receiver has no stored field. Only the derived fallback bypasses field-first
// planning; argument expressions retain their own ordinary resolution.
func (g *gen) openMemberCall(expr ast.Expression) (*openMemberCallPlan, error) {
	if g.memberFallbacks[expr] {
		return nil, nil
	}
	if plan := g.openMemberCalls[expr]; plan != nil {
		return plan, nil
	}
	var member *ast.MemberAccessExpression
	var call *ast.FunctionCall
	switch node := expr.(type) {
	case *ast.FunctionCall:
		call = node
		member, _ = node.Callee.(*ast.MemberAccessExpression)
	case *ast.MemberAccessExpression:
		member = node
	}
	if member == nil || member.Safe {
		return nil, nil
	}
	if _, native := g.localDynamicReceiver(member.Object); native {
		return nil, nil // Its native receiver plan already owns ordinary lookup.
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok {
		return nil, nil
	}
	callableName := lexicalUFCSName([]ast.Node{member})
	if callableName == "" {
		callableName = freeFunctionName([]ast.Node{member}, name.Name)
	}
	_, imported := g.dynFunctionBinding(ast.ID(callableName))
	// A free callable with no first parameter cannot receive a UFCS receiver.
	// Keep the ordinary method pool available instead of synthesizing a bad call.
	family := functionGroup(g.fns[callableName], g.generics[callableName])
	zeroArity := len(family) != 0
	for _, declaration := range family {
		zeroArity = zeroArity && declaration.fn != nil && len(declaration.fn.Params) == 0
	}
	if zeroArity {
		imported = false
	}

	foreign := false
	if !g.directDynamicResult(member.Object) {
		value, err := g.memberObjectType(member)
		if err != nil {
			return nil, nil
		}
		foreign = g.foreignReceiver(g.dynamicOperatorType(value), name.Name) && !g.declaredMember(value, member, call)
		if !foreign && !g.openFieldReceiver(value) {
			return nil, nil
		}
	}
	plan := &openMemberCallPlan{member: member, call: call,
		name: "$" + g.fresh("open_member_receiver"), receiver: binding{typ: fieldValueType()}}
	access := *member
	access.Object = ast.ID(plan.name)
	plan.fallback = &access
	if g.memberFallbacks == nil {
		g.memberFallbacks = map[ast.Expression]bool{}
	}
	g.memberFallbacks[&access] = true
	if call != nil {
		derived := *call
		derived.Callee = &access
		if imported {
			derived.Callee = ast.ID(callableName)
			derived.Arguments = append([]ast.Expression{ast.ID(plan.name)}, call.Arguments...)
		}
		plan.fallback = &derived
		g.memberFallbacks[&derived] = true
	}
	if imported {
		plan.hasFallback, plan.imported = true, true
		if call == nil {
			plan.boundDynamic = callableName
		}
		if g.openMemberCalls == nil {
			g.openMemberCalls = map[ast.Expression]*openMemberCallPlan{}
		}
		g.openMemberCalls[expr] = plan
		return plan, nil
	}
	leave := g.openMemberCallScope(plan)
	partial, err := g.partialValue(plan.fallback)
	matched := partial != nil
	if err == nil && !matched && call != nil {
		_, matched, err = g.memberCallable(fieldValueType(), name.Name, call.Arguments, call.TypeArguments, &access)
	}
	leave()
	plan.hasFallback = err == nil && matched
	plan.scoped = g.scopedMemberAvailable(plan, name.Name)
	receiverForeign := foreign
	if !receiverForeign { // No type of this program is that of a foreign receiver.
		plan.variants = g.closedMemberVariants(plan, name.Name)
	}
	if !plan.hasFallback {
		plan.contracts = openMemberContracts(g.scopedMemberHome(), name.Name)
	}
	foreign = foreign || len(plan.contracts) != 0
	if err != nil && !plan.scoped && len(plan.variants) == 0 && !foreign {
		return nil, nil
	}
	if err != nil {
		matched = false // The reified receiver must select the scoped pool.
	}
	plan.hasFallback = matched
	if !matched && len(plan.variants) == 0 && !plan.scoped && !foreign {
		return nil, nil
	}
	if (!matched || receiverForeign) && len(plan.variants) == 0 && call != nil {
		g.openLambdaParameters(call.Arguments)
	}
	if g.openMemberCalls == nil {
		g.openMemberCalls = map[ast.Expression]*openMemberCallPlan{}
	}
	g.openMemberCalls[expr] = plan
	return plan, nil
}

func (g *gen) openMemberCallScope(plan *openMemberCallPlan) func() {
	previous := g.overlay
	g.overlay = g.withOverlay(plan.name, plan.receiver)
	return func() { g.overlay = previous }
}

func (g *gen) scanOpenMemberCall(plan *openMemberCallPlan) error {
	if plan.scanned {
		return nil
	}
	if err := g.scanExpr(plan.member.Object); err != nil {
		return err
	}
	plan.receiver = g.allocSlot(fieldValueType())
	plan.scanned = true
	if plan.boundDynamic != "" {
		return g.scanExpr(ast.ID(plan.boundDynamic))
	}
	defer g.openMemberCallScope(plan)()
	if err := g.scanClosedMemberVariants(plan); err != nil {
		return err
	}
	if !plan.hasFallback || plan.scoped {
		if plan.call != nil {
			for _, argument := range plan.call.Arguments {
				if err := g.scanExpr(argument); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return g.scanExpr(plan.fallback)
}

func (g *gen) emitOpenMemberCall(plan *openMemberCallPlan) (valType, error) {
	if !plan.scanned {
		// Code emitted since the scan can make a candidate apply that did not
		// then. Its slots follow the reserved block and every live local.
		g.nextSlot = max(g.totalSlots, g.nextSlot, len(g.a.locals))
		if err := g.scanOpenMemberCall(plan); err != nil {
			return valType{}, err
		}
		g.totalSlots = g.nextSlot
		g.a.growLocals(g.totalSlots)
	}
	value, err := g.emitExpectedRaw(plan.member.Object, fieldValueType())
	if err != nil {
		return valType{}, err
	}
	if err := g.emitSemanticValue(value); err != nil {
		return valType{}, err
	}
	g.captureNativeMemberReceiver(plan.member)
	g.store(plan.receiver.slot, fieldValueType())
	if _, err := g.emitKernelOperation(func() (valType, error) {
		g.load(plan.receiver.slot, fieldValueType())
		g.a.ldcString(plan.member.Member.(*ast.Identifier).Name)
		if plan.call != nil {
			g.a.invoke(0xb8, "able/prog/OpenCalls", "calledField", methodDesc([]valType{fieldValueType(), stringType()}, fieldValueType()), false)
		} else {
			g.a.invoke(0xb6, fieldValueClass, "storedField", "(Ljava/lang/String;)"+fieldValueType().descriptor(), true)
		}
		return fieldValueType(), nil
	}); err != nil {
		return valType{}, err
	}
	present, done := g.fresh("open_member_field"), g.fresh("open_member_done")
	locals := append([]vinfo(nil), g.a.locals...)
	g.a.dup()
	g.a.ifNonNull(present)
	g.a.popCat1()
	prefix := append([]vinfo(nil), g.a.stack...)
	produced, err := g.emitClosedMemberVariants(plan, done)
	if err != nil {
		return valType{}, err
	}
	if (plan.scoped || plan.hasFallback || len(plan.contracts) != 0) && plan.boundDynamic == "" && !plan.imported {
		if err := g.emitForeignMember(plan, present); err != nil {
			return valType{}, err
		}
	}
	leave := g.openMemberCallScope(plan)
	if plan.scoped {
		value, err = g.emitScopedMemberCall(plan)
	} else if plan.boundDynamic != "" {
		value, err = g.emitBoundDynamicMember(plan)
	} else if !plan.hasFallback {
		g.load(plan.receiver.slot, fieldValueType())
		if plan.call != nil {
			g.calledMember = plan.member
		}
		value, err = g.emitOpenFieldRead(plan.member, fieldValueType())
		if err == nil && plan.call != nil {
			value, err = g.emitOpenCallableArguments(plan.call)
		}
	} else {
		value, err = g.emitExpr(plan.fallback)
	}
	leave()
	if err != nil && err != transferredOperand {
		return valType{}, err
	}
	if err == nil {
		if err := g.emitSemanticValue(value); err != nil {
			return valType{}, err
		}
		g.a.gotoLabel(done)
		produced = true
	}
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.setStack(append(prefix, fieldValueType().vinfo()))
	g.a.label(present)
	err = nil
	if plan.call != nil {
		_, err = g.emitOpenCallableArguments(plan.call)
	}
	if err != nil && err != transferredOperand {
		return valType{}, err
	}
	if err == nil {
		g.a.gotoLabel(done)
		produced = true
	}
	g.a.locals = locals
	if !produced {
		g.a.setStack(prefix)
		return valType{}, transferredOperand
	}
	g.a.setStack(append(prefix, fieldValueType().vinfo()))
	g.a.label(done)
	return dynamicValueType(), nil
}
