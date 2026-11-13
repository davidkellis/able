package compiler

import "fmt"

func (g *generator) inlineCheckedSignedDivModPair(ctx *compileContext, left string, right string, operandType string, nodeName string) ([]string, string, string, bool) {
	if g == nil || ctx == nil || !g.isSignedIntegerType(operandType) || g.isWideIntegerType(operandType) {
		return nil, "", "", false
	}
	leftTemp := ctx.newTemp()
	rightTemp := ctx.newTemp()
	quotientTemp := ctx.newTemp()
	remainderTemp := ctx.newTemp()
	divisionByZeroTransfer, ok := g.lowerControlTransfer(ctx, fmt.Sprintf("__able_raise_division_by_zero(%s)", nodeName))
	if !ok {
		return nil, "", "", false
	}
	overflowTransfer, ok := g.lowerControlTransfer(ctx, fmt.Sprintf("__able_raise_overflow(%s)", nodeName))
	if !ok {
		return nil, "", "", false
	}
	lines := []string{
		fmt.Sprintf("%s := %s", leftTemp, left),
		fmt.Sprintf("%s := %s", rightTemp, right),
		fmt.Sprintf("if %s == 0 {", rightTemp),
	}
	lines = append(lines, indentLines(divisionByZeroTransfer, 1)...)
	lines = append(lines,
		"}",
		fmt.Sprintf("if %s == -1 && %s != 0 && -%s == %s {", rightTemp, leftTemp, leftTemp, leftTemp),
	)
	lines = append(lines, indentLines(overflowTransfer, 1)...)
	lines = append(lines,
		"}",
		fmt.Sprintf("%s := %s / %s", quotientTemp, leftTemp, rightTemp),
		fmt.Sprintf("%s := %s %% %s", remainderTemp, leftTemp, rightTemp),
		fmt.Sprintf("if %s < 0 {", remainderTemp),
		fmt.Sprintf("\tif %s > 0 {", rightTemp),
		fmt.Sprintf("\t\t%s--", quotientTemp),
		fmt.Sprintf("\t\t%s += %s", remainderTemp, rightTemp),
		"\t} else {",
		fmt.Sprintf("\t\t%s++", quotientTemp),
		fmt.Sprintf("\t\t%s -= %s", remainderTemp, rightTemp),
		"\t}",
		"}",
	)
	return lines, quotientTemp, remainderTemp, true
}
