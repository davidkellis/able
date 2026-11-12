package graal

import "able/interpreter-go/pkg/ast"

// The call operator is the language's Apply protocol boundary. Other methods
// named apply do not make a value callable and cannot replace its Apply impl.
func (g *gen) applyCall(call *ast.FunctionCall, value valType) (*partialPlan, error) {
	var complete, partial []*callableCandidate
	templates, err := genericMethodsNamed(value, "apply", g.structs, g.ifaces)
	if err != nil {
		return nil, err
	}
	templates = applyMethodTemplates(templates)
	prepared, inferenceErr := g.prepareGenericApply(value, templates, call)
	methods, err := methodsNamed(value, "apply", g.structs, g.ifaces)
	if err != nil {
		return nil, err
	}
	ownApply := len(templates) > 0
	for _, method := range methods {
		ownApply = ownApply || applicableApplyMethod(value, method)
	}
	if view := g.dynamicCallableType(value); !ownApply && !view.same(value) {
		value = view
		methods, err = methodsNamed(value, "apply", g.structs, g.ifaces)
		if err != nil {
			return nil, err
		}
	}
	for _, method := range methods {
		if !applicableApplyMethod(value, method) || method.method.generic {
			continue
		}
		key := method.method.specialization
		if key != "" && prepared != nil && !prepared[key] || len(call.TypeArguments) != 0 && (key == "" || !prepared[key]) {
			continue
		}
		params := method.method.params
		args := completeCallArguments(params, call.Arguments)
		if len(args) > len(params) ||
			!g.callableArgumentsMatch(params[:len(args)], args) {
			continue
		}
		bound := method
		receiver := methodReceiverType(value, method)
		allParams := append([]valType{receiver}, params...)
		ret := method.method.ret
		if method.method.selfRet && (value.kind != kindInterface || method.sig != nil) {
			ret = methodSelfResult(value, method)
		}
		shapes, generic := g.implementationCallableShapes(method, allParams)
		candidate := &callableCandidate{bound: &bound, params: allParams, ret: ret,
			generic: generic, patterns: shapes, arguments: args}
		if len(args) == len(params) {
			complete = append(complete, candidate)
		} else {
			partial = append(partial, candidate)
		}
	}
	var selected *callableCandidate
	invoke := len(complete) > 0
	if invoke {
		selected, err = g.selectCallable(complete, "Apply.apply")
	} else if len(partial) > 0 {
		selected, err = g.selectPartialCandidate(partial, len(call.Arguments)+1, call)
	} else {
		return nil, inferenceErr
	}
	if err != nil {
		return nil, err
	}
	plan := &partialPlan{params: selected.params[len(selected.arguments)+1:], ret: selected.ret,
		member: selected, receiver: value, invoke: invoke,
		captures: []partialCapture{{expr: call.Callee, typ: selected.params[0]}}}
	plan.captureArguments(selected.params[1:], selected.arguments)
	if invoke {
		plan.typ = selected.ret
		return plan, nil
	}
	return plan.finish(), nil
}

func applicableApplyMethod(value valType, method boundMethod) bool {
	return method.iface.name == "Apply" && !(method.method.staticOnly && value.kind == kindInterface)
}

func applyMethodTemplates(templates []ifaceMethod) []ifaceMethod {
	var selected []ifaceMethod
	for _, method := range templates {
		if owner := interfaceMethodContext(method); owner != nil && owner.name == "Apply" {
			selected = append(selected, method)
		}
	}
	return selected
}
