package parser

import (
	"fmt"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"able/interpreter-go/pkg/ast"
)

func (ctx *parseContext) parseBlock(node *sitter.Node) (*ast.BlockExpression, error) {
	if node == nil {
		block := ast.NewBlockExpression(nil)
		annotateExpression(block, node)
		return block, nil
	}

	statements, err := ctx.parseStatementSequence(node)
	if err != nil {
		return nil, err
	}
	block := ast.NewBlockExpression(statements)
	annotateExpression(block, node)
	return block, nil
}

// ifExpressionTarget is the last `if` of the chain that ends a statement, to
// which a following `elsif` or `else` line belongs. chain lists the
// expressions of the chain that contain it, itself included.
func (ctx *parseContext) ifExpressionTarget(stmt ast.Statement) (target *ast.IfExpression, chain []ast.Expression) {
	expr, _ := stmt.(ast.Expression)
	switch s := stmt.(type) {
	case *ast.AssignmentExpression:
		expr = s.Right
	case *ast.ReturnStatement:
		expr = s.Argument
	case *ast.BreakStatement:
		expr = s.Value
	}
	for expr != nil {
		switch e := expr.(type) {
		case *ast.BlockExpression:
			if !ctx.conditionScopes[e] {
				return target, chain
			}
			chain = append(chain, e)
			expr = e.Body[0].(ast.Expression)
		case *ast.IfExpression:
			target, chain = e, append(chain, e)
			if e.ElseBody == nil {
				return target, chain
			}
			expr = e.ElseBody
		default:
			return target, chain
		}
	}
	return target, chain
}

func (ctx *parseContext) parseStatement(node *sitter.Node) (ast.Statement, error) {
	switch nodeKind(node) {
	case "expression_statement":
		exprNode := firstNamedChild(node)
		if exprNode == nil {
			return nil, fmt.Errorf("parser: expression statement missing expression")
		}
		expr, err := ctx.parseExpression(exprNode)
		if err != nil {
			return nil, wrapParseError(exprNode, err)
		}
		return annotateStatement(expr, node), nil
	case "return_statement":
		valueNode := firstNamedChild(node)
		if valueNode == nil {
			return annotateStatement(ast.NewReturnStatement(nil), node), nil
		}
		expr, err := ctx.parseExpression(valueNode)
		if err != nil {
			return nil, wrapParseError(valueNode, err)
		}
		return annotateStatement(ast.NewReturnStatement(expr), node), nil
	case "while_statement":
		return ctx.parseWhileLoop(node)
	case "loop_statement":
		bodyNode := firstNamedChild(node)
		if bodyNode == nil {
			return nil, fmt.Errorf("parser: loop statement missing body")
		}
		body, err := ctx.parseBlock(bodyNode)
		if err != nil {
			return nil, wrapParseError(bodyNode, err)
		}
		return annotateStatement(ast.NewLoopExpression(body), node), nil
	case "each_statement":
		return ctx.parseEachStatement(node)
	case "replace_statement":
		return ctx.parseReplaceStatement(node)
	case "for_statement":
		return ctx.parseForLoop(node)
	case "break_statement":
		labelNode := childByFieldName(node, "label")
		var label *ast.Identifier
		if labelNode != nil {
			lbl, err := parseLabel(labelNode, ctx.source)
			if err != nil {
				return nil, err
			}
			label = lbl
		}
		valueNode := childByFieldName(node, "value")
		var value ast.Expression
		if valueNode != nil {
			expr, err := ctx.parseExpression(valueNode)
			if err != nil {
				return nil, wrapParseError(valueNode, err)
			}
			value = expr
		}
		return annotateStatement(ast.NewBreakStatement(label, value), node), nil
	case "continue_statement":
		return annotateStatement(ast.NewContinueStatement(nil), node), nil
	case "raise_statement":
		valueNode := firstNamedChild(node)
		if valueNode == nil {
			return nil, fmt.Errorf("parser: raise statement missing expression")
		}
		expr, err := ctx.parseExpression(valueNode)
		if err != nil {
			return nil, wrapParseError(valueNode, err)
		}
		return annotateStatement(ast.NewRaiseStatement(expr), node), nil
	case "rethrow_statement":
		return annotateStatement(ast.NewRethrowStatement(), node), nil
	case "struct_definition":
		stmt, err := ctx.parseStructDefinition(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	case "methods_definition":
		stmt, err := ctx.parseMethodsDefinition(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	case "implementation_definition":
		stmt, err := ctx.parseImplementationDefinition(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	case "export_statement":
		stmt, err := ctx.parseExportStatement(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	case "named_implementation_definition":
		stmt, err := ctx.parseNamedImplementationDefinition(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	case "union_definition":
		stmt, err := ctx.parseUnionDefinition(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	case "interface_definition":
		stmt, err := ctx.parseInterfaceDefinition(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	case "type_alias_definition":
		stmt, err := ctx.parseTypeAliasDefinition(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	case "function_definition":
		stmt, err := ctx.parseFunctionDefinition(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	case "prelude_statement":
		stmt, err := ctx.parsePreludeStatement(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	case "import_statement":
		return ctx.parseImportStatement(node)
	case "using_declaration":
		return ctx.parseUsingDeclaration(node)
	case "extern_function":
		stmt, err := ctx.parseExternFunction(node)
		if err != nil {
			return nil, err
		}
		return stmt, nil
	default:
		// For now, ignore unsupported statements in blocks.
		return nil, nil
	}
}
