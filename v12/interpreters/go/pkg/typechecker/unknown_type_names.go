package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// builtinTypeNames resolve without a declaration (resolveTypeReference).
var builtinTypeNames = map[string]bool{
	"IoHandle": true, "ProcHandle": true, "bool": true, "string": true, "String": true,
	"char": true, "nil": true, "void": true, "Self": true, "_": true, "Error": true,
	"i8": true, "i16": true, "i32": true, "i64": true, "i128": true, "isize": true,
	"u8": true, "u16": true, "u32": true, "u64": true, "u128": true, "usize": true,
	"f32": true, "f64": true,
}

// unknownTypeNameDiagnostics reports names in a body annotation (a binding,
// pattern or cast type) that name no type. A free name in a signature is an
// inferred type parameter (spec 7.1.5), but nothing binds one in a body.
func (c *Checker) unknownTypeNameDiagnostics(env *Environment, annotation ast.TypeExpression) []Diagnostic {
	if annotation == nil {
		return nil
	}
	var diags []Diagnostic
	ast.Walk(annotation, func(node ast.Node) bool {
		simple, ok := node.(*ast.SimpleTypeExpression)
		if !ok || simple == nil || simple.Name == nil || c.reportedUnknownTypes[simple] || c.typeNameKnown(env, simple.Name.Name) {
			return true
		}
		if c.reportedUnknownTypes == nil {
			c.reportedUnknownTypes = map[*ast.SimpleTypeExpression]bool{}
		}
		c.reportedUnknownTypes[simple] = true // patterns can be bound more than once
		diags = append(diags, Diagnostic{Message: fmt.Sprintf("typechecker: unknown type '%s'", simple.Name.Name), Node: simple})
		return true
	})
	return diags
}

func (c *Checker) typeNameKnown(env *Environment, name string) bool {
	if name == "" || builtinTypeNames[name] || c.bodySelf.named(name) || c.typeParamInScope(name) {
		return true
	}
	if _, ok := builtinTypeArgumentArity[name]; ok {
		return true
	}
	if _, ok := c.lookupTypeName(name); ok {
		return true
	}
	_, ok := lookupTypeNameIn(env, name)
	return ok
}
