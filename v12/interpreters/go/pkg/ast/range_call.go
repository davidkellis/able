package ast

// RangeCall reads `a.up_to(b)` and `a.down_to(b)` as the range they denote when
// `a` is an integer (spec 8.2.5). The caller checks that it is one: other types
// may have methods of these names.
func RangeCall(call *FunctionCall) *RangeExpression {
	member := RangeCallMember(call)
	if member == nil || member.Safe || len(call.Arguments) != 1 || len(call.TypeArguments) != 0 {
		return nil
	}
	expr := NewRangeExpression(member.Object, call.Arguments[0], true)
	expr.Descending = member.Member.(*Identifier).Name == "down_to"
	SetSpan(expr, call.Span())
	return expr
}

// RangeCallMember is the callee of a call of a method named up_to or down_to.
func RangeCallMember(call *FunctionCall) *MemberAccessExpression {
	if call == nil {
		return nil
	}
	member, ok := call.Callee.(*MemberAccessExpression)
	if !ok || member == nil || member.Object == nil {
		return nil
	}
	name, ok := member.Member.(*Identifier)
	if !ok || name == nil || name.Name != "up_to" && name.Name != "down_to" {
		return nil
	}
	return member
}
