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
	if layout == nil {
		return nil, false, nil
	}
	var selected *fnSig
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
		selected = bound.sig
	}
	if selected == nil {
		return nil, false, nil
	}
	return selected, true, nil
}
