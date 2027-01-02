package typechecker

import "able/interpreter-go/pkg/ast"

// noteStaticOwner keeps the type that a static call with only the name of a
// generic type makes (`State.pure(2)`, a `State i32 i32`), where the expected
// type gave a part of it (`put(1).bind { _ => State.pure(2) }`, spec 10.3.2).
// The compiler looks it up under the name where its own context has no type.
func (c *Checker) noteStaticOwner(expr ast.Expression, typ, expected Type) {
	call, ok := expr.(*ast.FunctionCall)
	if !ok || c.laterUseTypes == nil {
		return
	}
	member, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || member.Safe {
		return
	}
	owner, ok := member.Object.(*ast.Identifier)
	if !ok || owner == nil {
		return
	}
	made, arguments, ok := flattenAppliedType(typ)
	if !ok || len(arguments) < 2 || !sameConstructor(c.infer[owner], made) {
		return // With one argument, those of the call say what it is.
	}
	// The argument of a call is checked with what is known of its type first,
	// and then with the type that the whole call gives it.
	if c.typeUndetermined(typ) {
		if c.openStaticOwners == nil {
			c.openStaticOwners = map[*ast.Identifier]bool{}
		}
		c.openStaticOwners[owner] = true
	} else if c.openStaticOwners[owner] {
		c.laterUseTypes[owner] = typ
	}
}

// sameConstructor reports whether the two name one generic struct or union.
func sameConstructor(named, made Type) bool {
	switch named := named.(type) {
	case StructType:
		made, ok := made.(StructType)
		return ok && len(named.TypeParams) != 0 && named.StructName == made.StructName
	case UnionType:
		made, ok := made.(UnionType)
		return ok && len(named.TypeParams) != 0 && named.UnionName == made.UnionName
	}
	return false
}
