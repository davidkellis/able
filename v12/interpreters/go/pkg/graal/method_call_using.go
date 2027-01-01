package graal

import "able/interpreter-go/pkg/ast"

type usingMethodPlan struct {
	sig  *fnSig
	call *ast.FunctionCall
}

func usingMethodSite(nodes []ast.Node) *ast.FunctionCall {
	for _, node := range nodes {
		if call, ok := node.(*ast.FunctionCall); ok && len(call.Using) != 0 {
			return call
		}
	}
	return nil
}

func (g *gen) inferUsingMethodCandidate(method *methodTarget, receiver valType, bound map[string]valType, call *ast.FunctionCall) (*fnSig, *methodCallBinding, error) {
	binding, err := g.inferMethodTarget(method, receiver, bound, call.Arguments, call.TypeArguments)
	if err != nil {
		return nil, nil, err
	}
	structs, ifaces, leave := method.enter()
	defer leave()
	sig, err := methodTargetSignature(method, receiver, binding.bound, structs, ifaces, method.id)
	return sig, binding, err
}

func (g *gen) prepareUsingMethodCall(expr ast.Expression) (*usingMethodPlan, error) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok || len(call.Using) == 0 || g.isUsingFunction(call.Callee) || g.ownsPlaceholder(call) {
		return nil, nil // A placeholder call becomes a lambda whose body makes the call.
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return nil, g.fail(call.Using[0], "using requires a generic function or method call")
	}
	if member.Safe {
		return nil, nil // The safe-call lowering makes a call on the unwrapped receiver.
	}
	name, ok := member.Member.(*ast.Identifier)
	if !ok {
		return nil, g.fail(call.Using[0], "using requires a named method")
	}
	openCallUsing(call)
	if iface, _, _ := g.interfaceQualifier(member.Object); iface != nil {
		// `Noise.noise(cat) using Loud`
		if len(call.Arguments) != 0 {
			if err := g.checkInterfaceCallUsing(call, name.Name, call.Arguments[0], call.Arguments[1:]); err != nil {
				return nil, err
			}
		}
		designationRegionOf[member.Object] = callUsingScope(call)
		call.Using = nil
		return nil, nil
	}
	var candidate *callableCandidate
	var err error
	static := false
	if owner, named := member.Object.(*ast.Identifier); named {
		value, definition := g.definitionReceiver(owner.Name)
		if _, local := g.lookupBinding(owner.Name); !definition && !local {
			value, err = g.typeOf(ast.Ty(owner.Name))
			definition = err == nil && value.kind == kindStruct
		}
		if definition {
			candidate, err = g.usingStaticMethod(value, name.Name, call)
			static = candidate != nil || err != nil
		} else if sig, found, err := g.genericStaticTarget(owner.Name, name.Name, call.Arguments, call.TypeArguments, call); found || err != nil {
			if err != nil {
				return nil, err
			}
			normalized := *call
			normalized.Arguments = completeCallArguments(sig.params, call.Arguments)
			return &usingMethodPlan{sig: sig, call: &normalized}, nil
		}
	}
	if !static {
		var receiver valType
		receiver, err = g.inferMemberReceiver(member, call)
		if err == nil && member.Construct == "" {
			var selected string
			if selected, err = g.usingMember(receiver, name.Name, call); selected != "" {
				// A function or an inherent method of the name takes no part.
				member.Construct = selected
			}
		}
		if err == nil {
			candidate, _, err = g.memberCallable(receiver, name.Name, call.Arguments, call.TypeArguments, member, call)
		}
	}
	if err != nil {
		return nil, err
	}
	function := freeFunctionName([]ast.Node{member}, name.Name)
	if candidate != nil && candidate.methodBinding == nil && !static && g.ufcsFunctionCandidate(function, candidate) {
		// `value.f(args) using Impl` calling the free function f is the call
		// `f(value, args) using Impl`.
		direct := *call
		direct.Callee = resolvedID(name, function)
		designationRegionOf[direct.Callee] = callUsingScope(call)
		direct.Arguments = append([]ast.Expression{member.Object}, call.Arguments...)
		sig, normalized, err := g.namedFunction(g.fns[function], g.generics[function], &direct)
		if err != nil {
			return nil, err
		}
		return &usingMethodPlan{sig: sig, call: normalized}, nil
	}
	if candidate != nil && candidate.bound != nil {
		// An interface method takes its bounds from its receiver's type and its
		// own parameters: the call is written where these are designated.
		if err := g.checkInterfaceCallUsing(call, name.Name, member.Object, call.Arguments); err != nil {
			return nil, err
		}
		call.Using = nil
		return nil, nil
	}
	if candidate == nil || candidate.methodBinding == nil {
		return nil, g.fail(call.Using[0], "%s is not used by this call", g.designationImplementation(call.Using[0]).label(call.Using[0].Name))
	}
	sig, err := g.bindUsingMethodCandidate(candidate, call)
	if err != nil {
		return nil, err
	}
	normalized := *call
	normalized.Arguments = candidate.methodBinding.arguments
	if !static {
		normalized.Arguments = append([]ast.Expression{member.Object}, normalized.Arguments...)
	}
	return &usingMethodPlan{sig: sig, call: &normalized}, nil
}

