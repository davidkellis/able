package graal

import "able/interpreter-go/pkg/ast"

type privateArrayReserve struct {
	owner              *fnSig
	array              binding
	wrapper, value     binding
	backingSlot, size  int
	reserved, capacity int
	bound              binding
	call               *ast.FunctionCall
	member             *ast.MemberAccessExpression
	candidate          *callableCandidate
	active             bool
	remainders         []*loopRemainder
}

type privateArrayReserveState struct {
	loops map[*ast.WhileLoop]*privateArrayReserve
	calls map[*ast.FunctionCall]*privateArrayReserve
}

// The complete prefix is closed: literals/native scalar expressions and fresh
// empty arrays only. No call, closure, alias or dynamic scope can publish this
// array before the phase. Later uses/captures occur after materialization.
func (g *gen) planPrivateArrayReserves() {
	g.arrayReserves = nil
	if g.fn == nil || g.fn.fn == nil || g.fn.fn.Body == nil || len(g.fn.captureNames) != 0 || len(g.fn.polyCaptures) != 0 || g.fn.importedProducer != nil || g.fn.home != nil && g.fn.home.dynamicSource {
		return
	}
	body := g.fn.fn.Body.Body
	for index, statement := range body {
		loop, ok := statement.(*ast.WhileLoop)
		if !ok || loop.Body == nil || len(loop.Body.Body) != 2 || g.nextSlot > 160 {
			continue
		}
		condition, ok := loop.Condition.(*ast.BinaryExpression)
		if !ok || condition.Operator != "<" {
			continue
		}
		counter, left := condition.Left.(*ast.Identifier)
		bound, right := condition.Right.(*ast.Identifier)
		if !left || !right || !g.phaseIntegerBinding(counter.Name) || !g.phaseIntegerBinding(bound.Name) {
			continue
		}
		call, ok := loop.Body.Body[0].(*ast.FunctionCall)
		if !ok || len(call.Arguments) != 1 || len(call.TypeArguments) != 0 {
			continue
		}
		member, ok := call.Callee.(*ast.MemberAccessExpression)
		if !ok || member.Safe {
			continue
		}
		receiver, plain := member.Object.(*ast.Identifier)
		name, named := member.Member.(*ast.Identifier)
		if !plain || !named || name.Name != "push" {
			continue
		}
		array, local := g.lookupBinding(receiver.Name)
		if !local || array.slot < g.paramSlots || array.typ.kind != kindArray || array.typ.elem == nil || !phaseScalar(*array.typ.elem) {
			continue
		}
		defined, private := g.privateArrayPrefix(body[:index], receiver.Name)
		if !private || !defined[counter.Name] || !defined[bound.Name] || !phaseZeroCounter(body[:index], counter.Name) || !singlePhaseBindingWrite(g.fn.fn.Body, receiver.Name) {
			continue
		}
		if !g.phaseScalarExpression(call.Arguments[0]) || !phaseDefinedExpression(call.Arguments[0], defined) || !phaseUnitStep(loop.Body.Body[1], counter.Name) {
			continue
		}
		// Only the actual native kernel operation may be replaced. Source
		// overrides, UFCS functions and ambiguous/foreign candidates retain calls.
		candidate, valid := g.phaseKernelPush(array.typ, member, call)
		if !valid {
			continue
		}
		if g.arrayReserves == nil {
			g.arrayReserves = &privateArrayReserveState{loops: map[*ast.WhileLoop]*privateArrayReserve{}, calls: map[*ast.FunctionCall]*privateArrayReserve{}}
		}
		plan := &privateArrayReserve{owner: g.fn, array: array, wrapper: g.allocSlot(array.typ), value: g.allocSlot(*array.typ.elem), call: call, member: member, candidate: candidate}
		plan.backingSlot, plan.size = g.nextSlot, g.nextSlot+1
		plan.reserved, plan.capacity = g.nextSlot+2, g.nextSlot+3
		plan.bound, _ = g.lookupBinding(bound.Name)
		g.nextSlot += 4
		plan.remainders = g.planLoopRemainders(loop, counter.Name, call.Arguments[0])
		g.arrayReserves.loops[loop], g.arrayReserves.calls[call] = plan, plan
	}
}

func phaseScalar(typ valType) bool {
	switch typ.kind {
	case kindLong, kindFloat, kindDouble, kindBool:
		return true
	}
	return false
}

func (g *gen) phaseIntegerBinding(name string) bool {
	value, found := g.lookupBinding(name)
	return found && value.slot >= 0 && value.typ.kind == kindLong && !value.typ.character && g.undefinedSlots[value.slot] == "" && g.fn.undefinedCaptures[name] == ""
}

