package graal

import (
	"unicode/utf8"

	"able/interpreter-go/pkg/ast"
)

// char shares the native integer carrier but retains a distinct language type,
// including at generic specialization, union, array, and interface boundaries.
func charType() valType {
	return valType{kind: kindLong, integerBits: 32, unsigned: true, character: true}
}

func (g *gen) emitCharLiteral(literal *ast.CharLiteral) (valType, error) {
	if !utf8.ValidString(literal.Value) || utf8.RuneCountInString(literal.Value) != 1 {
		return valType{}, g.fail(literal, "char literal must contain one Unicode scalar value")
	}
	value, _ := utf8.DecodeRuneInString(literal.Value)
	g.a.lconst(int64(value))
	return charType(), nil
}
