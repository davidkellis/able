package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

type callableCandidate struct {
	declaration   *methodTarget
	methodBinding *methodCallBinding
	closure       *lexicalCallable
	sig           *fnSig
	bound         *boundMethod
	field         *structField
	params        []valType // Includes the receiver except for a callable field.
	ret           valType
	generic       bool
	patterns      []callableShape
	arguments     []ast.Expression
	inherent      bool
	exported      bool          // a method called by its unqualified name
	function      *methodTarget // that method
}

// Selection and emission share one pool. A candidate's category supplies its
// calling convention, never a priority over another applicable signature.
func (g *gen) memberCallable(value valType, name string, args []ast.Expression, explicit []ast.TypeExpression, site ...ast.Node) (*callableCandidate, bool, error) {
	search := func() (*callableCandidate, bool, error) {
		return g.openArguments(func() (*callableCandidate, bool, error) {
			return g.memberCandidate(value, name, args, explicit, site...)
		})
	}
	if len(site) != 1 {
		return search()
	}
	return g.reusedCallable(site[0], value, args, explicit, search)
}

func (g *gen) memberCandidate(value valType, name string, args []ast.Expression, explicit []ast.TypeExpression, site ...ast.Node) (*callableCandidate, bool, error) {
	// Only generated export bodies bypass source lookup. Public kernel calls
	// compete with the same inherent, interface and UFCS candidates as any type.
	if g.fn != nil && g.fn.kernelDelegate {
		return nil, false, nil
	}
	if len(site) != 0 {
		value = g.designatedValue(site[0], value)
	}
	defer g.inCallUsing(site...)()
	construct := constructOf(site)
	receiver, bounded := g.boundReceiver(site, value)
	owners := g.receiverInterfaces(receiver, bounded, value)
	value = g.seenInterface(value, name, owners)
	if bounded && len(receiver.Interfaces) == 1 && receiver.Interfaces[0] == "Error" && value.kind != kindInterface {
		if sig := g.errorMethod(name); sig != nil && len(args) == 0 && len(explicit) == 0 {
			return &callableCandidate{sig: sig, params: sig.params, ret: sig.ret}, true, nil
		}
	}
	if candidate, found, err := g.generatorCandidate(value, name, args, explicit); found || err != nil {
		return candidate, found, err
	}
	if value.integer() {
		if _, _, intrinsic := splitIntOp(name); intrinsic {
			return nil, false, nil
		}
	}
	if value.kind == kindStruct && !bounded && construct == "" {
		if layout := g.layoutByClass(value.class); layout != nil {
			for _, declaration := range layout.fields {
				if declaration.name != name {
					continue
				}
				field, err := g.memberValueField(value, layout, ast.ID(name))
				if err != nil {
					return nil, true, err
				}
				if field.typ.kind != kindFunc || field.typ.elem == nil {
					// Wrapped callable selection runs before this fallback pool.
					// Other non-callable fields retain the existing resolution.
					break
				}
				shape := functionShape(field.typ)
				actuals := completeCallArguments(shape.params, args)
				if len(explicit) != 0 || !g.callableArgumentsMatch(shape.params, actuals) {
					return nil, true, g.failCall(nil, args, "callable field %s has no matching signature", name)
				}
				return &callableCandidate{field: &field, params: shape.params, ret: shape.ret, arguments: actuals}, true, nil
			}
		}
	}
	g.forgetArgumentCauses(args)
	var candidates []*callableCandidate
	var failure error
	using := usingMethodSite(site)
	if construct != "" {
		using = nil // the clause is that of an operand
	}
	owner := typeQualifiedOwner(site)
	methods := methodTargetsNamed(name)
	if bounded || construct != "" || owner == "" && g.defaultBodyUsesInterface(value, name) {
		methods = nil
	}
	addMethods := func(member bool) {
		for _, method := range methods {
			if method.static || !g.methodSetVisible(method) || owner != "" && targetBaseName(method.target) != owner {
				continue
			}
			if _, _, direct := method.instanceBindings(value); direct == member {
				continue
			}
			value, bound, matches := g.poolReceiver(method, value, name, owner, site)
			if !matches {
				continue
			}
			var sig *fnSig
			var binding *methodCallBinding
			var err error
			if using != nil {
				sig, binding, err = g.inferUsingMethodCandidate(method, value, bound, using)
			} else {
				sig, err = g.bindMethodTarget(method, value, bound, args, explicit)
			}
			if err != nil {
				failure = err
				continue
			}
			actuals := completeCallArguments(sig.params[1:], args)
			if !g.callableArgumentsMatch(sig.params[1:], actuals) {
				continue
			}
			structs, ifaces, leave := method.enter()
			shapes, generic := methodCallableShapes(method, sig.subst, structs, ifaces)
			leave()
			candidates = append(candidates, &callableCandidate{declaration: method, methodBinding: binding, sig: sig, params: sig.params, ret: sig.ret, generic: generic, patterns: shapes, arguments: actuals, inherent: true})
		}
	}
	addMethods(false)
	if owner != "" && len(candidates) == 0 {
		addMethods(true)
	}
	if owner != "" {
		if len(candidates) == 0 {
			return nil, failure != nil, g.candidateFailure(failure, args)
		}
		selected, err := g.selectCallable(candidates, name)
		return selected, true, err
	}
	// Lexical bindings shadow the module free-function binding, while their
	// signatures compete with other callable categories through the same pool.
	free := (!bounded || len(receiver.Interfaces) == 0) && construct == ""
	lexical := lexicalUFCSName(site)
	if lexical != "" && free {
		candidate, err := g.lexicalCallableCandidate(lexical, value, args, explicit)
		if err != nil {
			failure = err
		} else if candidate != nil {
			candidates = g.appendLexicalCandidate(candidates, candidate)
		}
	}
	// Only source function names already in the caller's scope enter UFCS.
	function := freeFunctionName(site, name)
	if lexical == "" && free && hasFunctionReceiver(g.fns[function], g.generics[function]) {
		call := &ast.FunctionCall{Callee: ast.ID(function), Arguments: append([]ast.Expression{ast.ID("$ufcs_receiver")}, args...), TypeArguments: explicit}
		if using != nil {
			call.Using = using.Using
		}
		saved := g.overlay
		g.overlay = g.withOverlay("$ufcs_receiver", binding{typ: value})
		found, actuals, err := g.functionCandidates(g.fns[function], g.generics[function], call)
		if literal := literalReceiver(site); err != nil && literal != nil {
			// `3.plus(n)` is `plus(3, n)`: the literal takes the type n gives T.
			call.Arguments[0] = literal
			found, actuals, err = g.functionCandidates(g.fns[function], g.generics[function], call)
		}
		g.overlay = saved
		if err != nil {
			failure = err
		} else {
			for _, candidate := range found {
				candidate.arguments = actuals[candidate.sig].Arguments[1:]
				if len(candidate.params) == 0 || !g.assignable(value, candidate.params[0]) || !g.callableArgumentsMatch(candidate.params[1:], candidate.arguments) {
					continue
				}
				candidates = append(candidates, candidate)
			}
		}
	}

	previous := g.staticSite
	if len(site) != 0 {
		g.staticSite = site[0]
	}
	prepared, err := g.prepareGenericMember(value, name, args, explicit, owners, bounded)
	g.staticSite = previous
	if err != nil {
		failure = err
	}
	found, err := methodsNamed(value, name, g.structs, g.ifaces, g.defaultInterfaceContext(value))
	if err != nil {
		return nil, true, err
	}
	replaced, err := g.replacedMethods(value, name, owners)
	if err != nil {
		return nil, true, err
	}
	// Select the prepared specializations before removing duplicates: one
	// default body specialized with and without a caller's dictionaries has
	// the same method types, and only the prepared one may be kept.
	if prepared != nil {
		unprepared := func(method boundMethod) bool {
			return method.method.specialization != "" && !prepared[method.method.specialization]
		}
		found = slices.DeleteFunc(slices.Clone(found), unprepared)
		replaced = slices.DeleteFunc(replaced, unprepared)
	}
	if bounded {
		found = boundReceiverMethods(receiver, found)
		if len(found) == 0 {
			found = replaced
		}
	} else if own := slices.DeleteFunc(replaced, func(method boundMethod) bool { return method.iface != g.fn.defaultIface }); len(own) != 0 {
		found = own
	}
	if protocol := interfaceOf(site); protocol != "" {
		found = slices.DeleteFunc(slices.Clone(found), func(method boundMethod) bool { return !ownsProtocol(method, protocol) })
	}
	found = g.parameterBoundMethods(value, distinctBoundMethods(found))
	if len(found) == 0 && (g.implementsError(value) || extendsError(value)) && len(args) == 0 && len(explicit) == 0 {
		ret := valType{}
		if name == "message" {
			ret = stringType()
		} else if name == "cause" {
			ret = errorCauseType()
		}
		if ret.kind != kindVoid {
			found = append(found, boundMethod{iface: &ifaceLayout{className: errorClass}, method: ifaceMethod{name: name, ret: ret}})
		}
	}
	if len(found) > 0 {
		var err error
		if prepared == nil {
			var argTypes []valType
			argTypes, err = g.argTypes(found, args)
			if err == nil {
				found, err = filterInterfaceSpecializations(value, name, argTypes, explicit, g.structs, g.ifaces, g.subst, found)
			}
		}
		if err != nil {
			failure = err
		} else {
			for _, method := range found {
				actuals := completeCallArguments(method.method.params, args)
				if method.method.staticOnly && value.kind == kindInterface || !g.callableArgumentsMatch(method.method.params, actuals) {
					continue
				}
				bound := method
				receiver := methodReceiverType(value, method)
				params := append([]valType{receiver}, method.method.params...)
				ret := methodResultType(value, method)
				if !method.method.selfRet && carriesChosen(value) {
					ret = selfEvidenceResult(value, method)
				}
				shapes, generic := g.implementationCallableShapes(method, params)
				candidates = append(candidates, &callableCandidate{bound: &bound, params: params, ret: ret, generic: generic, patterns: shapes, arguments: actuals})
			}
		}
	}
	if !slices.ContainsFunc(candidates, func(c *callableCandidate) bool { return c.declaration != nil || c.bound != nil }) {
		addMethods(true) // of the unions value is a member of: less specific than its own
	}
	if followed, err := g.followedCandidate(value, name, args, candidates); err != nil {
		return nil, true, err
	} else if followed != nil && explicit == nil {
		return followed, true, nil
	}
	if len(candidates) == 0 {
		if opaqueMethodObligation(value, name) {
			return nil, true, g.fail(nil, "method %s needs runtime dispatch for conflicting captured interface implementations", name)
		}
		return nil, failure != nil, g.candidateFailure(failure, args)
	}
	if g.carrierMethodHidden(value, name, candidates) {
		return nil, false, nil
	}
	selected, err := g.selectCallable(candidates, name, function)
	return selected, true, err
}

