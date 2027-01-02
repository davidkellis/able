package typechecker

import (
	"maps"
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Functions with parameters that have no written type (spec 7.1.1). Such a
// body is compiled once for each kind of arguments that the function is called
// with, and it is checked the same way: at each call whose arguments have known
// types, as if those types were written. What fails is reported at the call,
// with a note at the place in the body; the call's result is the body's.

// maxUntypedCallDepth limits how deep such calls start one another: each level
// of `f(x) { f([x]) }` has new types.
const maxUntypedCallDepth = 24

// untypedFunctions is shared by the checkers of a program: the function may
// stand in another package than the call.
type untypedFunctions struct {
	owners map[*ast.FunctionDefinition]*Checker
	calls  map[untypedCall]*untypedCallCheck
	blocks map[*ast.FunctionDefinition]*ast.MethodsDefinition // of the methods among them
	locals map[*ast.FunctionDefinition]*Environment           // of the functions in a block
	// placed has the errors of a body that no call causes, by their place.
	placed map[*ast.FunctionDefinition]map[ast.Node]bool
	depth  int
	// instances has the facts of the checked bodies for the compiler.
	instances map[untypedCall]*UntypedInstance
	// unsettled counts the results used before they were known.
	unsettled int
	// trial is set while results are inferred: nothing found then is final.
	trial bool
	// The functions with type parameters, their calls, and what checking a
	// body for the types of a call found (generic_callers.go).
	generics      map[*ast.FunctionDefinition]genericOwner
	openCallers   map[*ast.FunctionDefinition]*dependentCalls
	genericCalls  []*genericCall
	genericChecks map[untypedCall]*Diagnostic
	// constructorNeeds are those of bodies with constructor parameters.
	constructorNeeds map[*ast.FunctionDefinition][]constructorNeed
	// openParams are the parameters of the next body that take open values
	// (later_use_places.go).
	openParams map[int]Type
}

func newUntypedFunctions() *untypedFunctions {
	return &untypedFunctions{owners: map[*ast.FunctionDefinition]*Checker{}, calls: map[untypedCall]*untypedCallCheck{}, blocks: map[*ast.FunctionDefinition]*ast.MethodsDefinition{}, locals: map[*ast.FunctionDefinition]*Environment{}, instances: map[untypedCall]*UntypedInstance{}, placed: map[*ast.FunctionDefinition]map[ast.Node]bool{},
		generics: map[*ast.FunctionDefinition]genericOwner{}, openCallers: map[*ast.FunctionDefinition]*dependentCalls{}, genericChecks: map[untypedCall]*Diagnostic{}, constructorNeeds: map[*ast.FunctionDefinition][]constructorNeed{}}
}

type untypedCall struct {
	def   *ast.FunctionDefinition
	types string
}

type untypedCallCheck struct {
	running bool
	result  Type
	failure *Diagnostic
}

// noteUntypedFunctions records where the bodies of the module's functions with
// untyped parameters are checked.
func (c *Checker) noteUntypedFunctions(module *ast.Module) {
	note := func(def *ast.FunctionDefinition) {
		if def != nil && def.Body != nil && slices.ContainsFunc(def.Params, untypedFunctionParameter) {
			c.untyped.owners[def] = c
		}
	}
	for _, statement := range module.Body {
		switch statement := statement.(type) {
		case *ast.FunctionDefinition:
			note(statement)
		case *ast.MethodsDefinition:
			for _, method := range statement.Definitions {
				note(method)
				c.untyped.blocks[method] = statement
			}
		}
	}
}

// noteLocalUntypedFunctions does it for the functions declared in a block.
func (c *Checker) noteLocalUntypedFunctions(env *Environment, block *ast.BlockExpression) {
	if c.untyped == nil {
		return
	}
	for _, statement := range block.Body {
		def, ok := statement.(*ast.FunctionDefinition)
		if ok && def != nil && def.Body != nil && slices.ContainsFunc(def.Params, untypedFunctionParameter) {
			c.untyped.locals[def] = env
			for call := range c.untyped.calls {
				if call.def == def {
					delete(c.untyped.calls, call) // what it captures may have other types
				}
			}
			delete(c.untyped.placed, def)
		}
	}
}

// untypedOwner is the checker that knows what def's body sees.
func (c *Checker) untypedOwner(def *ast.FunctionDefinition) *Checker {
	if c.untyped == nil || def == nil {
		return nil
	}
	if env := c.untyped.locals[def]; env != nil {
		for name := range referencedNames(def.Body) {
			for i := range c.pendingLocals {
				if local := &c.pendingLocals[i]; local.name == name && !local.resolved {
					return nil // a use in the body does not say what the local holds
				}
			}
		}
		return c
	}
	return c.untyped.owners[def]
}

func untypedFunctionParameter(param *ast.FunctionParameter) bool {
	if param == nil || param.ParamType != nil {
		return false
	}
	_, typed := param.Name.(*ast.TypedPattern)
	return !typed
}

// checkUntypedCall checks the body of def for the types of call's arguments.
// params are the callee's parameters as the call sees them, without a receiver.
func (c *Checker) checkUntypedCall(env *Environment, call *ast.FunctionCall, def *ast.FunctionDefinition, params, argTypes []Type, result Type) ([]Diagnostic, Type) {
	owner := c.untypedOwner(def)
	if owner == nil || len(argTypes) != len(params) {
		return nil, result
	}
	sig, enter, ok := owner.untypedSignature(def)
	if !ok {
		return nil, result
	}
	offset := len(sig.Params) - len(params)
	if offset < 0 || offset > 1 {
		return nil, result
	}
	given := argTypes
	if offset == 1 {
		receiver := Type(UnknownType{})
		if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
			receiver, _ = c.infer.get(member.Object)
		}
		given = append([]Type{receiver}, argTypes...)
	}
	sig.Params = slices.Clone(sig.Params)
	c.narrowUntypedArguments(env, call, owner, def, sig, enter, given, offset)
	known, open := false, false
	var with, key []string
	bound := c.receiverBinding(owner, def, given[:offset])
	if bound != nil {
		sig, enter = bound.signature(sig), nil
		key = append(key, typeName(bound.self))
	}
	if diags := c.typeCallbacks(env, call, owner, def, sig, enter, given, offset, bound); hasErrors(diags) {
		return diags, result
	}
	shift := len(sig.Params) - len(def.Params) // the receiver of `fn #name`
	for i, param := range def.Params {
		if !untypedFunctionParameter(param) {
			continue
		}
		typ := settleInferredReturn(given[i+shift])
		if openCallback(typ) {
			with = nil
			known, open = true, true
			sig.Params[i+shift] = typ
			key = append(key, openCallbackKey)
			continue
		}
		if typ == nil || isUnknownType(typ) || c.mentionsOpenType(typ) {
			key = append(key, "_")
			c.noteDependentCall(call, def, nil)
			continue
		}
		known = true
		open = open || containsUnknownType(typ) || typeMentionsUnknown(typ)
		sig.Params[i+shift] = typ
		key = append(key, typeName(typ))
		if name, ok := param.Name.(*ast.Identifier); ok {
			with = append(with, name.Name+": "+formatType(typ))
		}
	}
	if !known {
		return nil, result
	}
	if open && !slices.Contains(key, openCallbackKey) {
		key = append(key, openCallbackKey) // the same for what is not known inside a type
	}
	check := c.untypedBodyCheck(owner, call, def, sig, enter, strings.Join(key, "; "), bound)
	if check.failure != nil {
		if open || bound == nil && owner.hasTypeParameters(def) {
			return nil, result // the body's types are not all known here; the build checks them
		}
		failure := *check.failure
		cause := failure.cause
		failure.Message = "typechecker: " + ast.ExpressionLabel(call) + ": " + cause
		note := "in " + defName(def) + ", with " + strings.Join(with, ", ")
		if len(with) == 0 {
			note = "in " + defName(def)
		}
		failure.Notes = append(slices.Clone(failure.Notes), DiagnosticNote{Node: failure.Node, Path: owner.nodeOrigins[failure.Node], Message: note})
		failure.Node = call
		return []Diagnostic{failure}, result
	}
	if def.ReturnType == nil && check.result != nil && (openFunctionType(check.result) || !containsUnknownType(check.result) && !c.mentionsOpenType(check.result)) {
		return nil, check.result
	}
	if block := c.untyped.blocks[def]; block != nil && offset == 0 && def.ReturnType == nil && check.result != nil && !containsUnknownType(check.result) {
		if names := owner.parametersOf(block); typeMentionsParameters(check.result, names) {
			// Later uses say what the method leaves open of its own type.
			open := map[string]Type{}
			for name := range names {
				open[name] = UnknownType{}
			}
			return nil, substituteType(check.result, open)
		}
	}
	return nil, result
}

