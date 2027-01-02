package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

// staticInterfaceImpl is the static method of an interface that typeName's
// implementation supplies. The expected type completes a qualifier without
// arguments where the call's arguments convert to it, and they do otherwise.
func (g *gen) staticInterfaceImpl(typeName, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (*fnSig, bool, error) {
	if owner := g.subst[typeName]; owner.kind == kindConstructor {
		owners := g.constructorStaticOwner(owner.constructor, name, args)
		for i := range owners {
			sig, found, err := g.staticImplementation(typeName, &owners[i], name, args, typeArgs, at)
			if i == len(owners)-1 || found && err == nil && g.callableArgumentsMatch(sig.params, args) {
				return sig, found, err
			}
		}
		return nil, false, nil
	}
	if _, err := g.typeOf(ast.Ty(typeName)); err == nil {
		return g.staticImplementation(typeName, nil, name, args, typeArgs, at)
	}
	if self, ok := g.hintedStaticOwner(typeName); ok {
		sig, found, err := g.staticImplementation(typeName, &self, name, args, typeArgs, at)
		if !found || err != nil || g.callableArgumentsMatch(sig.params, args) {
			return sig, found, err
		}
		if given, ok := g.argumentStaticOwner(typeName, name, args); ok {
			return g.staticImplementation(typeName, &given, name, args, typeArgs, at)
		}
		return sig, found, err
	}
	if self, ok := g.argumentStaticOwner(typeName, name, args); ok {
		return g.staticImplementation(typeName, &self, name, args, typeArgs, at)
	}
	if self, ok := g.checkedStaticOwner(at); ok {
		return g.staticImplementation(typeName, &self, name, args, typeArgs, at)
	}
	return g.staticImplementation(typeName, nil, name, args, typeArgs, at)
}

func (g *gen) staticImplementation(typeName string, owner *valType, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (*fnSig, bool, error) {
	var layout *structLayout
	typ, typeErr := g.typeOf(ast.Ty(typeName))
	if owner != nil {
		typ, typeErr, layout = *owner, nil, implementationLayout(*owner, g.structs)
	} else if typeErr == nil {
		typ = g.designatedValue(at, typ)
		layout = implementationLayout(typ, g.structs)
	} else {
		layout = g.namedStruct(typeName)
	}
	if typeErr == nil {
		typ, layout = g.constructorStaticTarget(typeName, typ, layout)
	}
	if layout == nil {
		return nil, false, nil
	}
	// In a default body, Self is known through the interface: its own static
	// methods come before a same-named one of another interface.
	own := func(bound boundMethod) bool { return bound.method.name == name }
	if receiver, bounded := g.boundReceiver([]ast.Node{at}, typ); bounded {
		own = func(bound boundMethod) bool {
			return bound.method.declaredName() == name && slices.Contains(receiver.Interfaces, boundMethodOwner(bound))
		}
	}
	if typeName == "Self" && g.fn != nil && g.fn.defaultIface != nil {
		provided := func(bound boundMethod) bool {
			return bound.iface != nil && interfaceProvides(g.fn.defaultIface, bound.iface.className) && g.seenInDefaultBody(bound.method, name)
		}
		for _, bound := range layout.methodImpls {
			if bound.method.static && provided(bound) {
				own = provided
				break
			}
		}
	}
	var templates []ifaceMethod
	for _, impl := range layout.genericImpls {
		if impl.method.static && own(boundMethod{iface: impl.via, method: impl.method}) && dictionaryAllows(typ, impl.via) {
			templates = append(templates, impl.method)
		}
	}
	instances, err := g.prepareGenericMethods(templates, typ, args, typeArgs)
	if err != nil {
		return nil, true, g.fail(at, "%v", err)
	}
	var selected *fnSig
	var result valType
	var method ifaceMethod
	var chosen, rival *ifaceLayout
	named := slices.DeleteFunc(slices.Clone(layout.methodImpls), func(bound boundMethod) bool {
		return !bound.method.static || !own(bound) || !dictionaryAllows(typ, bound.iface) || g.outsideParameterBounds(typ, bound.iface)
	})
	for _, bound := range withoutReplaced(named, func(bound boundMethod) ifaceMethod { return bound.method }) {
		if generic := bound.method.specialization; generic != "" && !instances[generic] {
			continue
		} else if len(typeArgs) != 0 && generic == "" {
			return nil, true, g.fail(at, "method %s does not take type arguments", name)
		}
		if len(args) != len(bound.method.params) {
			continue
		}
		if selected != nil {
			// A derived interface's impl carries its base's methods too
			// (`impl Number for i32` beside `impl Numeric for i32`); the same
			// function reached twice is not ambiguous.
			if selected == bound.sig || selected.fn != nil && bound.sig.fn != nil && selected.fn.Body == bound.sig.fn.Body {
				continue
			}
			// `impl Make for Array T` comes before `impl Make for T` (spec 10.2.5).
			if !sameMethodInterface(method.owner, bound.method.owner) {
				return nil, true, g.fail(at, "static method %s is ambiguous", name)
			}
			if implementationMoreSpecific(chosen, bound.iface) {
				continue
			}
			if !implementationMoreSpecific(bound.iface, chosen) {
				rival = bound.iface
				continue
			}
		}
		selected, result, method, chosen = bound.sig, selfEvidenceResult(typ, bound), bound.method, bound.iface
	}
	if selected == nil {
		return nil, false, nil
	}
	if rival != nil && !implementationMoreSpecific(chosen, rival) {
		return nil, true, g.fail(at, "static method %s is ambiguous", name)
	}
	if carriesChosen(result) && !selected.inferReturn {
		evident := *selected
		evident.ret = result
		return &evident, true, nil
	}
	return g.staticSelfEvidence(selected, method, typ), true, nil
}

// staticSelfEvidence types a static method's result with the implementations
// its caller chose for Self, so `T.zero() + x` finds T's Add even where only
// the type argument's own package can see it.
func (g *gen) staticSelfEvidence(sig *fnSig, method ifaceMethod, self valType) *fnSig {
	if len(self.dictionaries) == 0 {
		return sig
	}
	concrete, err := concreteInterfaceMethod(method, self, g.structs, g.ifaces, sig.subst)
	if err != nil || !concrete.ret.same(sig.ret) {
		return sig
	}
	typed := *sig
	typed.ret = concrete.ret
	return &typed
}

// selfEvidenceResult is a bound method's result with the receiver type's
// named implementations at each Self: `T.id()` and the elements of an
// `Array Self` have type T, so T's bounds still hold for them.
func selfEvidenceResult(value valType, bound boundMethod) valType {
	method := bound.method
	ret := method.ret
	if bound.sig != nil {
		ret = bound.sig.ret
	}
	if !carriesChosen(value) || method.sig == nil || method.sig.ReturnType == nil || method.owner == nil {
		return ret
	}
	structs, ifaces := allStructs, allIfaces
	if home := method.owner.home; home != nil {
		structs, ifaces = home.structs, home.ifaces
	}
	evident, err := resolveTypeEnv(method.sig.ReturnType, structs, ifaces,
		interfaceSelfBindings(method.owner, value, mergeSubst(method.ifaceSubst, method.methodSubst)))
	if err != nil || !evident.same(ret) {
		return ret
	}
	return evident
}

// constructorStaticTarget applies the implementing type constructor of an
// interface default body. In `interface Enumerable A for C _`, `C` names the
// constructor, not Self: `acc: C B := C.default()` calls the implementation
// for the expected `C B`, which differs from Self (`C A`) when B is not A.
func (g *gen) constructorStaticTarget(typeName string, typ valType, layout *structLayout) (valType, *structLayout) {
	if g.fn == nil || g.fn.defaultIface == nil || !g.hinted || layout == nil {
		return typ, layout
	}
	if name, arity := interfaceConstructor(g.fn.defaultIface); name != typeName || arity == 0 {
		return typ, layout
	}
	expected := implementationLayout(g.hint, g.structs)
	arrays := typ.kind == kindArray && g.hint.kind == kindArray // no template
	if expected == nil || expected == layout || !arrays && (layout.template == nil || expected.template != layout.template) {
		return typ, layout
	}
	return g.hint, expected
}

// hintedStaticOwner completes a generic qualifier written without arguments
// from the expected type: in `p: Pair i32 String := Pair.default()`, `Pair` is
// `Pair i32 String`.
// checkedStaticOwner is the type that the checker found for a static call with
// only the name of a type, where the context here gives a part of it.
func (g *gen) checkedStaticOwner(at ast.Node) (valType, bool) {
	member, ok := at.(*ast.MemberAccessExpression)
	if !ok {
		return valType{}, false
	}
	owner, ok := member.Object.(*ast.Identifier)
	if !ok || owner == nil {
		return valType{}, false
	}
	if typ, ok := g.laterUseContext(owner); ok {
		return typ, true
	}
	return g.loadedLaterUse(owner)
}

func (g *gen) hintedStaticOwner(owner string) (valType, bool) {
	if !g.hinted {
		return valType{}, false
	}
	names := factoryQualifierParameters(owner)
	structs, ifaces := g.structs, g.ifaces
	if definition, copied := g.definitionFactoryTarget(owner); copied {
		// An imported type is known here by its value; its own package names it.
		var home *pkgScope
		if names = definition.parameters(); definition.structure != nil {
			owner, home = definition.structure.name, definition.structure.home
		} else {
			owner, home = definition.union.name, definition.union.home
		}
		if home != nil {
			previous := currentTypes()
			defer previous.activate()
			home.types.activate()
			structs, ifaces = home.structs, home.ifaces
		}
	}
	if len(names) == 0 {
		return valType{}, false
	}
	args, params := make([]ast.TypeExpression, len(names)), map[string]bool{}
	for i, name := range names {
		args[i], params[name] = ast.Ty(name), true
	}
	pattern := &ast.GenericTypeExpression{Base: ast.Ty(owner), Arguments: args}
	matches := func(value valType) bool {
		return bindTypeExpr(pattern, value, map[string]valType{}, params, structs, ifaces, nil) == nil
	}
	hint := g.staticHint()
	if matches(hint) {
		return hint, true
	}
	if !comparisonOutcome(hint) {
		return valType{}, false
	}
	var self valType
	found := false
	for _, member := range patternAlternatives(hint) {
		if member.kind == kindNil || !matches(member) {
			continue
		}
		if found {
			return valType{}, false
		}
		self, found = member, true
	}
	return self, found
}
