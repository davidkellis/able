package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

type safeMemberCallPlan struct {
	member   *ast.MemberAccessExpression
	expr     ast.Expression
	name     string
	source   valType
	receiver binding
	optional bool
	open     bool
	scanned  bool
}

// evaluatedSafeMemberCall is safeMemberCall for a call that is evaluated where it
// stands: `p?.f(@)` is a function whose body is the call.
func (g *gen) evaluatedSafeMemberCall(expr ast.Expression) (*safeMemberCallPlan, error) {
	if call, ok := expr.(*ast.FunctionCall); ok && containsPlaceholder(call) {
		return nil, nil
	}
	return g.safeMemberCall(expr)
}

// nilSafeReceiver is the receiver of a `?.` whose static type is nil, which is
// then its result: a parameter without a type, given nil by the caller of
// runtime-defined code.
func (g *gen) nilSafeReceiver(expr ast.Expression) ast.Expression {
	if !g.inDynamicRealm() {
		return nil
	}
	member, ok := expr.(*ast.MemberAccessExpression)
	if call, called := expr.(*ast.FunctionCall); called && !containsPlaceholder(call) {
		member, ok = call.Callee.(*ast.MemberAccessExpression)
	}
	if !ok || !member.Safe {
		return nil
	}
	if typ, err := g.inferType(member.Object); err != nil || typ.kind != kindNil {
		return nil
	}
	return member.Object
}

// Reuse ordinary call and bound-member planning after the nil check. The same
// derived expression owns inference, contextual arguments, captures and invocation.
func (g *gen) safeMemberCall(expr ast.Expression) (*safeMemberCallPlan, error) {
	var member *ast.MemberAccessExpression
	switch node := expr.(type) {
	case *ast.FunctionCall:
		member, _ = node.Callee.(*ast.MemberAccessExpression)
	case *ast.MemberAccessExpression:
		member = node
	}
	if member == nil || !member.Safe {
		return nil, nil
	}
	if plan := g.safeMemberCalls[expr]; plan != nil {
		return plan, nil
	}
	leave := g.safeMemberReceiverScope(member)
	source, err := g.inferType(member.Object)
	if g.inDynamicRealm() && g.directDynamicResult(member.Object) {
		source, err = fieldValueType(), nil
	}
	leave()
	if err != nil {
		if call, ok := expr.(*ast.FunctionCall); ok {
			source, err = g.inferMemberReceiver(member, call)
		}
	}
	if err != nil {
		return nil, err
	}
	receiver := source
	optional := source.kind == kindOption && source.elem != nil
	if optional {
		receiver = *source.elem
	}
	open := g.openFieldReceiver(source)
	if open {
		receiver = dynamicValueType()
	}
	if g.safeMemberCalls == nil {
		g.safeMemberCalls = map[ast.Expression]*safeMemberCallPlan{}
	}
	name := fmt.Sprintf("$safe_member_receiver_%d", len(g.safeMemberCalls))
	access := *member
	access.Object, access.Safe = ast.ID(name), false
	plan := &safeMemberCallPlan{member: member, expr: &access, name: name, source: source,
		receiver: binding{typ: receiver}, optional: optional, open: open}
	if call, ok := expr.(*ast.FunctionCall); ok {
		if open && len(call.Using) != 0 {
			return nil, g.fail(call.Using[0], "using requires a statically selected method")
		}
		derived := *call
		derived.Callee = &access
		plan.expr = &derived
	} else {
		leave := g.safeMemberCallScope(plan)
		dynamic, err := g.openMemberCall(&access)
		var bound *partialPlan
		if err == nil && (dynamic == nil || dynamic.boundDynamic == "") {
			bound, err = g.partialValue(&access)
		}
		leave()
		if err != nil || bound == nil && (dynamic == nil || dynamic.boundDynamic == "") {
			return nil, err // Ordinary fields retain their existing access lowering.
		}
	}
	g.safeMemberCalls[expr] = plan
	return plan, nil
}

