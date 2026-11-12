package graal

import "able/interpreter-go/pkg/ast"

type nativeMemberOrigin struct {
	member   *ast.MemberAccessExpression
	receiver binding
}

type nativeMemberOriginState struct {
	owner  *gen
	locals map[int]*nativeMemberOrigin
	reads  map[*ast.MemberAccessExpression]*nativeMemberOrigin
}

// Keep the evaluated receiver of a local member binding. The runtime guard
// proves the current callable is still the same native operation on that value;
// mutation or an ordinary scoped/callback value falls back without rebuilding it.
func (g *gen) noteNativeMemberOrigin(local binding, expr ast.Expression) {
	member, ok := expr.(*ast.MemberAccessExpression)
	if !ok || local.typ.kind != kindFieldValue {
		return
	}
	if _, ok := member.Member.(*ast.Identifier); !ok {
		return
	}
	value, err := g.inferHandleType(member.Object)
	if err != nil || !g.openFieldReceiver(value) {
		return
	}
	state := g.nativeMemberOrigins
	if state == nil || state.owner != g {
		state = &nativeMemberOriginState{owner: g, locals: map[int]*nativeMemberOrigin{}, reads: map[*ast.MemberAccessExpression]*nativeMemberOrigin{}}
		g.nativeMemberOrigins = state
	}
	origin := &nativeMemberOrigin{member: member, receiver: g.allocSlot(fieldValueType())}
	state.locals[local.slot], state.reads[member] = origin, origin
}

func (g *gen) captureNativeMemberReceiver(member *ast.MemberAccessExpression) {
	state := g.nativeMemberOrigins
	if state == nil || state.owner != g || state.reads[member] == nil {
		return
	}
	g.a.dup()
	g.store(state.reads[member].receiver.slot, fieldValueType())
}

func (g *gen) refreshNativeMemberOrigin(expr ast.Expression) {
	state := g.nativeMemberOrigins
	id, ok := expr.(*ast.Identifier)
	if !ok || state == nil || state.owner != g {
		return
	}
	local, ok := g.lookupBinding(id.Name)
	if !ok || state.locals[local.slot] == nil {
		return
	}
	origin := state.locals[local.slot]
	g.load(origin.receiver.slot, fieldValueType())
	g.a.ldcString(origin.member.Member.(*ast.Identifier).Name)
	g.a.invoke(0xb8, "able/prog/NativeMembers", "refresh", methodDesc([]valType{fieldValueType(), fieldValueType(), stringType()}, fieldValueType()), false)
}
