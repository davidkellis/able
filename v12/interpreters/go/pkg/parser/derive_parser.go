package parser

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	sitter "github.com/tree-sitter/go-tree-sitter"
)

func (ctx *parseContext) parseDeriveDefinitions(node *sitter.Node) ([]ast.Statement, error) {
	declaration := node
	var name *ast.Identifier
	if nodeKind(node) == "named_derive_definition" {
		var err error
		name, err = parseIdentifier(childByFieldName(node, "name"), ctx.source)
		if err != nil {
			return nil, err
		}
		declaration = childByFieldName(node, "derivation")
	}
	if declaration == nil {
		return nil, fmt.Errorf("parser: missing derive declaration")
	}
	target := ctx.parseTypeExpression(childByFieldName(declaration, "target"))
	if target == nil {
		return nil, fmt.Errorf("parser: derive missing target type")
	}
	bounds, err := parseWhereClause(childByFieldName(declaration, "where_clause"), ctx.source)
	if err != nil {
		return nil, err
	}
	var impls []ast.Statement
	for index := uint(0); index < declaration.NamedChildCount(); index++ {
		child := declaration.NamedChild(index)
		if nodeKind(child) != "qualified_identifier" {
			continue
		}
		parts, err := ctx.parseQualifiedIdentifier(child)
		if err != nil {
			return nil, err
		}
		impl := ast.NewImplementationDefinition(collapseQualifiedIdentifier(parts), target, nil, name, nil, nil, bounds, hasLeadingPrivate(declaration))
		impl.Derived = true
		annotateSpan(impl, node)
		impls = append(impls, impl)
	}
	if name != nil && len(impls) != 1 {
		return nil, fmt.Errorf("parser: a named derive must list exactly one interface")
	}
	if len(impls) == 0 {
		return nil, fmt.Errorf("parser: derive missing interface")
	}
	return impls, nil
}
