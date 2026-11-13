package compiler

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func (g *generator) explicitMapLiteralTypes(ctx *compileContext, lit *ast.MapLiteral) ([]ast.TypeExpression, []string, bool) {
	if len(lit.TypeArguments) == 0 {
		return nil, nil, true
	}
	if len(lit.TypeArguments) != 2 {
		ctx.setReason("map literal requires two type arguments")
		return nil, nil, false
	}
	args := make([]ast.TypeExpression, 2)
	carriers := make([]string, 2)
	for index, argument := range lit.TypeArguments {
		args[index] = g.lowerNormalizedTypeExpr(ctx, argument)
		var ok bool
		carriers[index], ok = g.lowerCarrierType(ctx, args[index])
		if !ok {
			ctx.setReason("unsupported map literal type argument")
			return nil, nil, false
		}
	}
	return args, carriers, true
}

func (g *generator) compileMapComponent(ctx *compileContext, expr ast.Expression, args []ast.TypeExpression, carriers []string, index int) (string, string, bool) {
	if len(args) == 0 {
		return g.compileExpr(ctx, expr, "")
	}
	previous := ctx.expectedTypeExpr
	ctx.expectedTypeExpr = args[index]
	defer func() { ctx.expectedTypeExpr = previous }()
	return g.compileExpr(ctx, expr, carriers[index])
}

func (g *generator) emitMapSpreadComponents(buf *strings.Builder, args []ast.TypeExpression) (string, string, bool) {
	if len(args) == 0 {
		return "args[0]", "args[1]", true
	}
	for index, name := range []string{"typedKey", "typedValue"} {
		typ, ok := g.renderTypeExpression(args[index])
		if !ok {
			return "", "", false
		}
		fmt.Fprintf(buf, "\t\t\t%s, err := bridge.Cast(__able_runtime, %s, args[%d])\n", name, typ, index)
		buf.WriteString("\t\t\tif err != nil { return nil, err }\n")
	}
	return "typedKey", "typedValue", true
}
