package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) staticInterfaceImpl(typeName, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (*fnSig, bool, error) {
	var layout *structLayout
	typ, typeErr := g.typeOf(ast.Ty(typeName))
	if typeErr == nil {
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
	var method ifaceMethod
	for _, bound := range layout.methodImpls {
		if bound.method.name != name || !bound.method.static || !dictionaryAllows(typ, bound.iface) {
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
		selected, method = bound.sig, bound.method
	}
	if selected == nil {
		return nil, false, nil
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
