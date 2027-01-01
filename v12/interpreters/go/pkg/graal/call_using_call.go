package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// A `using` clause selects for its call what a `using` declaration around only
// the call would (spec 10.3.5): besides the bounds of the callee, the method of
// receiver syntax and the implementations that arguments carry into parameters
// of interface type. The callee's node gets the scope; receiver and arguments
// are expressions of their own and keep theirs.

// openCallUsing gives the callee of a call with a clause the clause's scope.
func openCallUsing(call *ast.FunctionCall) {
	if call == nil || len(call.Using) == 0 || callUsingScope(call) != nil {
		return
	}
	designationRegionOf[call.Callee] = &designationScope{parent: designationRegionOf[call.Callee], names: call.Using, call: true}
}

// callUsingScope is the scope of the clause of the call at one of sites.
func callUsingScope(sites ...ast.Node) *designationScope {
	for _, site := range sites {
		if call, ok := site.(*ast.FunctionCall); ok && call != nil {
			site = call.Callee
		}
		if scope := designationRegionOf[site]; scope != nil && scope.call {
			return scope
		}
	}
	return nil
}

// inCallUsing has conversions use the clause of the call at one of sites until
// the returned call.
func (g *gen) inCallUsing(sites ...ast.Node) func() {
	scope := callUsingScope(sites...)
	if scope == nil {
		return func() {}
	}
	outer := g.region
	g.region = scope
	return func() { g.region = outer }
}

// emitArgument puts an argument for a parameter of type want on the stack, and
// gives its type and the node whose region its conversion belongs to.
func (g *gen) emitArgument(arg ast.Expression, want valType, call ast.Node) (valType, ast.Node, error) {
	if callUsingScope(call) == nil || !holdsInterface(want) {
		typ, err := g.emitExpected(arg, want)
		return typ, arg, err
	}
	if site, ok := call.(*ast.FunctionCall); ok {
		call = site.Callee
	}
	// The branches of `if` must not convert to the interface themselves.
	typ, err := g.emitExpr(arg)
	return typ, call, err
}

// usingMember gives the interface through which a clause of the member call
// selects the method called name of value, or "".
func (g *gen) usingMember(value valType, name string, call *ast.FunctionCall) (string, error) {
	if value.kind == kindInterface {
		return "", nil
	}
	selections, err := g.resolveCallUsing(call)
	if err != nil {
		return "", err
	}
	for _, selection := range selections {
		dictionary, err := g.usingDictionary(selection.impl, value)
		if err != nil {
			return "", err
		}
		if dictionary != nil && slices.ContainsFunc(dictionary.methods, func(method ifaceMethod) bool { return method.name == name && !method.staticOnly }) {
			return dictionary.name, nil
		}
	}
	return "", nil
}

// usingDictionary is the implementation for value, or nil.
func (g *gen) usingDictionary(impl *namedImplementation, value valType) (*ifaceLayout, error) {
	evidence := namedPrerequisiteEvidence(impl, value)
	if err := ensureNamedImplementation(impl, evidence, g.structs); err != nil {
		return nil, err
	}
	for _, dictionary := range impl.dictionaries {
		if unionTargetServes(implementationTarget(dictionary), evidence) && implementationEvidenceAllows(evidence, dictionary) {
			return dictionary, nil
		}
	}
	return nil, nil
}

// noteCarriedUsing marks the listed implementations that arguments carry into
// parameters of interface type.
func (g *gen) noteCarriedUsing(selections []callUsingSelection, params []valType, args []ast.Expression) error {
	for i, arg := range args {
		if i >= len(params) || !holdsInterface(params[i]) {
			continue
		}
		typ, err := g.inferType(arg)
		if err != nil || typ.kind == kindInterface {
			continue
		}
		for s := range selections {
			dictionary, err := g.usingDictionary(selections[s].impl, typ)
			if err != nil {
				return err
			}
			for _, member := range append(patternAlternatives(params[i]), params[i]) {
				if dictionary != nil && member.kind == kindInterface && interfaceProvides(dictionary, member.class) {
					selections[s].used = true
				}
			}
		}
	}
	return nil
}

