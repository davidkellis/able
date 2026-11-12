package graal

import "able/interpreter-go/pkg/ast"

// A re-export can expose both a type alias and its singleton value. Keep a
// type-qualified function in the type namespace; instance uses still resolve
// to the imported value, and lexical shadows retain ordinary receiver syntax.
func (r *bindingResolver) importedSingletonTypeFunction(member *ast.MemberAccessExpression) bool {
	owner, named := member.Object.(*ast.Identifier)
	name, method := member.Member.(*ast.Identifier)
	if !named || !method || member.Safe || activeGlobals == nil || activeGlobals.home == nil {
		return false
	}
	id := r.singletonGlobals[owner.Name]
	if id == "" || r.lookup(owner.Name) != id {
		return false
	}
	field := activeGlobals.byID[id]
	if field == nil || len(field.typ.dictionaries) != 0 {
		return false
	}
	for _, target := range methodTargets {
		if !target.static || target.fn.ID.Name != name.Name || !target.visible() {
			continue
		}
		if _, matches := target.receiverBindings(field.typ); matches {
			return true
		}
	}
	return false
}
