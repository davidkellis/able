package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// typeNameValueDiagnostics rejects a type's name where a value is needed.
// Only a struct without fields is its own value (§4.5.1). A type name is
// also written as the receiver of a static member, and a package may bind it
// to another name (`HashMap := KernelHashMap`), which is an ordinary binding.
func (c *Checker) typeNameValueDiagnostics(env *Environment, ident *ast.Identifier, typ Type) []Diagnostic {
	if c.typeNameReceiver == ast.Expression(ident) || !env.isTypeNamespace(ident.Name) || env.isTypeBinding(ident.Name) || !fieldsNeedValues(typ) {
		return nil
	}
	return []Diagnostic{{
		Message: fmt.Sprintf("typechecker: '%s' is a type, not a value; only a struct without fields is its own value", ident.Name),
		Node:    ident,
	}}
}

// fieldsNeedValues reports a type whose name does not denote a value. An
// interface's name does where dynamic code takes one (§6.10).
func fieldsNeedValues(typ Type) bool {
	switch t := typ.(type) {
	case StructType:
		return len(t.Fields) != 0 || len(t.Positional) != 0
	case UnionType, PrimitiveType, IntegerType, FloatType:
		return true
	case AliasType:
		return fieldsNeedValues(t.Target)
	case AppliedType:
		return fieldsNeedValues(t.Base)
	}
	return false
}

// checkTypeNamePosition checks an expression in which a type's name is
// allowed.
func (c *Checker) checkTypeNamePosition(env *Environment, expr ast.Expression) ([]Diagnostic, Type) {
	previous := c.typeNameReceiver
	c.typeNameReceiver = expr
	defer func() { c.typeNameReceiver = previous }()
	return c.checkExpression(env, expr)
}

func (e *Environment) isTypeBinding(name string) bool {
	for scope := e; scope != nil; scope = scope.parent {
		if _, found := scope.symbols[name]; found {
			return scope.typeBindings[name]
		}
	}
	return false
}