// checkCarriedUsing reports a listed implementation that a callee without
// bounds does not use. The checker has done it for code that was checked.
func (g *gen) checkCarriedUsing(call *ast.FunctionCall, params []valType, args []ast.Expression) error {
	if !g.inDynamicRealm() {
		return nil
	}
	selections, err := g.resolveCallUsing(call)
	if err != nil {
		return err
	}
	if err := g.noteCarriedUsing(selections, params, args); err != nil {
		return err
	}
	if err := checkUnusedCallUsing(selections); err != nil {
		return g.fail(call.Using[0], "%v", err)
	}
	return nil
}

// checkInterfaceCallUsing is the same for a call of the interface method called
// name. The types in a generic receiver or argument may need a listed
// implementation as well, so only calls without those are judged.
func (g *gen) checkInterfaceCallUsing(call *ast.FunctionCall, name string, receiver ast.Expression, args []ast.Expression) error {
	if !g.inDynamicRealm() {
		return nil
	}
	selections, err := g.resolveCallUsing(call)
	if err != nil {
		return err
	}
	for i, arg := range append([]ast.Expression{receiver}, args...) {
		typ, err := g.inferType(arg)
		if err != nil || !withoutTypeArguments(typ) {
			return nil
		}
		for s := range selections {
			dictionary, err := g.usingDictionary(selections[s].impl, typ)
			if err != nil {
				return err
			}
			if dictionary != nil && (i > 0 || slices.ContainsFunc(dictionary.methods, func(method ifaceMethod) bool { return method.name == name })) {
				selections[s].used = true
			}
		}
	}
	if err := checkUnusedCallUsing(selections); err != nil {
		return g.fail(call.Using[0], "%v", err)
	}
	return nil
}

func withoutTypeArguments(typ valType) bool {
	switch typ.kind {
	case kindLong, kindWide, kindFloat, kindDouble, kindBool, kindString:
		return true
	case kindStruct:
		layout := allStructs[typ.class]
		return layout != nil && layout.template == nil
	}
	return false
}

// checkBoundUsing is the same for a generic callee, whose bounds have marked
// the selections they use.
func (g *gen) checkBoundUsing(selections []callUsingSelection, tmpl *fnSig, bound map[string]valType, call *ast.FunctionCall) error {
	if g.inDynamicRealm() {
		if signature, err := buildSpec(tmpl, bound, g.structs, g.ifaces, tmpl.jvm); err == nil {
			if err := g.noteCarriedUsing(selections, signature.params, call.Arguments); err != nil {
				return err
			}
		}
	} else {
		for i := range selections {
			selections[i].used = true // the checker reports one that is not
		}
	}
	return checkUnusedCallUsing(selections)
}

// emitLocalArgument passes an argument to a function of code loaded at run time
// that is known where it is called. What `using` selects there is attached
// before the value crosses to the function's own conversion, and so is the
// implementation that a union has: the value alone is one of its members.
func (g *gen) emitLocalArgument(local *fnSig, index int, call *ast.FunctionCall, want valType) (valType, valType, error) {
	arg := call.Arguments[index]
	if local == nil || index >= len(local.params) || !holdsInterface(local.params[index]) || g.region == nil && callUsingScope(call) == nil && !g.unionValue(arg) {
		return g.emitDynamicArgumentShape(arg, want)
	}
	param := local.params[index]
	typ, at, err := g.emitArgument(arg, param, call)
	if err != nil {
		return valType{}, valType{}, err
	}
	leave := g.inCallUsing(call)
	fits := typ.kind != kindFieldValue && g.assignable(typ, param)
	leave()
	if fits {
		if err := g.coerce(typ, param, at); err != nil {
			return valType{}, valType{}, err
		}
		typ = param
	}
	return fieldValueType(), typ, g.emitSemanticValue(typ)
}

func (g *gen) unionValue(expr ast.Expression) bool {
	typ, err := g.inferType(expr)
	return err == nil && typ.kind == kindUnion
}