func (g *gen) bindUsingMethodCandidate(candidate *callableCandidate, call *ast.FunctionCall) (*fnSig, error) {
	selections, err := g.resolveCallUsing(call)
	if err != nil {
		return nil, err
	}
	sig, err := g.specializeMethodTarget(candidate.declaration, candidate.methodBinding, selections)
	if err != nil {
		return nil, err
	}
	params := sig.params
	if len(params) == len(candidate.methodBinding.arguments)+1 {
		params = params[1:] // the receiver
	}
	if !g.inDynamicRealm() {
		for i := range selections {
			selections[i].used = true // the checker reports one that is not
		}
	} else if err := g.noteCarriedUsing(selections, params, candidate.methodBinding.arguments); err != nil {
		return nil, err
	}
	if err := checkUnusedCallUsing(selections); err != nil {
		return nil, g.fail(call, "%v", err)
	}
	return sig, nil
}

func (g *gen) usingStaticMethod(receiver valType, name string, call *ast.FunctionCall) (*callableCandidate, error) {
	var candidates []*callableCandidate
	var failure error
	for _, method := range methodTargetsNamed(name) {
		if !method.static || !g.methodSetVisible(method) {
			continue
		}
		bound, matches := method.receiverBindings(receiver)
		if !matches {
			continue
		}
		sig, binding, err := g.inferUsingMethodCandidate(method, receiver, bound, call)
		if err != nil {
			failure = err
			continue
		}
		if !g.callableArgumentsMatch(sig.params, binding.arguments) {
			continue
		}
		structs, ifaces, leave := method.enter()
		shapes, generic := methodCallableShapes(method, sig.subst, structs, ifaces)
		leave()
		candidates = append(candidates, &callableCandidate{declaration: method, methodBinding: binding, sig: sig, params: sig.params, ret: sig.ret, generic: generic, patterns: shapes, inherent: true})
	}
	if len(candidates) == 0 {
		return nil, failure
	}
	return g.selectCallable(candidates, name)
}

func (g *gen) emitUsingMethodCall(plan *usingMethodPlan) (valType, error) {
	if err := g.emitCallArguments(plan.sig, plan.call); err != nil {
		return valType{}, err
	}
	return g.callStatic(plan.sig)
}

// emitPlannedCallStatement emits the calls whose lowering is planned as a value
// (`items.sort() using Desc`, a call of a wrapped field, a partial application)
// and discards the result.
func (g *gen) emitPlannedCallStatement(expr ast.Expression) (bool, error) {
	using, err := g.prepareUsingMethodCall(expr)
	if err != nil {
		return false, err
	}
	if using != nil {
		typ, err := g.emitUsingMethodCall(using)
		if err == nil {
			g.discard(typ)
		}
		return true, err
	}
	field, err := g.wrappedFieldCall(expr)
	if err != nil {
		return false, err
	}
	if field == nil {
		partial, err := g.partialValue(expr)
		if partial == nil || err != nil {
			return false, err
		}
	}
	typ, err := g.emitExpr(expr)
	if err == nil {
		g.discard(typ)
	}
	return true, err
}

// ufcsFunctionCandidate reports a member-call candidate that is the free
// function of that name called with the receiver first.
func (g *gen) ufcsFunctionCandidate(name string, candidate *callableCandidate) bool {
	if candidate.sig == nil || candidate.declaration != nil || candidate.bound != nil || candidate.field != nil || candidate.closure != nil {
		return false
	}
	for _, declaration := range functionGroup(g.fns[name], g.generics[name]) {
		if declaration.fn == candidate.sig.fn {
			return true
		}
	}
	return false
}
