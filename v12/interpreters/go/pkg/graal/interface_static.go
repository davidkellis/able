package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) staticInterfaceImpl(typeName, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (*fnSig, bool, error) {
	var layout *structLayout
	typ, typeErr := g.typeOf(ast.Ty(typeName))
	if typeErr == nil {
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
	var selected *fnSig
	var result valType
	for _, bound := range layout.methodImpls {
		if bound.method.name != name || !bound.method.static || !dictionaryAllows(typ, bound.iface) || g.outsideParameterBounds(typ, bound.iface) {
			continue
		}
		if len(typeArgs) != 0 {
			return nil, true, g.fail(at, "method %s does not take type arguments", name)
		}
		if len(args) != len(bound.method.params) {
			continue
		}
		if selected != nil {
			// A derived interface's impl carries its base's methods too
			// (`impl Number for i32` beside `impl Numeric for i32`); the same
			// function reached twice is not ambiguous.
			if selected == bound.sig {
				continue
			}
			return nil, true, g.fail(at, "static method %s is ambiguous", name)
		}
		selected, result = bound.sig, selfEvidenceResult(typ, bound)
	}
	if selected == nil {
		return nil, false, nil
	}
	if carriesNamed(result) && !selected.inferReturn {
		evident := *selected
		evident.ret = result
		return &evident, true, nil
	}
	return selected, true, nil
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
	if !carriesNamed(value) || method.sig == nil || method.sig.ReturnType == nil || method.owner == nil {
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
	if g.fn == nil || g.fn.defaultIface == nil || !g.hinted || layout == nil || layout.template == nil {
		return typ, layout
	}
	if name, arity := interfaceConstructor(g.fn.defaultIface); name != typeName || arity == 0 {
		return typ, layout
	}
	expected := implementationLayout(g.hint, g.structs)
	if expected == nil || expected == layout || expected.template != layout.template {
		return typ, layout
	}
	return g.hint, expected
}