// parametersOf are the type parameters of a methods block.
func (c *Checker) parametersOf(block *ast.MethodsDefinition) map[string]bool {
	names := map[string]bool{}
	for i := range c.methodSets {
		if spec := &c.methodSets[i]; spec.Definition == block {
			for _, param := range spec.TypeParams {
				names[param.Name] = true
			}
		}
	}
	return names
}

// receiverBinding has the types that the method set's type parameters stand for
// at a call, if its receiver says them all: `t.walk(f)` with `t: Tree i32`
// checks the body of walk with T = i32.
func (c *Checker) receiverBinding(owner *Checker, def *ast.FunctionDefinition, receiver []Type) *boundParameters {
	block := c.untyped.blocks[def]
	if len(receiver) == 0 || block == nil || len(def.GenericParams) != 0 {
		return nil
	}
	for i := range owner.methodSets {
		spec := &owner.methodSets[i]
		if spec.Definition != block || len(spec.TypeParams) == 0 {
			continue
		}
		bound := map[string]Type{}
		if given := receiver[0]; given != nil {
			c.inferTypeArguments(spec.Target, given, bound, nil, -1)
		}
		for _, param := range spec.TypeParams {
			typ := settleInferredReturn(bound[param.Name])
			if typ == nil || c.mentionsOpenType(typ) || containsUnknownType(typ) || typeMentionsUnknown(typ) {
				return nil
			}
			bound[param.Name] = typ
		}
		return &boundParameters{types: bound, self: substituteType(spec.Target, bound)}
	}
	return nil
}

