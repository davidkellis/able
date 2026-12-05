package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitInterfaceEquality(expr *ast.BinaryExpression, value valType) (bool, error) {
	if expr.Operator != "==" && expr.Operator != "!=" {
		return false, nil
	}
	partialSelected := hasSelectedNamedProtocol(value, "PartialEq") && !hasSelectedNamedProtocol(value, "Eq")
	if (value.kind == kindBool || value.kind == kindString || value.numeric()) && !partialSelected && !hasSelectedNamedProtocol(value, "Eq") {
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
	if err != nil || candidate == nil {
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
