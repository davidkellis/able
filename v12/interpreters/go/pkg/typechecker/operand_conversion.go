package typechecker

import "fmt"

// Spec 6.3.3: the right operand of an operator that an implementation provides
// converts to the implementation's operand type like the argument of a
// function. An implementation for the operand's own type goes first; otherwise
// the closest one is taken.

// convertedOperand finds the method for a right operand whose own type has no
// implementation. tied are two operand types that fit equally well.
func (c *Checker) convertedOperand(left, right Type, ifaceName, methodName string) (method FunctionType, tied []Type, ok bool) {
	if left == nil || right == nil || isUnknownType(left) || isUnknownType(right) {
		return FunctionType{}, nil, false
	}
	var fitting []FunctionType
	for _, candidate := range c.protocolCandidates(left, ifaceName, methodName) {
		params := candidate.method.Params
		if len(params) == 1 && params[0] != nil && !containsUnknownType(params[0]) && c.operandAccepted(right, params[0]) {
			fitting = append(fitting, candidate.method)
		}
	}
	for i, candidate := range fitting {
		closest := true
		for j, other := range fitting {
			if i != j && (!typeAssignable(candidate.Params[0], other.Params[0]) || typeAssignable(other.Params[0], candidate.Params[0]) && i > j) {
				closest = false
				break
			}
		}
		if closest {
			return candidate, nil, true
		}
	}
	if len(fitting) > 1 {
		return FunctionType{}, []Type{fitting[0].Params[0], fitting[1].Params[0]}, false
	}
	return FunctionType{}, nil, false
}

// comparisonInterfaces are the interfaces, with their method, that `==` and `<`
// use for operands of different types.
var comparisonInterfaces = map[string][2]string{
	"==": {"PartialEq", "eq"}, "!=": {"PartialEq", "eq"},
	"<": {"PartialOrd", "partial_cmp"}, "<=": {"PartialOrd", "partial_cmp"},
	">": {"PartialOrd", "partial_cmp"}, ">=": {"PartialOrd", "partial_cmp"},
}

// tiedOperandNote names the operand types that fit an operator equally well.
func (c *Checker) tiedOperandNote(operator string, left, right Type) string {
	iface, ok := operatorInterfaces[operator]
	if !ok {
		iface, ok = comparisonInterfaces[operator]
	}
	if !ok {
		return ""
	}
	if _, tied, _ := c.convertedOperand(left, right, iface[0], iface[1]); len(tied) == 2 {
		return fmt.Sprintf("; those for %s and %s fit equally well, so convert the operand to one of them", typeName(tied[0]), typeName(tied[1]))
	}
	return ""
}