func (g *gen) safeMemberCallScope(plan *safeMemberCallPlan) func() {
	overlay, hint, hinted := g.overlay, g.hint, g.hinted
	g.overlay = g.withOverlay(plan.name, plan.receiver)
	if g.hinted && g.hint.kind == kindOption && g.hint.elem != nil {
		g.hint = *g.hint.elem
	}
	return func() { g.overlay, g.hint, g.hinted = overlay, hint, hinted }
}

func (g *gen) safeMemberReceiverScope(member *ast.MemberAccessExpression) func() {
	leave := g.withoutValueContext()
	if want, ok := g.receiverContexts[member]; ok {
		g.hint, g.hinted = want, true
	}
	return leave
}

func (g *gen) safeMemberCallType(plan *safeMemberCallPlan) (valType, error) {
	defer g.safeMemberCallScope(plan)()
	typ, err := g.inferType(plan.expr)
	if err != nil {
		return typ, err
	}
	if plan.open {
		return dynamicValueType(), nil
	}
	if typ.kind == kindNever {
		if plan.optional {
			return nilType(), nil
		}
		return typ, nil
	}
	if typ.kind == kindOption {
		return typ, nil
	}
	return outcomeType(kindOption, typ), nil
}

func (g *gen) scanSafeMemberCall(plan *safeMemberCallPlan) error {
	if plan.scanned {
		return nil
	}
	leave := g.safeMemberReceiverScope(plan.member)
	err := g.scanExpr(plan.member.Object)
	leave()
	if err != nil {
		return err
	}
	plan.receiver = g.allocSlot(plan.receiver.typ)
	plan.scanned = true
	defer g.safeMemberCallScope(plan)()
	return g.scanExpr(plan.expr)
}

func (g *gen) emitSafeMemberCall(plan *safeMemberCallPlan) (valType, error) {
	if err := g.scanSafeMemberCall(plan); err != nil {
		return valType{}, err
	}
	if plan.open {
		return g.emitOpenSafeMemberCall(plan)
	}
	result, err := g.safeMemberCallType(plan)
	if err != nil {
		return valType{}, err
	}
	prefix := append([]vinfo(nil), g.a.stack...)
	leave := g.safeMemberReceiverScope(plan.member)
	got, err := g.emitExpr(plan.member.Object)
	leave()
	if err != nil {
		return valType{}, err
	}
	if err := g.coerce(got, plan.source, plan.member.Object); err != nil {
		return valType{}, err
	}
	done := ""
	var joinLocals []vinfo
	if plan.optional {
		saved := g.allocDynamicCallStage(plan.source)
		g.store(saved.slot, plan.source)
		joinLocals = append([]vinfo(nil), g.a.locals...)
		present := g.fresh("safe_member_present")
		done = g.fresh("safe_member_done")
		g.load(saved.slot, plan.source)
		g.a.getfield(outcomeClass, "ok", "Z")
		g.a.ifBranch(0x9a, present)
		if result.kind == kindNil {
			g.a.aconstNull()
			g.a.checkcast("java/lang/Object")
		} else {
			g.makeNil(result)
		}
		g.a.gotoLabel(done)
		g.a.setStack(prefix)
		g.a.label(present)
		g.load(saved.slot, plan.source)
		g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
		g.unbox(plan.receiver.typ)
	}
	g.store(plan.receiver.slot, plan.receiver.typ)
	defer g.safeMemberCallScope(plan)()
	value, err := g.emitTransferExpr(plan.expr)
	if err != nil {
		return valType{}, err
	}
	if value.kind == kindNever && !plan.optional {
		return value, nil
	}
	if value.kind != kindNever && value.kind != kindOption {
		g.makeSuccess(outcomeType(kindOption, value))
	}
	if plan.optional {
		if value.kind != kindNever {
			g.a.gotoLabel(done)
		}
		g.a.setStack(append(prefix, result.vinfo()))
		// Call staging locals exist only on the present branch.
		g.a.locals = joinLocals
		g.a.label(done)
	}
	return result, nil
}
