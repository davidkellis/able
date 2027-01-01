package graal

import "able/interpreter-go/pkg/ast"

var lexicalUFCSNames map[ast.Node]string

// ruleFunctionNames has the names under which member calls in code of a derive
// rule find a free function: that of the rule's package, not of this one.
var ruleFunctionNames map[ast.Node]string

// freeFunctionName is the name of the function in scope that a member call may
// mean (§9.4).
func freeFunctionName(sites []ast.Node, name string) string {
	for _, site := range sites {
		if member, ok := site.(*ast.MemberAccessExpression); ok {
			if member.Construct == ast.CallConstruct {
				return ast.CallConstruct // no function has this name
			}
			site = member.Member
		}
		if free := ruleFunctionNames[site]; free != "" {
			return free
		}
	}
	return name
}

type lexicalCallable struct {
	name string
	typ  valType
	plan *genericLambdaPlan
}

func lexicalUFCSName(sites []ast.Node) string {
	for _, site := range sites {
		if member, ok := site.(*ast.MemberAccessExpression); ok {
			site = member.Member
		}
		if name := lexicalUFCSNames[site]; name != "" {
			return name
		}
	}
	return ""
}

func (g *gen) lexicalCallableType(name string) (valType, error) {
	return g.inferType(ast.ID(name))
}

func (g *gen) lexicalCallableCandidate(name string, value valType, args []ast.Expression, explicit []ast.TypeExpression) (*callableCandidate, error) {
	typ, err := g.lexicalCallableType(name)
	if err != nil {
		return nil, err
	}
	if typ.kind != kindFunc && typ.kind != kindPolyFunc {
		return nil, nil
	}
	saved := g.overlay
	g.overlay = g.withOverlay("$lexical_receiver", binding{typ: value})
	defer func() { g.overlay = saved }()
	call := ast.NewFunctionCall(ast.ID(name), append([]ast.Expression{ast.ID("$lexical_receiver")}, args...), explicit, false)
	closure := &lexicalCallable{name: name, typ: typ}
	candidate := &callableCandidate{closure: closure}
	if typ.kind == kindPolyFunc {
		plan := genericLambdaPlanForType(typ)
		if plan != nil && len(plan.template.fn.Params) == 0 {
			return nil, nil
		}
		plan, sig, _, err := g.genericLambdaCall(call)
		if err != nil {
			return nil, err
		}
		closure.plan = plan
		candidate.sig = sig
		candidate.params, candidate.ret = sig.params, sig.ret
		candidate.patterns = functionCallableShapes(plan.template, g.structs, g.ifaces)
		candidate.generic = true
		call = completeFunctionCall(plan.template, call, g.structs, g.ifaces, g.subst)
	} else {
		shape := functionShape(typ)
		if len(shape.params) == 0 {
			return nil, nil
		}
		if len(explicit) > 0 {
			return nil, g.fail(call, "function %s is not generic", name)
		}
		candidate.params, candidate.ret = shape.params, shape.ret
		candidate.patterns = concreteCallableShapes(shape.params)
		copy := *call
		copy.Arguments = completeCallArguments(shape.params, call.Arguments)
		call = &copy
	}
	if len(candidate.params) == 0 || !g.callableArgumentsMatch(candidate.params, call.Arguments) {
		return nil, nil
	}
	candidate.arguments = call.Arguments[1:]
	return candidate, nil
}

func (g *gen) prepareLexicalCallable(candidate *callableCandidate, value valType, at ast.Node) error {
	if err := g.coerce(value, candidate.params[0], at); err != nil {
		return err
	}
	if _, err := g.emitExpr(ast.ID(candidate.closure.name)); err != nil {
		return err
	}
	if candidate.params[0].slots() == 2 {
		g.a.dupX2()
		g.a.popCat1()
	} else {
		g.a.swap()
	}
	return nil
}

func (g *gen) invokeLexicalCallable(candidate *callableCandidate) error {
	entry := "call"
	if candidate.closure.plan != nil {
		if err := g.emitGenericLambdaSpec(candidate.closure.plan, candidate.sig); err != nil {
			return err
		}
		entry = genericLambdaEntryName(candidate.sig)
	}
	g.a.invokeInterface(candidate.closure.typ.class, entry, methodDesc(candidate.params, candidate.ret))
	return nil
}

func (g *gen) lexicalPartialParameters(name string, value valType, args []ast.Expression, explicit []ast.TypeExpression) ([]valType, error) {
	typ, err := g.lexicalCallableType(name)
	if err != nil {
		return nil, err
	}
	if typ.kind == kindFunc {
		if len(explicit) > 0 {
			return nil, g.fail(nil, "function is not generic")
		}
		return functionShape(typ).params, nil
	}
	if typ.kind != kindPolyFunc {
		return nil, nil
	}
	plan := genericLambdaPlanForType(typ)
	if plan == nil {
		return nil, g.fail(nil, "missing generic closure declaration")
	}
	saved := g.overlay
	g.overlay = g.withOverlay("$lexical_partial_receiver", binding{typ: value})
	defer func() { g.overlay = saved }()
	prefix := append([]ast.Expression{ast.ID("$lexical_partial_receiver")}, args...)
	template := *plan.template
	template.subst = plan.ambient
	return g.partialFunctionParameters(&template, prefix, explicit)
}

func partialInvocationOrder(plan *partialPlan) []int {
	order := make([]int, 0, len(plan.captures))
	if plan.calleeIndex > 0 {
		order = append(order, plan.calleeIndex)
	}
	for i := range plan.captures {
		if plan.calleeIndex == 0 || i != plan.calleeIndex {
			order = append(order, i)
		}
	}
	return order
}