// poolReceiver leaves out the unions of methods whose name a local function
// hides. `Shape.area(x)` names its method without the scope.
func (g *gen) poolReceiver(method *methodTarget, value valType, name, owner string, site []ast.Node) (valType, map[string]valType, bool) {
	if owner == "" && lexicalUFCSName(site) == "" {
		return g.anyReceiverView(method, value, name)
	}
	view, bound, matches := method.instanceBindings(value)
	if !matches && owner != "" {
		return g.memberReceiverView(method, value)
	}
	return view, bound, matches
}

// candidateFailure prefers an error inside an argument to the failure of a
// candidate that the call does not fit, such as an overload of another arity.
func (g *gen) candidateFailure(failure error, args []ast.Expression) error {
	if failure == nil {
		return nil
	}
	if cause := g.argumentCause(args); cause != nil {
		return cause
	}
	return failure
}

// literalReceiver is the receiver of a member call if it is an unsuffixed
// numeric literal.
func literalReceiver(site []ast.Node) ast.Expression {
	for _, node := range site {
		if member, ok := node.(*ast.MemberAccessExpression); ok && untypedInteger(member.Object) {
			return member.Object
		}
	}
	return nil
}

// UFCS supplies a receiver argument. A zero-parameter free function cannot
// enter that candidate pool or suppress an intrinsic member of the same name.
func hasFunctionReceiver(concrete, generic *fnSig) bool {
	for _, function := range functionGroup(concrete, generic) {
		if function.fn != nil && len(function.fn.Params) > 0 || function.fn == nil && len(function.params) > 0 {
			return true
		}
	}
	return false
}

