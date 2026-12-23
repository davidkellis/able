package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// typeMethodTargets finds the functions that `Type.name` names: those of the
// type's visible method sets, a private one only in its own package.
func (g *gen) typeMethodTargets(expr *ast.MemberAccessExpression) (instance, static []*methodTarget) {
	owner, named := expr.Object.(*ast.Identifier)
	member, simple := expr.Member.(*ast.Identifier)
	if !named || !simple || expr.Safe || g.aliases[owner.Name] != nil {
		return nil, nil
	}
	if b, bound := g.lookupBinding(owner.Name); bound && b.typ.kind != kindDefinition {
		return nil, nil
	}
	if layout := g.namedStruct(owner.Name); layout != nil && layout.singleton {
		return nil, nil // The name is also the value; `None.show` binds it.
	}
	var qualifies func(*methodTarget) bool
	for _, method := range methodTargets {
		if method.fn.ID.Name != member.Name || !g.methodSetVisible(method) {
			continue
		}
		if qualifies == nil {
			qualifies = g.typeQualifier(owner.Name)
		}
		if !qualifies(method) {
			continue
		}
		if method.static {
			static = append(static, method)
		} else {
			instance = append(instance, method)
		}
	}
	if len(static) != 0 {
		instance = nil // As for a call, the type-qualified function has the name.
	}
	return instance, static
}

// typeGenericMethodValue is `Type.name` as a value when it names one generic
// function and no context says which specialization is meant.
func (g *gen) typeGenericMethodValue(expr *ast.MemberAccessExpression) (*genericLambdaPlan, bool, error) {
	instance, static := g.typeMethodTargets(expr)
	if g.hinted && g.hint.kind == kindFunc {
		return nil, false, nil
	}
	return g.unboundMethodTarget(append(instance, static...))
}

// typeMethodValue is `Type.name` as a value (spec 9.2): a function whose first
// parameter is the receiver, or the type-qualified function itself.
func (g *gen) typeMethodValue(expr *ast.MemberAccessExpression) (*fnSig, bool, error) {
	instance, static := g.typeMethodTargets(expr)
	if len(instance)+len(static) == 0 {
		return nil, false, nil
	}
	member := expr.Member.(*ast.Identifier)
	if len(static) == 0 {
		scope := &globalScope{qualified: true, methodNames: map[string][]*methodTarget{member.Name: instance}}
		return g.methodValueSignature(scope, member)
	}
	var params []valType
	saved, hint, hinted := g.overlay, g.hint, g.hinted
	defer func() { g.overlay, g.hint, g.hinted = saved, hint, hinted }()
	if context, known := g.callableHint(); known {
		shape := functionShape(context)
		params = shape.params
		g.hint, g.hinted = shape.ret, !g.openResultHint
	} else if len(static) != 1 {
		return nil, true, &overloadContextError{g.fail(expr, "overloaded function %s needs a complete callable context", member.Name)}
	} else {
		var err error
		if params, err = static[0].declaredParameters(); err != nil {
			return nil, true, err
		}
		g.hinted = false
	}
	args := make([]ast.Expression, len(params))
	for i, typ := range params {
		name := fmt.Sprintf("$type_method_%d", i)
		g.overlay = g.withOverlay(name, binding{typ: typ})
		args[i] = ast.ID(name)
	}
	sig, found, err := g.staticMethodTarget(expr.Object.(*ast.Identifier).Name, member.Name, args, nil)
	if err == nil && found {
		_, err = g.functionReturn(sig)
	}
	return sig, found, err
}

// declaredParameters are the parameter types of a method without type parameters.
func (m *methodTarget) declaredParameters() ([]valType, error) {
	structs, ifaces, leave := m.enter()
	defer leave()
	self, err := resolveTypeEnv(m.target, structs, ifaces, nil)
	if err != nil {
		return nil, err
	}
	params := make([]valType, len(m.fn.Params))
	for i, parameter := range m.fn.Params {
		if _, params[i], err = paramType(parameter, structs, self, ifaces, nil); err != nil {
			return nil, err
		}
	}
	return params, nil
}
