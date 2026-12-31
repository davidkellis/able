package typechecker

import "able/interpreter-go/pkg/ast"

// deferredUsing is `st := Store.new() using Rv` whose type arguments a later use
// determines (spec §5.1.2): which bound Rv proves (§10.3.5) is known only then.
type deferredUsing struct {
	call         *ast.FunctionCall
	env          *Environment
	fn           FunctionType
	argTypes     []Type
	designations *designationSet
}

// deferCallUsing keeps the `using` of the constructor call being declared for
// later when the call leaves type parameters open.
func (c *Checker) deferCallUsing(env *Environment, call *ast.FunctionCall, fn FunctionType, argTypes []Type) bool {
	if call == nil || call != c.declaredCall || len(call.Using) == 0 || len(fn.TypeParams) == 0 || !c.undeterminedConstructor(call) {
		return false
	}
	c.callUsingLater = &deferredUsing{call: call, env: env, fn: fn, argTypes: argTypes, designations: c.designations}
	return true
}

// takeDeferredUsing returns the `using` deferred while decl's initializer was
// checked. It is checked at once when no later use can determine the type.
func (c *Checker) takeDeferredUsing(pending bool) (*deferredUsing, []Diagnostic) {
	later := c.callUsingLater
	c.callUsingLater, c.declaredCall = nil, nil
	if later == nil || pending {
		return later, nil
	}
	return nil, c.checkCallObligations(later.env, later.call, later.fn, later.argTypes)
}

// resolveDeferredUsing checks a deferred `using` against the type the
// declaration has taken.
func (c *Checker) resolveDeferredUsing(pending *pendingLocal, typ Type) {
	later := pending.using
	if later == nil {
		return
	}
	pending.using = nil
	subst := make(map[string]Type)
	_ = c.inferTypeArguments(later.fn.Return, typ, subst, nil, -1)
	previous := c.designations
	c.designations = later.designations
	c.pendingDiagnostics = append(c.pendingDiagnostics, c.checkCallObligations(later.env, later.call, substituteFunctionType(later.fn, subst), later.argTypes)...)
	c.designations = previous
}
