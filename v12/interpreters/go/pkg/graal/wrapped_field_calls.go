package graal

import "able/interpreter-go/pkg/ast"

type wrappedFieldCallPlan struct {
	member   *ast.MemberAccessExpression
	name     string
	receiver binding
	payload  valType
	typeName string
	call     *ast.FunctionCall
	scanned  bool
}

// Select the stored callable before arguments. Ordinary or/partial/call
// lowering supplies the nil/Error fallback and preserves captured targets.
func (g *gen) wrappedFieldCall(expr ast.Expression) (*wrappedFieldCallPlan, error) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok || !g.inDynamicRealm() {
		return nil, nil
	}
	if plan := g.wrappedFieldCalls[call]; plan != nil {
		return plan, nil
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return nil, nil
	}
	if id, ok := member.Object.(*ast.Identifier); ok && g.aliases[id.Name] != nil {
		return nil, nil
	}
	receiver, err := g.inferMemberReceiver(member, call)
	if err != nil {
		return nil, nil // Keep the ordinary receiver diagnostic.
	}
	field, found := g.callableValueField(receiver, member)
	if !found {
		return nil, nil
	}
	view := g.dynamicCallableType(field)
	if view.same(field) || !g.fieldCallableType(receiver, member, field).same(field) {
		return nil, nil
	}
	name := "$" + g.fresh("wrapped_field_receiver")
	plan := &wrappedFieldCallPlan{member: member, name: name, receiver: binding{typ: receiver}}
	access := *member
	access.Object = ast.ID(name)
	choice, shape, err := g.wrappedFieldChoice(plan, &access, view, call)
	if err != nil || choice == nil {
		return nil, err
	}
	fallback := *member
	fallback.Object = ast.ID(name)
	leave := g.wrappedFieldCallScope(plan)
	hint, hinted := g.hint, g.hinted
	g.hint, g.hinted = shape, true
	var explicit []ast.TypeExpression
	if view.kind == kindPolyFunc {
		explicit = call.TypeArguments
	}
	bound, err := g.partialMember(&fallback, receiver, nil, explicit, true)
	g.hint, g.hinted = hint, hinted
	leave()
	if err != nil || bound == nil {
		return nil, err
	}
	if !bound.typ.same(shape) {
		return nil, g.fail(call, "runtime callable field and fallback need a common callable signature")
	}
	if g.partials == nil {
		g.partials = map[ast.Expression]*partialPlan{}
	}
	g.partials[&fallback] = bound
	derived := *call
	derived.Callee = choice(&fallback)
	if view.kind == kindPolyFunc {
		derived.TypeArguments = nil // Already consumed by both typed adapters.
	}
	plan.call = &derived
	if g.wrappedFieldCalls == nil {
		g.wrappedFieldCalls = map[*ast.FunctionCall]*wrappedFieldCallPlan{}
	}
	g.wrappedFieldCalls[call] = plan
	return plan, nil
}

func (g *gen) wrappedFieldCallScope(plan *wrappedFieldCallPlan) func() {
	previous := g.overlay
	previousTypes := g.subst
	g.overlay = g.withOverlay(plan.name, plan.receiver)
	if plan.typeName != "" {
		g.subst = copyEnv(g.subst)
		g.subst[plan.typeName] = plan.payload
	}
	return func() { g.overlay, g.subst = previous, previousTypes }
}

func (g *gen) wrappedFieldCallType(plan *wrappedFieldCallPlan) (valType, error) {
	defer g.wrappedFieldCallScope(plan)()
	return g.inferType(plan.call)
}

func (g *gen) scanWrappedFieldCall(plan *wrappedFieldCallPlan) error {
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
	defer g.wrappedFieldCallScope(plan)()
	return g.scanExpr(plan.call)
}

func (g *gen) emitWrappedFieldCall(plan *wrappedFieldCallPlan) (valType, error) {
	if err := g.scanWrappedFieldCall(plan); err != nil {
		return valType{}, err
	}
	leave := g.safeMemberReceiverScope(plan.member)
	got, err := g.emitHandle(plan.member.Object)
	leave()
	if err != nil {
		return valType{}, err
	}
	if err := g.coerce(got, plan.receiver.typ, plan.member.Object); err != nil {
		return valType{}, err
	}
	g.store(plan.receiver.slot, plan.receiver.typ)
	defer g.wrappedFieldCallScope(plan)()
	return g.emitExpr(plan.call)
}
