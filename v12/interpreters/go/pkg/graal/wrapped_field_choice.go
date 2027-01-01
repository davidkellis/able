package graal

import "able/interpreter-go/pkg/ast"

// Adapt generic functions and Apply objects, then join ordinary callable
// values. A typed match retains callable objects that are also Errors.
func (g *gen) wrappedFieldChoice(plan *wrappedFieldCallPlan, access ast.Expression, payload valType, call *ast.FunctionCall) (func(ast.Expression) ast.Expression, valType, error) {
	if payload.kind == kindFunc {
		return func(fallback ast.Expression) ast.Expression {
			return ast.OrElse(access, nil, fallback)
		}, payload, nil
	}
	name := plan.name + "_value"
	var capture ast.Expression = ast.Call(name)
	var bound *partialPlan
	var err error
	if payload.kind == kindPolyFunc {
		previous := g.overlay
		g.overlay = g.withOverlay(name, binding{typ: payload})
		probe := *call
		probe.Callee = ast.ID(name)
		sig, shapeErr := g.genericLambdaCallShape(&probe, genericLambdaPlanForType(payload))
		g.overlay = previous
		if shapeErr != nil {
			return nil, valType{}, shapeErr
		}
		shape := funcType(sig.params, valueType(sig.ret))
		bound = &partialPlan{params: sig.params, ret: sig.ret, function: shape,
			captures: []partialCapture{{expr: ast.ID(name), typ: shape, generic: sig}}}
	} else {
		capture = ast.ApplyMember(ast.ID(name))
		previous := g.overlay
		g.overlay = g.withOverlay(name, binding{typ: payload})
		bound, err = g.partialValue(capture)
		g.overlay = previous
	}
	if err != nil || bound == nil {
		return nil, valType{}, err
	}
	bound.invoke = false
	bound.finish()
	if g.partials == nil {
		g.partials = map[ast.Expression]*partialPlan{}
	}
	g.partials[capture] = bound
	plan.payload, plan.typeName = payload, plan.name+"_type"
	return func(fallback ast.Expression) ast.Expression {
		return ast.Match(access,
			ast.Mc(ast.TypedP(ast.ID(name), ast.Ty(plan.typeName)), capture),
			ast.Mc(ast.Wc(), fallback))
	}, bound.typ, nil
}