func (g *gen) phaseScalarExpression(expr ast.Expression) bool {
	safe := true
	ast.Walk(expr, func(node ast.Node) bool {
		if _, annotation := node.(ast.TypeExpression); annotation {
			return false
		}
		switch value := node.(type) {
		case *ast.IntegerLiteral, *ast.FloatLiteral, *ast.BooleanLiteral, *ast.CharLiteral:
		case *ast.Identifier:
			bound, found := g.lookupBinding(value.Name)
			if !found || bound.slot < 0 || !phaseScalar(bound.typ) || g.undefinedSlots[bound.slot] != "" || g.fn.undefinedCaptures[value.Name] != "" {
				safe = false
			}
		case *ast.BinaryExpression, *ast.UnaryExpression, *ast.TypeCastExpression:
			typ, err := g.inferType(node.(ast.Expression))
			if err != nil || !phaseScalar(typ) {
				safe = false
			}
		default:
			safe = false
		}
		return safe
	})
	return safe
}

func (g *gen) privateArrayPrefix(prefix []ast.Statement, name string) (map[string]bool, bool) {
	fresh := false
	defined := map[string]bool{}
	for id, bound := range g.bindings {
		if bound.slot >= 0 && bound.slot < g.paramSlots {
			defined[id] = true
		}
	}
	for _, statement := range prefix {
		assignment, ok := statement.(*ast.AssignmentExpression)
		if !ok || assignment.Operator != ast.AssignmentDeclare {
			return nil, false
		}
		id := scalarDeclaredName(assignment.Left)
		if id == nil || defined[id.Name] {
			return nil, false
		}
		bound, exists := g.lookupBinding(id.Name)
		if !exists || bound.slot < g.paramSlots {
			return nil, false
		}
		if literal, array := assignment.Right.(*ast.ArrayLiteral); array {
			if len(literal.Elements) != 0 || bound.typ.kind != kindArray {
				return nil, false
			}
			fresh = fresh || id.Name == name
		} else if id.Name == name || !phaseScalar(bound.typ) || !g.phaseScalarExpression(assignment.Right) || !phaseDefinedExpression(assignment.Right, defined) {
			return nil, false
		}
		defined[id.Name] = true
	}
	return defined, fresh
}

func phaseDefinedExpression(expression ast.Expression, defined map[string]bool) bool {
	valid := true
	ast.Walk(expression, func(node ast.Node) bool {
		if _, annotation := node.(ast.TypeExpression); annotation {
			return false
		}
		if id, identifier := node.(*ast.Identifier); identifier && !defined[id.Name] {
			valid = false
		}
		return valid
	})
	return valid
}

func singlePhaseBindingWrite(body *ast.BlockExpression, name string) bool {
	writes := 0
	ast.Walk(body, func(node ast.Node) bool {
		if assignment, ok := node.(*ast.AssignmentExpression); ok {
			if id := scalarDeclaredName(assignment.Left); id != nil && id.Name == name {
				writes++
			}
		}
		return true
	})
	return writes == 1
}

func phaseUnitStep(statement ast.Statement, name string) bool {
	left, binary, right := linearAssignmentBinary(statement)
	if left == nil || left.Name != name || binary.Operator != "+" {
		return false
	}
	value := integerLiteralValue(right)
	return value != nil && value.IsInt64() && value.Int64() == 1
}

func (g *gen) phaseKernelPush(array valType, member *ast.MemberAccessExpression, call *ast.FunctionCall) (*callableCandidate, bool) {
	candidate, found, err := g.memberCallable(array, "push", call.Arguments, nil, member)
	if err != nil {
		return nil, false
	}
	if !found {
		return nil, true // The language/kernel fallback, after the source pool.
	}
	if candidate.sig == nil || !candidate.sig.kernelDelegate || len(candidate.params) != 2 || !candidate.params[0].same(array) || !candidate.params[1].same(*array.elem) || candidate.ret.kind != kindVoid && candidate.ret.kind != kindUnit {
		return nil, false
	}
	return candidate, true
}

// A zero start and a unit positive step make the positive bound the exact
// append count. No intervening prefix statement can mutate the counter.
func phaseZeroCounter(prefix []ast.Statement, name string) bool {
	for _, statement := range prefix {
		assignment, ok := statement.(*ast.AssignmentExpression)
		if !ok {
			return false
		}
		id := scalarDeclaredName(assignment.Left)
		if id == nil || id.Name != name {
			continue
		}
		value := integerLiteralValue(assignment.Right)
		return value != nil && value.Sign() == 0
	}
	return false
}