// signature is sig with these types for its type parameters.
func (b *boundParameters) signature(sig FunctionType) FunctionType {
	sig = substituteFunctionType(sig, b.types)
	sig.TypeParams, sig.Where, sig.Obligations = nil, nil, nil
	return sig
}

// hasTypeParameters reports written type parameters that def's body sees. They
// stand for one type at each call, which the check of the body does not know.
func (c *Checker) hasTypeParameters(def *ast.FunctionDefinition) bool {
	if len(def.GenericParams) != 0 {
		return true
	}
	block := c.untyped.blocks[def]
	if block == nil {
		return false
	}
	for i := range c.methodSets {
		if spec := &c.methodSets[i]; spec.Definition == block {
			return len(spec.TypeParams) != 0
		}
	}
	return false
}

// mentionsOpenType reports a type that is not yet, or not here, a definite one:
// the caller's own type parameter stands for several.
func (c *Checker) mentionsOpenType(typ Type) bool {
	return typeMentionsParameters(typ, map[string]bool{anyParameter: true}) || c.typeUndetermined(typ)
}

func (c *Checker) untypedSignature(def *ast.FunctionDefinition) (FunctionType, func(), bool) {
	if owner := c.untyped.blocks[def]; owner != nil {
		return c.methodSignature(def, owner)
	}
	if c.untyped.locals[def] != nil {
		return c.localFunctionSignature(def), nil, true
	}
	if sig, ok := c.functionDecls[def]; ok {
		return sig, nil, true
	}
	return FunctionType{}, nil, false
}

