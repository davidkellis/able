package typechecker

import "able/interpreter-go/pkg/ast"

// A name that starts as nil (spec §5.1.2): `best := nil` declares a `?T`, where
// T is the type of the first value other than nil that is stored in it. The
// declaration comes first, so the type is found by checking the module again
// (later_types.go).

// nilDeclaration is the type of a name that `name := nil` declares here, or nil
// when nothing says it yet. It remembers the name for the values stored later.
func (c *Checker) nilDeclaration(env *Environment, s *ast.AssignmentExpression, ident *ast.Identifier) Type {
	if _, literal := s.Right.(*ast.NilLiteral); !literal || c.later == nil || ident == nil || ident.Name == "" || ident.Name == "_" || c.declaresPackageVariable(s) {
		return nil
	}
	if env.nilDeclarations == nil {
		env.nilDeclarations = map[string]openSource{}
	}
	env.nilDeclarations[ident.Name] = openSource{node: ident, context: c.context}
	later := c.laterType(ident, 0)
	if later == nil {
		return nil
	}
	typ := nullableOf(later.typ)
	if c.literalTypes != nil {
		c.literalTypes[ident] = LiteralType{File: c.nodeOrigins[ident], Type: typ}
	}
	return typ
}

// noteStoredValue notes what such a name is given.
func (c *Checker) noteStoredValue(env *Environment, name string, value ast.Expression, typ Type) {
	for owner := env; owner != nil; owner = owner.parent {
		if _, exists := owner.symbols[name]; exists {
			if source, open := owner.nilDeclarations[name]; open && !isVoidType(typ) && !isNilType(typ) {
				if nullable, ok := normalizeSpecialType(typ).(NullableType); ok {
					typ = nullable.Inner
				}
				c.noteLater(source, 0, typ, value)
			}
			return
		}
	}
}

// startsAsNil reports a name that waits for such a value.
func (e *Environment) startsAsNil(name string) bool {
	for owner := e; owner != nil; owner = owner.parent {
		if _, exists := owner.symbols[name]; exists {
			_, open := owner.nilDeclarations[name]
			return open
		}
	}
	return false
}
