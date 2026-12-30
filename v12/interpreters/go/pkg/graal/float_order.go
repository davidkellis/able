package graal

import "able/interpreter-go/pkg/ast"

// A float has two orders (§14.1.5): `<` is IEEE 754, and `Ord.cmp` is total.
// Code that knows a value only through `T: Ord` compares it with `cmp`, so
// there the type carries the Ord dictionary its bound selected. Everywhere
// else a float's type must not carry one.

// totalFloatOrder reports a float known through an Ord bound.
func totalFloatOrder(value valType) bool {
	if !value.floating() {
		return false
	}
	for _, dictionary := range value.dictionaries {
		if interfaceHasProtocol(dictionary, "Ord", map[*ifaceLayout]bool{}) {
			return true
		}
	}
	return false
}

// keepFloatOrder gives the result of arithmetic on a `T: Ord` that type.
func keepFloatOrder(result valType, operands ...valType) valType {
	for _, operand := range operands {
		if operand.same(result) && totalFloatOrder(operand) {
			return operand
		}
	}
	return result
}

// chosenEvidence reports a dictionary that belongs to the body whose bound
// chose it: it changes what operators mean, so it must not leave that body.
func chosenEvidence(value valType, dictionary *ifaceLayout) bool {
	return namedDictionary(dictionary) ||
		value.floating() && interfaceHasProtocol(dictionary, "Ord", map[*ifaceLayout]bool{})
}

// withoutUndemandedFloatOrder keeps a caller's `T: Ord` out of a callee that
// asks only for another interface, such as PartialOrd.
func withoutUndemandedFloatOrder(value valType, classes []string) valType {
	if !totalFloatOrder(value) {
		return value
	}
	var kept []*ifaceLayout
	for _, dictionary := range value.dictionaries {
		if namedDictionary(dictionary) || !chosenEvidence(value, dictionary) || demandsOrd(dictionary, classes) {
			kept = append(kept, dictionary)
		}
	}
	value.dictionaries = kept
	return value
}

func demandsOrd(dictionary *ifaceLayout, classes []string) bool {
	for _, class := range classes {
		if iface := allIfaces[class]; iface != nil && interfaceProvides(dictionary, class) &&
			interfaceHasProtocol(iface, "Ord", map[*ifaceLayout]bool{}) {
			return true
		}
	}
	return false
}

// emitTotalFloatOrdering compares as the kernel's `cmp` does, without making
// an Ordering. `==` never comes here with another meaning than IEEE's.
func (g *gen) emitTotalFloatOrdering(expr *ast.BinaryExpression, typ valType) error {
	branch, ordering := longTrueBranch[expr.Operator]
	if !ordering || expr.Operator == "==" || expr.Operator == "!=" {
		return g.emitFloatComparison(expr, typ)
	}
	for _, operand := range []ast.Expression{expr.Left, expr.Right} {
		got, err := g.emitFloatOperand(expr, operand, typ)
		if err != nil {
			return err
		}
		if !got.numeric() {
			return g.fail(operand, "numeric operand required")
		}
		g.a.numericConvert(got, doubleType())
	}
	g.a.invoke(0xb8, "able/prog/FloatOrder", "compare", "(DD)I", false)
	return g.emitBoolFromBranch(branch)
}