// untypedBodyCheck checks def's body against sig, once for each list of types.
// A call of itself with the same types has the result found so far, until the
// result no longer grows (spec 7.1.1).
func (c *Checker) untypedBodyCheck(owner *Checker, call *ast.FunctionCall, def *ast.FunctionDefinition, sig FunctionType, enter func(), types string, bound *boundParameters) *untypedCallCheck {
	site := functionContext(call, c.context)
	context := functionContext(def, types)
	if strings.Contains(types, openCallbackKey) {
		context, site = site, ""
	}
	shared := c.untyped
	key := untypedCall{def, types}
	if check := shared.calls[key]; check != nil {
		if check.running {
			shared.unsettled++
		}
		return check
	}
	check := &untypedCallCheck{result: UnknownType{}}
	if shared.depth >= maxUntypedCallDepth {
		shared.unsettled++
		return check
	}
	check.running = true
	shared.calls[key] = check
	shared.depth++
	before := shared.unsettled
	var diags []Diagnostic
	var facts *Checker
	for range extraReturnInferencePasses {
		unsettled := shared.unsettled
		var result Type
		diags, result, facts = c.untypedBodyPass(owner, def, sig, enter, context, site, bound)
		next := settleInferredReturn(buildUnionType(check.result, result))
		if isUnknownType(check.result) {
			next = settleInferredReturn(result)
		}
		if shared.unsettled == unsettled || sameInferredReturn(check.result, next) {
			check.result = next
			break
		}
		check.result = next
	}
	shared.depth--
	check.running = false
	if shared.unsettled != before && shared.depth > 0 || shared.trial || strings.Contains(types, openCallbackKey) {
		delete(shared.calls, key) // the result may depend on one that is not known yet
	}
	diags = slices.DeleteFunc(diags, func(diag Diagnostic) bool { return diag.Severity == SeverityWarning })
	if len(diags) != 0 {
		own := c.untypedOwnErrors(owner, def)
		for _, diag := range diags {
			if !own[diag.Node] {
				if diag.cause == "" {
					diag.cause = strings.TrimPrefix(diag.Message, "typechecker: ")
				}
				check.failure = &diag
				break
			}
		}
	}
	if check.failure == nil && !shared.trial {
		shared.instances[key] = facts.untypedInstance(def, sig, check.result)
	}
	return check
}

// untypedOwnErrors are the places of the errors that the body has for any
// arguments: they are reported there.
func (c *Checker) untypedOwnErrors(owner *Checker, def *ast.FunctionDefinition) map[ast.Node]bool {
	if placed := c.untyped.placed[def]; placed != nil {
		return placed
	}
	placed := map[ast.Node]bool{}
	c.untyped.placed[def] = placed // the body may call itself
	if sig, enter, ok := owner.untypedSignature(def); ok {
		tentative := c.tentative
		c.tentative = true
		diags, _, _ := c.untypedBodyPass(owner, def, sig, enter, "", "", nil)
		c.tentative = tentative
		for _, diag := range diags {
			placed[diag.Node] = true
		}
	}
	return placed
}

func (c *Checker) untypedBodyPass(owner *Checker, def *ast.FunctionDefinition, sig FunctionType, enter func(), context, site string, bound *boundParameters) ([]Diagnostic, Type, *Checker) {
	open := c.untyped.openParams
	diags, result, facts := c.untypedBodyPassAs(owner, def, sig, enter, context, site, bound, UnknownType{})
	if block := c.untyped.blocks[def]; block != nil && def.ReturnType == nil && !isUnknownType(result) {
		target := facts.ownTarget(block)
		if bound != nil {
			target = bound.self
		}
		if enter != nil {
			enter()
			defer owner.popConstraintScope()
		}
		owner.pushConstraintScope(sig.TypeParams, nil) // its own parameters are not open
		defer owner.popConstraintScope()
		if own := owner.withOwnArguments(result, target); target != nil && !sameInferredReturn(own, result) {
			c.untyped.openParams = open
			return c.untypedBodyPassAs(owner, def, sig, enter, context, site, bound, own)
		}
	}
	return diags, result, facts
}

