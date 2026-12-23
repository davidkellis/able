package graal

import (
	"crypto/sha256"
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

type methodValuePlan struct {
	target  *methodTarget
	owners  map[string]string
	methods map[string]string
	actuals map[string]*fnSig
	extra   []*ast.WhereClauseConstraint
}

var methodValues map[*methodTarget]*genericLambdaPlan

func methodValueTargets(scope *globalScope, name string) []*methodTarget {
	var targets []*methodTarget
	if scope != nil {
		for _, method := range scope.methodNames[name] {
			if !method.static && (!method.fn.IsPrivate || scope == activeGlobals || scope.qualified) {
				targets = append(targets, method)
			}
		}
	}
	return targets
}

func (g *gen) unboundMethodValue(scope *globalScope, name string) (*genericLambdaPlan, bool, error) {
	if scope == nil || len(scope.methodNames[name]) == 0 {
		return nil, false, nil
	}
	if g.hinted && g.hint.kind == kindFunc {
		return nil, false, nil
	}
	return g.unboundMethodTarget(methodValueTargets(scope, name))
}

func (g *gen) unboundMethodTarget(targets []*methodTarget) (*genericLambdaPlan, bool, error) {
	if len(targets) != 1 {
		return nil, false, nil // Overloads require a concrete callable context.
	}
	m := targets[0]
	if len(m.ownerParams)+len(m.fn.GenericParams) == 0 {
		return nil, false, nil
	}
	if plan := methodValues[m]; plan != nil {
		return plan, true, nil
	}
	structs, ifaces, leave := m.enter()
	defer leave()
	view, metadata := methodValueDefinition(m)
	template, err := genericTemplate(m.file, view, structs, ifaces)
	if err != nil {
		return nil, true, err
	}
	if m.site != nil {
		template.home = m.site.home
	}
	identity := m.id
	if template.home != nil {
		identity += ":" + template.home.full
	}
	digest := sha256.Sum256([]byte(identity))
	class := fmt.Sprintf("able/prog/MethodValue_%x", digest[:12])
	template.jvm = fmt.Sprintf("$method_value_%x", digest[:12])
	plan := &genericLambdaPlan{template: template, typ: valType{kind: kindPolyFunc, class: class}, storage: class,
		method: metadata, specs: map[string]*fnSig{}, emitted: map[string]bool{}, adapters: map[string]string{}}
	context := *g
	context.fn, context.subst, context.structs, context.ifaces = template, nil, structs, ifaces
	context.bindings, context.overlay = map[string]binding{}, nil
	lambda := ast.NewLambdaExpression(view.Params, view.Body, view.ReturnType, view.GenericParams, view.WhereClause, true)
	if err := context.registerGenericLambdaFamily(plan, lambda); err != nil {
		return nil, true, err
	}
	if methodValues == nil {
		methodValues = map[*methodTarget]*genericLambdaPlan{}
	}
	methodValues[m] = plan
	return plan, true, nil
}

func methodValueDefinition(m *methodTarget) (*ast.FunctionDefinition, *methodValuePlan) {
	p := &methodValuePlan{target: m, owners: map[string]string{}, methods: map[string]string{}, actuals: map[string]*fnSig{}}
	ownerNames := map[string]ast.TypeExpression{}
	for i, parameter := range m.ownerParams {
		name := fmt.Sprintf("$argument_owner_%d", i)
		// Only receiver-bound owner arguments are implicit in an explicit call.
		found := false
		ast.Walk(m.target, func(node ast.Node) bool {
			if typ, ok := node.(*ast.SimpleTypeExpression); ok && typ.Name.Name == parameter.Name.Name {
				found = true
			}
			return true
		})
		if !found {
			name = fmt.Sprintf("$owner_%d", i)
		}
		p.owners[parameter.Name.Name], ownerNames[parameter.Name.Name] = name, ast.Ty(name)
	}
	receiver := methodValueType(m.target, ownerNames)
	ownerNames["Self"] = receiver
	methodNames := map[string]ast.TypeExpression{}
	for name, typ := range ownerNames {
		methodNames[name] = typ
	}
	for i, parameter := range m.fn.GenericParams {
		name := fmt.Sprintf("$method_%d", i)
		if strings.HasPrefix(parameter.Name.Name, "$argument_") {
			name = fmt.Sprintf("$argument_method_%d", i)
		}
		p.methods[parameter.Name.Name], methodNames[parameter.Name.Name] = name, ast.Ty(name)
	}
	view := *m.fn
	view.ID = ast.ID("$method_value_" + m.id)
	view.GenericParams, view.WhereClause = nil, nil
	known := map[string]bool{}
	add := func(parameters []*ast.GenericParameter, names map[string]ast.TypeExpression) {
		for _, parameter := range parameters {
			name, _ := typeNameOf(names[parameter.Name.Name])
			known[name] = true
			view.GenericParams = append(view.GenericParams, ast.NewGenericParameter(ast.ID(name), methodValueConstraints(parameter.Constraints, names)))
		}
	}
	add(m.ownerParams, ownerNames)
	add(m.fn.GenericParams, methodNames)
	for _, group := range []struct {
		clauses []*ast.WhereClauseConstraint
		names   map[string]ast.TypeExpression
	}{{m.where, ownerNames}, {m.fn.WhereClause, methodNames}} {
		for _, clause := range group.clauses {
			copy := *clause
			copy.TypeParam = methodValueType(clause.TypeParam, group.names)
			copy.Constraints = methodValueConstraints(clause.Constraints, group.names)
			name, simple := typeNameOf(copy.TypeParam)
			if simple && known[name] {
				view.WhereClause = append(view.WhereClause, &copy)
			} else {
				p.extra = append(p.extra, &copy)
			}
		}
	}
	view.Params = make([]*ast.FunctionParameter, len(m.fn.Params))
	for i, parameter := range m.fn.Params {
		copy := *parameter
		copy.ParamType = methodValueType(paramTypeExpr(parameter), methodNames)
		view.Params[i] = &copy
	}
	view.ReturnType = methodValueType(m.fn.ReturnType, methodNames)
	return &view, p
}
