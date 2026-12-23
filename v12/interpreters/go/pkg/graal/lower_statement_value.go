package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) statementValueType(stmt ast.Statement) (valType, error) {
	if declaration, ok := stmt.(*ast.AssignmentExpression); ok {
		if _, named := localFunctionDeclaration(declaration); named {
			return unitType(), nil
		}
	}
	if loop, ok := stmt.(*ast.WhileLoop); ok {
		if err := g.scanWhile(loop); err != nil {
			return valType{}, err
		}
		return g.whileResults[loop].typ, nil
	}
	if loop, ok := stmt.(*ast.ForLoop); ok {
		if _, scanned := g.forLoops[loop]; !scanned {
			if err := g.scanFor(loop); err != nil {
				return valType{}, err
			}
		}
		return g.forLoops[loop].result.typ, nil
	}
	if expr, ok := stmt.(ast.Expression); ok {
		return g.inferHandleType(expr)
	}
	return unitType(), nil
}

func (g *gen) emitStatementValue(stmt ast.Statement) (valType, error) {
	if loop, ok := stmt.(*ast.WhileLoop); ok {
		return g.emitWhileValue(loop, true)
	}
	if g.statementTerminates(stmt) {
		_, err := g.emitStmt(stmt)
		return valType{kind: kindNever}, err
	}
	if loop, ok := stmt.(*ast.ForLoop); ok {
		if err := g.emitFor(loop); err != nil {
			return valType{}, err
		}
		result := g.forLoops[loop].result
		g.load(result.slot, result.typ)
		return result.typ, nil
	}
	if expr, ok := stmt.(ast.Expression); ok && isValueStmt(stmt) {
		if g.flowNever(expr) {
			return g.emitTransferExpr(expr)
		}
		typ, err := g.emitHandle(expr)
		if err == transferredOperand {
			return valType{kind: kindNever}, nil // `[raise_it(), 1]`: no value to use.
		}
		return typ, err
	}
	terminated, err := g.emitStmt(stmt)
	if err != nil {
		return valType{}, err
	}
	if terminated {
		return valType{kind: kindNever}, nil
	}
	g.emitUnit()
	return unitType(), nil
}