func (g *gen) callableArgumentsMatch(params []valType, args []ast.Expression, allowOpen ...bool) bool {
	if len(params) != len(args) {
		return false
	}
	// A candidate may provide a context for an overloaded bound value or
	// partial call. Its tentative plan must not constrain the next candidate.
	savedPlans := g.partials
	g.partials = make(map[ast.Expression]*partialPlan, len(savedPlans))
	for expr, plan := range savedPlans {
		g.partials[expr] = plan
	}
	savedPipes := g.pipes
	savedGenerators := g.generators
	g.generators = make(map[*ast.IteratorLiteral]*generatorPlan, len(savedGenerators))
	for expr, plan := range savedGenerators {
		g.generators[expr] = plan
	}
	g.pipes = make(map[*ast.BinaryExpression]*pipePlan, len(savedPipes))
	for expr, plan := range savedPipes {
		g.pipes[expr] = plan
	}
	defer func() { g.partials, g.pipes, g.generators = savedPlans, savedPipes, savedGenerators }()
	search := g.openArgumentSearch
	open := search || len(allowOpen) != 0 && allowOpen[0]
	g.openArgumentSearch = false // calls inside the arguments search for themselves
	defer func() { g.openArgumentSearch = search }()
	var cause error
	var blamed ast.Expression
	for i, arg := range args {
		// Candidate exploration must not commit contextual lambda annotations.
		if lambda, ok := arg.(*ast.LambdaExpression); ok {
			copy := *lambda
			copy.Params = make([]*ast.FunctionParameter, len(lambda.Params))
			for j, param := range lambda.Params {
				if param != nil {
					p := *param
					copy.Params[j] = &p
				}
			}
			if err := g.noteExpectedLambda(&copy, params[i]); err != nil {
				cause, blamed = err, arg
				continue
			}
			arg = &copy
		}
		saved, hinted := g.hint, g.hinted
		g.hint, g.hinted = params[i], true
		typ, err := g.inferType(arg)
		g.hint, g.hinted = saved, hinted
		if err == nil && typ.kind == kindNever {
			continue
		}
		if lambda, ok := arg.(*ast.LambdaExpression); ok && err == nil {
			matches, bodyErr := g.lambdaBodyMatches(lambda, typ)
			if bodyErr == nil && !matches {
				return false
			}
			err = bodyErr
		}
		if err != nil {
			cause, blamed = err, arg
			continue
		}
		// `@` is no value to test at run time: it makes the call a function.
		placeholder := search && containsPlaceholder(arg)
		if open && !placeholder && (typ.kind == kindFieldValue || openFunctionFits(typ, params[i]) || search && typ.kind != kindFunc) {
			continue // The chosen contract emits a checked semantic projection.
		}
		if !g.assignable(typ, params[i]) || !argumentDictionariesMatch(typ, params[i], g.structs) {
			return false
		}
	}
	if cause != nil {
		g.noteArgumentCause(blamed, cause)
		return false
	}
	return true
}
