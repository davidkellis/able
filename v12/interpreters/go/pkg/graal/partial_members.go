package graal

import (
	"errors"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) callableValueField(value valType, mem *ast.MemberAccessExpression) (valType, bool) {
	if _, bound := g.boundReceiver([]ast.Node{mem}, value); bound {
		return valType{}, false // a type parameter has no fields
	}
	if value.kind == kindStruct {
		if layout := g.layoutByClass(value.class); layout != nil {
			if field, err := g.memberValueField(value, layout, mem.Member); err == nil {
				return field.typ, true
			}
		}
	}
	if value.kind == kindString {
		if typ, err := g.stringFieldType(mem); err == nil {
			return typ, true
		}
	}
	return valType{}, false
}

func (g *gen) boundCallable(mem *ast.MemberAccessExpression) (*partialPlan, error) {
	if mem == nil || mem.Safe {
		return nil, nil
	}
	if !g.memberFallbacks[mem] && g.inDynamicRealm() && g.directDynamicResult(mem.Object) {
		return nil, nil // Inspect the producer's field before binding a UFCS name.
	}
	if sig, found, err := g.explicitImplementationFunction(mem, nil, nil); found || err != nil {
		if err != nil {
			return nil, err
		}
		return (&partialPlan{sig: sig, params: sig.params, ret: sig.ret}).finish(), nil
	}
	if id, ok := mem.Object.(*ast.Identifier); ok && g.aliases[id.Name] != nil {
		return nil, nil
	}
	if plan, err := g.staticCallableValue(mem, nil, nil, true); plan != nil || err != nil {
		return plan, err
	}
	value, err := g.inferType(mem.Object)
	if err != nil {
		return nil, nil
	}
	if !g.memberFallbacks[mem] && g.openFieldReceiver(value) {
		return nil, nil
	}
	if view := g.dynamicOperandType(value); !view.same(value) {
		// An explicitly declared Result method still wins over a payload view.
		if plan, err := g.partialMember(mem, value, nil, nil, true); plan != nil || err != nil {
			return plan, err
		}
		value = view
	}
	if value.kind == kindArray && arrayMetadataFieldName(mem) != "" {
		return nil, nil
	}
	if _, field := g.callableValueField(value, mem); field {
		return nil, nil
	}
	return g.partialMember(mem, value, nil, nil, true)
}

func (g *gen) partialMember(mem *ast.MemberAccessExpression, value valType, args []ast.Expression, explicit []ast.TypeExpression, access bool) (*partialPlan, error) {
	plan, err := g.partialMemberOf(mem, value, args, explicit, access)
	if name, ok := mem.Member.(*ast.Identifier); ok && plan == nil && err == nil {
		if view := g.interfaceTargetView(value, name.Name); view.kind == kindInterface {
			return g.partialMemberOf(mem, view, args, explicit, access)
		}
	}
	return plan, err
}

