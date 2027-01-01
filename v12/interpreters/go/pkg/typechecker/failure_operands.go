package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// checkRaisedType reports a raised value whose type does not implement Error
// (§11.3.1).
func (c *Checker) checkRaisedType(stmt *ast.RaiseStatement, raised Type) []Diagnostic {
	if c.alwaysError(raised, map[string]bool{}) {
		return nil
	}
	return []Diagnostic{{Message: fmt.Sprintf("typechecker: raise requires a value implementing Error, got %s%s", typeName(raised), c.hiddenNote(raised, nil, "Error")), Node: stmt.Expression}}
}

func (c *Checker) alwaysError(t Type, active map[string]bool) bool {
	members, open := failureMembers(t)
	if open {
		return true
	}
	if members != nil {
		if active[t.Name()] {
			return true
		}
		active[t.Name()] = true
		defer delete(active, t.Name())
		for _, member := range members {
			if !c.alwaysError(member, active) {
				return false
			}
		}
		return true
	}
	if isNilType(t) || isVoidType(t) {
		return false
	}
	iface, _, ok := resolveInterfaceDecl(c.lookupErrorType(), nil)
	if !ok {
		return true
	}
	if parameter, ok := t.(TypeParameterType); ok {
		return c.parameterImplements(parameter, iface, nil)
	}
	if have, args, ok := interfaceFromType(t); ok && baseInterfacesInclude(have, args, t, iface, nil, 0) {
		return true
	}
	ok, _ = c.typeImplementsInterface(t, iface, nil)
	return ok
}

// checkFailureOperand reports an operand of `!`, `!!` or `or` that can be
// neither nil nor an Error (§11.2.2-11.2.4). Interface values and type
// parameters may hold one, so they are allowed, as is the completion of a
// `void` operation, which is an ordinary success.
func (c *Checker) checkFailureOperand(node ast.Node, operator string, operand Type) []Diagnostic {
	if isVoidType(expandAliasForUnion(operand)) || c.mayFail(operand, map[string]bool{}) {
		return nil
	}
	if id := operandVariable(node); id != nil && id.NilCheck == ast.NilExcluded {
		return []Diagnostic{{Message: fmt.Sprintf("typechecker: remove the %s: a condition checked `%s`, so it is not nil here (its type is %s)", operator, id.Name, typeName(operand)), Node: node}}
	}
	return []Diagnostic{{Message: fmt.Sprintf("typechecker: %s requires an Option or Result value, got %s%s", operator, typeName(operand), taskNote(failureOperand(node), operand)), Node: node}}
}

// failureOperand is the expression that `!`, `!!` or `or` stands behind.
func failureOperand(node ast.Node) ast.Node {
	switch n := node.(type) {
	case *ast.PropagationExpression:
		return n.Expression
	case *ast.UnwrapExpression:
		return n.Expression
	case *ast.OrElseExpression:
		return n.Expression
	}
	return nil
}

func (c *Checker) mayFail(t Type, active map[string]bool) bool {
	members, open := failureMembers(t)
	if open {
		return true
	}
	if members == nil {
		return openPatternComponent(t) || isFailureType(c, t)
	}
	if active[t.Name()] {
		return false
	}
	active[t.Name()] = true
	for _, member := range members {
		if c.mayFail(member, active) {
			return true
		}
	}
	return false
}

// failureMembers lists the members of an option, result or union; open means
// that the type is not known.
func failureMembers(t Type) (members []Type, open bool) {
	t = normalizeSpecialType(expandAliasForUnion(t))
	if t == nil || isUnknownType(t) {
		return nil, true
	}
	if success, result := resultSuccessType(t); result {
		return []Type{InterfaceType{InterfaceName: "Error"}, success}, false
	}
	switch value := t.(type) {
	case NullableType:
		return []Type{PrimitiveType{Kind: PrimitiveNil}, value.Inner}, false
	case UnionType:
		value = value.complete()
		return value.Variants, len(value.Variants) == 0
	case UnionLiteralType:
		return value.Members, len(value.Members) == 0
	case AppliedType:
		if union, ok := value.Base.(UnionType); ok {
			return failureMembers(instantiateUnionTypeArgs(union, value.Arguments))
		}
	}
	return nil, false
}
