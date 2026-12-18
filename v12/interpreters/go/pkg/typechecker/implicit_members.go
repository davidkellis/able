package typechecker

import "able/interpreter-go/pkg/ast"

// `#name` is a member of the implicit receiver: the first parameter of the
// nearest enclosing function or lambda, or the receiver of a `fn #` method
// (spec 7.6.2). Function and lambda bodies bind it under a name no source
// identifier can spell; `#name` and `#name(...)` are then checked as the
// member access `self.name` and the call `self.name(...)` would be.

const implicitReceiverName = "#"

// bindImplicitReceiver binds the receiver `#member` reads in a body: a
// function or lambda without parameters has none, hiding any outer one.
func bindImplicitReceiver(bodyEnv *Environment, receiver Type) {
	if receiver == nil {
		receiver = UnknownType{}
	}
	bodyEnv.Define(implicitReceiverName, receiver)
}

// implicitMemberAccess is the member access `#name` stands for, or nil when
// the receiver's type is unknown. The same node is reused for every check of
// expr, so selections and inferred types recorded for it stay put.
func (c *Checker) implicitMemberAccess(env *Environment, expr *ast.ImplicitMemberExpression) *ast.MemberAccessExpression {
	if expr == nil || expr.Member == nil || env == nil {
		return nil
	}
	receiver, ok := env.Lookup(implicitReceiverName)
	if !ok || receiver == nil || isUnknownType(receiver) {
		return nil
	}
	if member, ok := c.implicitMembers[expr]; ok {
		return member
	}
	object := ast.NewIdentifier(implicitReceiverName)
	ast.SetSpan(object, expr.Span())
	member := ast.NewMemberAccessExpression(object, expr.Member)
	ast.SetSpan(member, expr.Span())
	if c.nodeOrigins != nil {
		if origin, ok := c.nodeOrigins[expr]; ok {
			c.nodeOrigins[object] = origin
			c.nodeOrigins[member] = origin
		}
	}
	if c.implicitMembers == nil {
		c.implicitMembers = map[*ast.ImplicitMemberExpression]*ast.MemberAccessExpression{}
	}
	c.implicitMembers[expr] = member
	return member
}
