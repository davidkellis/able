package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Spec 14.1.5: `x == nil` is true exactly when x is nil. It never calls user
// code, so nothing may implement `PartialEq nil`, and no bound or base may ask
// for it.

const nilEqualityRule = "`== nil` is true exactly for nil, and no type decides it"

// NilEquality is an implementation of `PartialEq nil`, or a bound or base
// interface that demands one.
type NilEquality struct {
	Node    ast.Node
	Message string
}

// NilEqualities finds them in module. isNilEquality resolves the use of an
// interface to `PartialEq nil`. Compilers use it for code that is not checked.
func NilEqualities(module *ast.Module, isNilEquality func(ast.TypeExpression) bool) []NilEquality {
	var found []NilEquality
	demand := func(node ast.Node, kind string) {
		found = append(found, NilEquality{Node: node, Message: fmt.Sprintf("%s `PartialEq nil` is not allowed: %s", kind, nilEqualityRule)})
	}
	ast.Walk(module, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.ImplementationDefinition:
			if n.InterfaceName == nil {
				return true
			}
			var iface ast.TypeExpression = ast.NewSimpleTypeExpression(n.InterfaceName)
			if len(n.InterfaceArgs) != 0 {
				iface = ast.NewGenericTypeExpression(iface, n.InterfaceArgs)
			}
			if isNilEquality(iface) {
				found = append(found, NilEquality{Node: n, Message: fmt.Sprintf("impl PartialEq nil for %s is not allowed: %s; write a method such as `is_empty()`",
					ast.TypeLabel(n.TargetType), nilEqualityRule)})
			}
		case *ast.InterfaceConstraint:
			if n.InterfaceType != nil && isNilEquality(n.InterfaceType) {
				demand(n.InterfaceType, "the bound")
			}
		case *ast.InterfaceDefinition:
			for _, base := range n.BaseInterfaces {
				if base != nil && isNilEquality(base) {
					demand(base, "the base interface")
				}
			}
		}
		return true
	})
	return found
}

func (c *Checker) nilEqualityDiagnostics(module *ast.Module) []Diagnostic {
	var diags []Diagnostic
	for _, found := range NilEqualities(module, c.nilEqualityType) {
		diags = append(diags, Diagnostic{Message: "typechecker: " + found.Message, Node: found.Node})
	}
	return diags
}

func (c *Checker) nilEqualityType(expr ast.TypeExpression) bool {
	named := func(expr ast.TypeExpression) Type {
		simple, ok := expr.(*ast.SimpleTypeExpression)
		if !ok || simple.Name == nil {
			return nil
		}
		if simple.Name.Name == "nil" {
			return PrimitiveType{Kind: PrimitiveNil}
		}
		typ, _ := c.global.Lookup(simple.Name.Name)
		return expandAliasForUnion(typ)
	}
	partialEq := func(typ Type) bool {
		iface, _, ok := resolveInterfaceDecl(typ, nil)
		return ok && iface.InterfaceName == "PartialEq"
	}
	if applied, ok := expr.(*ast.GenericTypeExpression); ok {
		return len(applied.Arguments) == 1 && isNilType(named(applied.Arguments[0])) && partialEq(named(applied.Base))
	}
	applied, ok := named(expr).(AppliedType)
	return ok && len(applied.Arguments) == 1 && isNilType(expandAliasForUnion(applied.Arguments[0])) && partialEq(applied.Base)
}

// neverNil reports a value that cannot be nil. A type parameter, an interface
// and an unknown type may hold it.
func neverNil(typ Type) bool {
	typ = normalizeSpecialType(expandAliasForUnion(typ))
	if members := equalityUnionMembers(typ); len(members) != 0 {
		for _, member := range members {
			if iface, ok := normalizeSpecialType(member).(InterfaceType); ok && iface.InterfaceName == "Error" {
				continue // nil is no Error (spec 11.2)
			}
			if !neverNil(member) {
				return false
			}
		}
		return true
	}
	switch v := typ.(type) {
	case nil, UnknownType, TypeParameterType, InterfaceType:
		return false
	case FutureType:
		return neverNil(v.Result) // the comparison takes the task's value
	case AppliedType:
		_, open := v.Base.(InterfaceType)
		return !open && !isTypeParameter(v.Base) && !isUnknownType(v)
	case PrimitiveType:
		return v.Kind != PrimitiveNil
	}
	return !isUnknownType(typ)
}

// nilComparisonDiagnostics warns of `x == nil` where x is never nil.
func nilComparisonDiagnostics(expr *ast.BinaryExpression, value Type) []Diagnostic {
	if !neverNil(value) {
		return nil
	}
	return []Diagnostic{{
		Severity: SeverityWarning,
		Message:  fmt.Sprintf("typechecker: '%s nil' is always %t here: a value of type %s is never nil", expr.Operator, expr.Operator == "!=", typeName(value)),
		Node:     binaryDiagnosticNode(expr),
	}}
}