// untypedBodyPassAs is one check with the result type own, if it is known.
func (c *Checker) untypedBodyPassAs(owner *Checker, def *ast.FunctionDefinition, sig FunctionType, enter func(), context, site string, bound *boundParameters, own Type) ([]Diagnostic, Type, *Checker) {
	saved := saveCallAnnotations(def)
	defer saved.restore()
	s := owner.speculativeChecker()
	s.untyped = c.untyped
	s.later, s.tentative = c.later, c.tentative
	s.context, s.siteContext = context, site
	s.oneCallsBody, s.boundParams = true, bound
	s.bodyResults = map[*ast.FunctionDefinition]Type{}
	s.returnTypeStack, s.propagatedFailureStack, s.functionGenericStack, s.breakTargets, s.openValues = nil, nil, nil, nil, nil
	s.rescueDepth, s.taskBodyDepth, s.generatorFrame, s.deferredDepth = 0, 0, 0, 0
	s.receiverless = ""
	env := c.untyped.locals[def]
	if env == nil {
		env = owner.moduleEnv
		s.constraintStack = nil
		s.designations = s.topLevelDesignationsFor(s.fileDesignations, def)
	}
	if owner := c.untyped.blocks[def]; owner != nil {
		s.designations = s.topLevelDesignationsFor(s.fileDesignations, owner)
	}
	if owner != c {
		s.addImplementationsOf(c)
	}
	sig.Return = own
	if def.ReturnType != nil {
		if declared, _, ok := owner.untypedSignature(def); ok {
			sig.Return = declared.Return
			if bound != nil {
				sig.Return = substituteType(declared.Return, bound.types)
			}
		}
	}
	if enter != nil {
		// enter pushes onto the owner's stack, which this check does not see.
		enter()
		s.constraintStack = append(s.constraintStack, owner.constraintStack[len(owner.constraintStack)-1])
		owner.popConstraintScope()
	}
	pending, obligations, locals := len(s.pendingDiagnostics), len(s.obligations), len(s.pendingLocals)
	bodyEnv := env.Extend()
	sig = bindShorthandSelf(bodyEnv, def, sig)
	if bound == nil {
		s.pushFunctionGenericContext(def)
	} else if bound.self != nil {
		s.bodySelf = &bodySelfTypes{self: bound.self, constructor: bound.self}
	}
	open := c.untyped.openParams
	c.untyped.openParams = nil // of this body only
	s.bindOpenParams(bodyEnv, def, open)
	diags := s.checkFunctionBodyWithSignature(nil, bodyEnv, def, sig)
	s.readOpenParams(def, open, locals)
	diags = slices.DeleteFunc(diags, func(diag Diagnostic) bool { return diag.thisType })
	diags = append(diags, s.undeterminedLocalDiagnostics(locals)...)
	diags = append(diags, s.pendingDiagnostics[pending:]...)
	if !hasErrors(diags) {
		diags = append(diags, s.evaluateObligations(s.obligations[obligations:])...)
	}
	result := s.bodyResults[def]
	if result == nil {
		result = own
	}
	return diags, result, s
}

// addImplementationsOf makes what the calling package implements known to a
// body in another one: the values come from there.
func (c *Checker) addImplementationsOf(caller *Checker) {
	impls := map[*ast.ImplementationDefinition]bool{}
	for _, impl := range c.implementations {
		impls[impl.Definition] = true
	}
	for _, impl := range caller.implementations {
		if impl.Definition != nil && !impls[impl.Definition] {
			c.implementations = append(c.implementations, impl)
		}
	}
	sets := map[*ast.MethodsDefinition]bool{}
	for _, set := range c.methodSets {
		sets[set.Definition] = true
	}
	for _, set := range caller.methodSets {
		if set.Definition != nil && !sets[set.Definition] {
			c.methodSets = append(c.methodSets, set)
		}
	}
	c.constraintProofs = maps.Clone(c.constraintProofs)
	clear(c.constraintProofs)
}

// undeterminedBodyLocals is undeterminedLocalDiagnostics for a function's own
// locals: what an untyped parameter says about them is known at the calls only.
func (c *Checker) undeterminedBodyLocals(def *ast.FunctionDefinition, mark int) []Diagnostic {
	diags := c.undeterminedLocalDiagnostics(mark)
	if def != nil && slices.ContainsFunc(def.Params, untypedFunctionParameter) {
		return nil
	}
	return diags
}
