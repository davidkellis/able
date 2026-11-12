package graal

import "able/interpreter-go/pkg/ast"

// Namespace qualifiers refer to the already imported type identity. Resolve
// them before value inference, which must never evaluate a package as a value.
// Lexically bound objects retain ordinary field and method access.
func (r *bindingResolver) namespaceType(expression *ast.Expression, member *ast.MemberAccessExpression) error {
	object, ok := member.Object.(*ast.Identifier)
	name, named := member.Member.(*ast.Identifier)
	if !ok || !named || member.Safe || r.lookup(object.Name) != "" || activeGlobals == nil || activeGlobals.home == nil {
		return nil
	}
	scope := activeGlobals.home.aliases[object.Name]
	if scope == nil {
		return nil
	}
	types := scope.types
	if scope.structs[name.Name] == nil && types.structTemplates[name.Name] == nil &&
		types.unions[name.Name] == nil && types.unionTemplates[name.Name] == nil &&
		types.aliases[name.Name] == nil && types.aliasTemplates[name.Name] == nil {
		return nil
	}
	if scope.private[name.Name] {
		return r.fail(member, name.Name+" is private in "+scope.full)
	}
	if types.globals != nil && types.globals.byName[name.Name] != nil {
		return nil
	}
	id := ast.ID(object.Name + "." + name.Name)
	inheritSyntaxSource(member, id)
	*expression = id
	return nil
}
