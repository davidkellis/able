package graal

import "able/interpreter-go/pkg/ast"

// primitiveOperand reports a type whose values the built-in comparisons take.
func primitiveOperand(typ valType) bool {
	return typ.kind == kindBool || typ.kind == kindString || typ.numeric()
}

// primitiveLeftCandidate reports whether an implementation for a primitive type
// (`impl PartialEq Meters for f64`) decides its comparison with other. Beside a
// union or an open value, whose members are compared one by one, only one for
// exactly that type does.
func primitiveLeftCandidate(candidate *callableCandidate, other valType) bool {
	switch other.kind {
	case kindStruct, kindArray:
		return true
	}
	return len(candidate.params) == 2 && candidate.params[1].same(other)
}

func (g *gen) emitInterfaceEquality(expr *ast.BinaryExpression, value, other valType) (bool, error) {
	if expr.Operator != "==" && expr.Operator != "!=" {
		return false, nil
	}
	partialSelected := hasSelectedNamedProtocol(value, "PartialEq") && !hasSelectedNamedProtocol(value, "Eq")
	builtin := primitiveOperand(value) && !partialSelected && !hasSelectedNamedProtocol(value, "Eq")
	if builtin && primitiveOperand(other) {
		return false, nil
	}
	args := []ast.Expression{expr.Right}
	var candidate *callableCandidate
	var err error
	if !partialSelected {
		candidate, err = g.protocolMethod(value, "Eq", "eq", args, expr)
	}
	total := err == nil && candidate != nil
	if err == nil && candidate == nil {
		candidate, err = g.protocolMethod(value, "PartialEq", "eq", args, expr)
	}
	if err != nil || candidate == nil || builtin && !primitiveLeftCandidate(candidate, other) {
		return err != nil, err
	}
	if candidate.ret.kind != kindBool {
		return true, g.fail(expr, "equality implementation must return bool")
	}
	if _, err := g.emitExpr(expr.Left); err != nil {
		return true, err
	}
	if total && identityShortcutOperand(value) && len(candidate.arguments) == 1 {
		if _, err := g.emitEqWithIdentityShortcut(candidate, value, expr); err != nil {
			return true, err
		}
	} else if _, err := g.emitProtocolMethod(candidate, value, expr); err != nil {
		return true, err
	}
	if expr.Operator == "!=" {
		g.a.iconst(1)
		return true, g.emitBoolCompare("!=")
	}
	return true, nil
}
