package graal

import "able/interpreter-go/pkg/ast"

// Non-colliding wrapped fields need a checked dynamic use. Colliding calls
// select the stored callable first and use this raw type for fallback planning.
func (g *gen) fieldCallableType(receiver valType, member *ast.MemberAccessExpression, field valType) valType {
	view := g.dynamicCallableType(field)
	if view.same(field) {
		return field
	}
	name, named := member.Member.(*ast.Identifier)
	if !named {
		return view
	}
	methods, err := methodsNamed(receiver, name.Name, g.structs, g.ifaces, g.defaultInterfaceContext(receiver))
	if err != nil || len(methods) != 0 {
		return field
	}
	if generic, err := genericMethodsNamed(receiver, name.Name, g.structs, g.ifaces); err != nil || len(generic) != 0 {
		return field
	}
	for _, method := range methodTargetsNamed(name.Name) {
		if !method.static && g.methodSetVisible(method) {
			if _, _, matches := g.receiverView(method, receiver, name.Name); matches {
				return field
			}
		}
	}
	if local := lexicalUFCSName([]ast.Node{member}); local != "" {
		if typ, err := g.lexicalCallableType(local); err == nil {
			if typ.kind == kindPolyFunc {
				return field
			}
			if typ.kind == kindFunc {
				params := functionShape(typ).params
				if len(params) > 0 && g.assignable(receiver, params[0]) {
					return field
				}
			}
		}
	}
	function := freeFunctionName([]ast.Node{member}, name.Name)
	if hasFunctionReceiver(g.fns[function], g.generics[function]) {
		return field
	}
	return view
}
