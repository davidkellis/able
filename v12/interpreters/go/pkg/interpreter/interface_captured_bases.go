package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

// Base obligations belong to the captured dictionary. Upcasting that view must
// not repeat implementation lookup in a consumer that cannot see private impls.
func (i *Interpreter) capturedInterfaceExtends(value *runtime.InterfaceValue, name string, args []ast.TypeExpression) bool {
	if value == nil || value.Interface == nil {
		return false
	}
	info, ok := i.getTypeInfoForValue(value.Underlying)
	if !ok {
		return false
	}
	self := i.cachedTypeExpressionFromInfo(info)
	active := map[string]bool{}
	var visit func(*runtime.InterfaceDefinitionValue, []ast.TypeExpression) bool
	visit = func(definition *runtime.InterfaceDefinitionValue, bound []ast.TypeExpression) bool {
		if definition == nil {
			return false
		}
		identity := interfaceDefinitionIdentity(definition)
		if identity == name && interfaceArgsEqual(i, bound, args) {
			return true
		}
		if active[identity] {
			return false
		}
		active[identity] = true
		defer delete(active, identity)
		for _, expression := range i.boundInterfaceBases(definition, self, bound) {
			base, ok := parseTypeExpression(expression)
			if ok && visit(i.interfaces[i.canonicalInterfaceName(base.name)], base.typeArgs) {
				return true
			}
		}
		return false
	}
	return visit(value.Interface, value.InterfaceArgs)
}
