package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Propagation returns the original failure; it cannot use discard-to-void
// coercion to make that failure fit a declared completion result.
func (c *Checker) checkPropagationReturn(expr *ast.PropagationExpression, operand Type) []Diagnostic {
	expected, inside := c.currentReturnType()
	if !inside || expected == nil || isUnknownType(expected) || operand == nil || isUnknownType(operand) {
		return nil // Inferred and top-level propagation need a separate contract.
	}
	var diags []Diagnostic
	seen := map[string]bool{}
	var visit func(Type)
	visit = func(typ Type) {
		typ = normalizeSpecialType(expandAliasForUnion(typ))
		if typ == nil || isUnknownType(typ) || seen[typ.Name()] {
			return
		}
		seen[typ.Name()] = true
		if success, result := resultSuccessType(typ); result {
			visit(c.lookupErrorType())
			visit(success)
			return
		}
		switch value := typ.(type) {
		case NullableType:
			visit(PrimitiveType{Kind: PrimitiveNil})
			visit(value.Inner)
			return
		case FutureType:
			visit(value.Result)
			return
		case UnionType:
			for _, member := range value.Variants {
				visit(member)
			}
			return
		case UnionLiteralType:
			for _, member := range value.Members {
				visit(member)
			}
			return
		}
		if isFailureType(c, typ) && !c.propagatedFailureFits(typ, expected, map[string]bool{}) {
			diags = append(diags, Diagnostic{Node: expr, Message: fmt.Sprintf("typechecker: enclosing return type %s must accept propagated %s", typeName(expected), typeName(typ))})
		}
	}
	visit(operand)
	return diags
}

func (c *Checker) propagatedFailureFits(failure, expected Type, active map[string]bool) bool {
	expected = normalizeSpecialType(expandAliasForUnion(expected))
	if expected == nil || isUnknownType(expected) {
		return true
	}
	if isTypeParameter(expected) {
		return exactTypeEquivalent(failure, expected)
	}
	if isVoidType(expected) || active[expected.Name()] {
		return false
	}
	active[expected.Name()] = true
	defer delete(active, expected.Name())
	if success, result := resultSuccessType(expected); result {
		return c.propagatedFailureFits(failure, c.lookupErrorType(), active) ||
			c.propagatedFailureFits(failure, success, active)
	}
	switch value := expected.(type) {
	case NullableType:
		return isNilType(failure) || c.propagatedFailureFits(failure, value.Inner, active)
	case UnionType:
		for _, member := range value.Variants {
			if c.propagatedFailureFits(failure, member, active) {
				return true
			}
		}
		return false
	case UnionLiteralType:
		for _, member := range value.Members {
			if c.propagatedFailureFits(failure, member, active) {
				return true
			}
		}
		return false
	}
	return c.typeAssignableInExpectedContext(failure, expected) ||
		c.typeAssignableToExpectedInterfaceMember(failure, expected)
}
