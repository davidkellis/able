package graal

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const methodValueReceiver = "$method_value_receiver"

func (g *gen) specializeMethodValue(plan *genericLambdaPlan, bound map[string]valType) (*fnSig, error) {
	p := plan.method
	m := p.target
	structs, ifaces, leave := m.enter()
	params := make([]valType, len(plan.template.fn.Params))
	for i, parameter := range plan.template.fn.Params {
		_, typ, err := paramType(parameter, structs, valType{}, ifaces, bound)
		if err != nil {
			leave()
			return nil, err
		}
		params[i] = typ
	}
	leave()
	if receiver := bound[methodValueReceiver]; receiver.kind != kindVoid {
		if !receiver.same(params[0]) {
			return nil, g.fail(m.fn, "method value receiver does not match its callable scheme")
		}
		params[0] = receiver
	}
	owners, methods := map[string]valType{}, map[string]valType{}
	for original, normalized := range p.owners {
		owners[original] = bound[normalized]
	}
	for original, normalized := range p.methods {
		methods[original] = bound[normalized]
	}
	owners["Self"] = params[0]
	saved := g.overlay
	defer func() { g.overlay = saved }()
	args := make([]ast.Expression, len(params)-1)
	for i, typ := range params[1:] {
		name := fmt.Sprintf("$unbound_argument_%d", i)
		g.overlay = g.withOverlay(name, binding{typ: typ})
		args[i] = ast.ID(name)
	}
	actual, err := g.bindMethodTarget(m, params[0], owners, args, nil, methods)
	if err != nil {
		return nil, err
	}
	if _, err := g.functionReturn(actual); err != nil {
		return nil, err
	}
	// Only the callable's inference metadata uses normalized names. Its body
	// remains the original, queued method with its own lexical substitutions.
	copy := *actual
	copy.subst, copy.inferReturn = copyEnv(bound), false
	p.actuals[copy.jvm] = actual
	return &copy, nil
}

func (g *gen) appendMethodValueRequirements(key *strings.Builder, plan *genericLambdaPlan, variables map[string]callableShape) bool {
	if plan.method == nil {
		return true
	}
	var requirements []string
	for _, clause := range plan.method.extra {
		for _, constraint := range clause.Constraints {
			var requirement strings.Builder
			if !appendGenericSchemeShape(&requirement, typeCallableShape(clause.TypeParam, variables, g.structs, g.ifaces, 0)) ||
				!appendGenericSchemeShape(&requirement, typeCallableShape(constraint.InterfaceType, variables, g.structs, g.ifaces, 0)) {
				return false
			}
			requirements = append(requirements, requirement.String())
		}
	}
	sort.Strings(requirements)
	for _, requirement := range requirements {
		fmt.Fprintf(key, "subject-bound:%q;", requirement)
	}
	return true
}

func (g *gen) methodValueSignature(scope *globalScope, id *ast.Identifier) (*fnSig, bool, error) {
	if scope == nil || len(scope.methodNames[id.Name]) == 0 {
		return nil, false, nil
	}
	if context, known := g.callableHint(); known {
		shape := functionShape(context)
		saved, hint, hinted := g.overlay, g.hint, g.hinted
		defer func() { g.overlay, g.hint, g.hinted = saved, hint, hinted }()
		call := &ast.FunctionCall{Callee: id}
		for i, typ := range shape.params {
			name := fmt.Sprintf("$method_context_%d", i)
			g.overlay = g.withOverlay(name, binding{typ: typ})
			call.Arguments = append(call.Arguments, ast.ID(name))
		}
		g.hint, g.hinted = shape.ret, !g.openResultHint
		return g.methodFunctionSig(scope, id.Name, call)
	}
	methods := methodValueTargets(scope, id.Name)
	if len(methods) == 0 {
		return nil, true, g.fail(id, "method %s is not available", id.Name)
	}
	if len(methods) != 1 {
		return nil, true, &overloadContextError{g.fail(id, "overloaded method %s needs a complete callable context", id.Name)}
	}
	m := methods[0]
	if m.fn.IsPrivate && scope != activeGlobals {
		return nil, true, g.fail(id, "method %s is private", id.Name)
	}
	structs, ifaces, leave := m.enter()
	self, err := resolveTypeEnv(m.target, structs, ifaces, nil)
	if err != nil {
		leave()
		return nil, true, err
	}
	params := make([]valType, len(m.fn.Params))
	for i, parameter := range m.fn.Params {
		_, params[i], err = paramType(parameter, structs, self, ifaces, nil)
		if err != nil {
			leave()
			return nil, true, err
		}
	}
	leave()
	saved := g.overlay
	defer func() { g.overlay = saved }()
	call := &ast.FunctionCall{Callee: id}
	for i, typ := range params {
		name := fmt.Sprintf("$method_value_%d", i)
		g.overlay = g.withOverlay(name, binding{typ: typ})
		call.Arguments = append(call.Arguments, ast.ID(name))
	}
	return g.methodFunctionSig(scope, id.Name, call)
}