func (g *gen) partialMemberOf(mem *ast.MemberAccessExpression, value valType, args []ast.Expression, explicit []ast.TypeExpression, access bool) (*partialPlan, error) {
	if plan, found, err := g.generatorPartial(mem, value, args, explicit, access); found || err != nil {
		return plan, err
	}
	id, ok := mem.Member.(*ast.Identifier)
	if !ok {
		return nil, nil
	}
	value = g.designatedValue(mem, value) // `using Mul; 4.op`
	methods, err := methodsNamed(value, id.Name, g.structs, g.ifaces, g.defaultInterfaceContext(value))
	if err != nil {
		return nil, err
	}
	var candidates []*callableCandidate
	var probeFailure error
	seen := map[string]bool{}
	probe := func(params []valType) {
		if len(args) > len(params) || !access && len(completeCallArguments(params, args)) >= len(params) {
			return
		}
		if !g.callableArgumentsMatch(params[:len(args)], args) {
			return
		}
		_ = g.withPartialArguments(params, args, func(full []ast.Expression) error {
			candidate, found, err := g.memberCallable(value, id.Name, full, explicit, mem)
			var ambiguity *callableAmbiguity
			if errors.As(err, &ambiguity) {
				probeFailure = err
			}
			if err != nil || !found || candidate.field != nil {
				return nil
			}
			key := ""
			if candidate.closure != nil {
				key = "lexical:" + candidate.closure.name + ":" + candidate.closure.typ.class
			}

			if candidate.sig != nil {
				key = candidate.sig.jvm
			} else if candidate.bound != nil {
				bound := candidate.bound
				key = bound.iface.className + ":" + interfaceMethodJVM(bound.method) + ":" + bound.jvm
				if bound.sig != nil {
					key += ":" + bound.sig.jvm
				}
			}
			if !seen[key] {
				seen[key] = true
				candidates = append(candidates, candidate)
			}
			return nil
		})
	}
	inherent := methodTargetsNamed(id.Name)
	if g.defaultBodyUsesInterface(value, id.Name) {
		inherent = nil
	}
	for _, method := range inherent {
		if method.static || !g.methodSetVisible(method) {
			continue
		}
		value, bound, matches := g.receiverView(method, value, id.Name)
		if !matches {
			continue
		}
		params, err := g.partialMethodParameters(method, value, bound, args, explicit)
		if err == nil {
			probe(params)
		}
	}
	if followed, err := g.followedMethod(value, id.Name); err != nil {
		return nil, err
	} else if followed != nil {
		probe(followed.params[1:])
	}
	for _, method := range methods {
		if !method.method.generic && (!method.method.staticOnly || value.kind != kindInterface) {
			probe(method.method.params)
		}
	}
	if len(candidates) == 0 {
		templates, err := genericMethodsNamed(value, id.Name, g.structs, g.ifaces)
		if err != nil {
			return nil, err
		}
		for _, method := range templates {
			if params, err := g.partialFunctionParameters(interfaceMethodTemplate(value, method), args, explicit); err == nil {
				probe(params)
			}
		}
	}
	if name := lexicalUFCSName([]ast.Node{mem}); name != "" {
		if params, err := g.lexicalPartialParameters(name, value, args, explicit); err == nil && len(params) > 0 {
			probe(params[1:])
		}
	}
	if lexicalUFCSName([]ast.Node{mem}) == "" {
		// Free functions enter through the same visible UFCS binding as calls.
		saved := g.overlay
		g.overlay = g.withOverlay("$partial_receiver", binding{typ: value})
		function := freeFunctionName([]ast.Node{mem}, id.Name)
		for _, fn := range functionGroup(g.fns[function], g.generics[function]) {
			prefix := append([]ast.Expression{ast.ID("$partial_receiver")}, args...)
			if len(fn.fn.Params) < len(prefix) {
				continue
			}
			params, err := g.partialFunctionParameters(fn, prefix, explicit)
			if err == nil && len(params) > 0 {
				probe(params[1:])
			}
		}
		g.overlay = saved
	}
	if g.hinted && g.hint.kind == kindFunc {
		// A complete context also supplies generic interface method arguments.
		params := make([]valType, len(args))
		for i, arg := range args {
			typ, err := g.inferType(arg)
			if err != nil {
				return nil, err
			}
			params[i] = typ
		}
		probe(append(params, functionShape(g.hint).params...))
	}
	if len(candidates) == 0 {
		if probeFailure != nil {
			return nil, probeFailure
		}
		return g.futurePartialMember(mem, value, args, explicit, access)
	}
	selected, err := g.selectPartialCandidate(candidates, len(args)+1, mem)
	if err != nil {
		return nil, err
	}
	plan := &partialPlan{params: selected.params[len(args)+1:], ret: selected.ret,
		member: selected, receiver: value,
		captures: []partialCapture{{expr: mem.Object, typ: selected.params[0]}}}
	if selected.closure != nil {
		plan.member = nil
		plan.function = funcType(selected.params, selected.ret)
		plan.calleeIndex = 1
		plan.captures = append(plan.captures, partialCapture{expr: ast.ID(selected.closure.name), typ: plan.function})
	}
	plan.captureArguments(selected.params[1:], args)
	return plan.finish(), nil
}

// interfaceMethodTemplate is a generic interface method as a function of the
// parameters after its receiver.
func interfaceMethodTemplate(value valType, method ifaceMethod) *fnSig {
	definition := &ast.FunctionDefinition{ID: method.sig.Name, Params: method.sig.Params[1:],
		ReturnType: method.sig.ReturnType, GenericParams: method.sig.GenericParams}
	template := method.boundsTemplate()
	template.name, template.fn, template.generic, template.home = method.name, definition, true, method.owner.home
	template.subst = copyEnv(method.ifaceSubst)
	template.self = value
	template.subst["Self"] = value
	return template
}

func partialClassName() string {
	name := fmt.Sprintf("able/prog/Partial_%d", lambdaSerial)
	lambdaSerial++
	return name
}
