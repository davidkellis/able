package parser

import (
	"fmt"
	"strings"

	sitter "github.com/tree-sitter/go-tree-sitter"

	"able/interpreter-go/pkg/ast"
)

func applyGenericType(base ast.TypeExpression, args []ast.TypeExpression) ast.TypeExpression {
	if base == nil {
		return nil
	}
	switch typed := base.(type) {
	case *ast.NullableTypeExpression:
		inner := applyGenericType(typed.InnerType, args)
		return ast.NewNullableTypeExpression(inner)
	case *ast.ResultTypeExpression:
		inner := applyGenericType(typed.InnerType, args)
		return ast.NewResultTypeExpression(inner)
	default:
		flattenedBase := base
		flattenedArgs := args
		if generic, ok := base.(*ast.GenericTypeExpression); ok {
			var collected []ast.TypeExpression
			current := ast.TypeExpression(generic)
			for {
				next, ok := current.(*ast.GenericTypeExpression)
				if !ok {
					break
				}
				if len(next.Arguments) > 0 {
					collected = append(next.Arguments, collected...)
				}
				current = next.Base
			}
			flattenedBase = current
			flattenedArgs = append(collected, args...)
		}
		return ast.NewGenericTypeExpression(flattenedBase, flattenedArgs)
	}
}

func flattenGenericApplication(expr ast.TypeExpression) []ast.TypeExpression {
	if expr == nil {
		return nil
	}
	if generic, ok := expr.(*ast.GenericTypeExpression); ok {
		parts := flattenGenericApplication(generic.Base)
		parts = append(parts, generic.Arguments...)
		return parts
	}
	return []ast.TypeExpression{expr}
}

func typeArgumentExpressions(node *sitter.Node, source []byte) []ast.TypeExpression {
	args, err := parseTypeArgumentList(node, source)
	if err != nil {
		return nil
	}
	return args
}

func parseReturnType(node *sitter.Node, source []byte) ast.TypeExpression {
	return parseTypeExpression(node, source)
}

func isParenthesizedTypeNode(node *sitter.Node) bool {
	for node != nil {
		switch nodeKind(node) {
		case "parenthesized_type":
			return true
		case "type_prefix", "interface_type_prefix", "type_atom", "interface_type_atom":
			if node.NamedChildCount() == 0 {
				return false
			}
			node = node.NamedChild(0)
		default:
			return false
		}
	}
	return false
}

// nullableTypeExpression writes `?(!T)` as `!(?T)`: both denote
// `nil | Error | T` (§11.2.1), and later passes compare types by shape.
func nullableTypeExpression(inner ast.TypeExpression) ast.TypeExpression {
	result, ok := inner.(*ast.ResultTypeExpression)
	if !ok {
		return ast.NewNullableTypeExpression(inner)
	}
	if _, nullable := result.InnerType.(*ast.NullableTypeExpression); nullable {
		return result
	}
	optional := ast.NewNullableTypeExpression(result.InnerType)
	ast.SetSpan(optional, result.Span())
	return ast.NewResultTypeExpression(optional)
}

func parseTypeExpression(node *sitter.Node, source []byte) ast.TypeExpression {
	if node == nil {
		return nil
	}
	switch nodeKind(node) {
	case "return_type", "type_expression", "interface_type_expression", "type_prefix", "interface_type_prefix", "type_atom", "interface_type_atom":
		if node.NamedChildCount() == 0 {
			break
		}
		if child := firstNamedChild(node); child != nil && child != node {
			expr := parseTypeExpression(child, source)
			if expr == nil {
				return nil
			}
			if nodeKind(node) == "type_prefix" || nodeKind(node) == "interface_type_prefix" {
				// Further prefixes belong to the nested node.
				text := strings.TrimSpace(sliceContent(node, source))
				switch {
				case strings.HasPrefix(text, "?"):
					expr = nullableTypeExpression(expr)
				case strings.HasPrefix(text, "!"):
					expr = ast.NewResultTypeExpression(expr)
				}
			}
			return annotateTypeExpression(expr, node)
		}
	case "parenthesized_type":
		if node.NamedChildCount() != 1 {
			// No parameters of a function type here: the checker reports the name.
			text := strings.Join(strings.Fields(string(source[node.StartByte():node.EndByte()])), " ")
			return annotateTypeExpression(ast.TyID(ast.NewIdentifier(text)), node)
		}
		if expr := parseTypeExpression(node.NamedChild(0), source); expr != nil {
			return annotateTypeExpression(expr, node)
		}
	case "type_suffix", "interface_type_suffix":
		if node.NamedChildCount() > 1 {
			base := parseTypeExpression(node.NamedChild(0), source)
			var args []ast.TypeExpression
			for i := uint(1); i < node.NamedChildCount(); i++ {
				child := node.NamedChild(i)
				if child == nil || !child.IsNamed() {
					continue
				}
				if nodeKind(child) == "type_arguments" {
					args = append(args, typeArgumentExpressions(child, source)...)
					continue
				}
				if nodeKind(child) == "type_generic_application" {
					for j := uint(0); j < child.NamedChildCount(); j++ {
						argNode := child.NamedChild(j)
						if argNode == nil || !argNode.IsNamed() {
							continue
						}
						arg := parseTypeExpression(argNode, source)
						if arg != nil {
							args = append(args, arg)
						}
					}
					continue
				}
				arg := parseTypeExpression(child, source)
				if arg != nil {
					if _, ok := arg.(*ast.GenericTypeExpression); ok && !isParenthesizedTypeNode(child) {
						args = append(args, flattenGenericApplication(arg)...)
					} else {
						args = append(args, arg)
					}
				}
			}
			if base != nil && len(args) > 0 {
				return annotateTypeExpression(applyGenericType(base, args), node)
			}
		}
		if child := firstNamedChild(node); child != nil && child != node {
			expr := parseTypeExpression(child, source)
			if expr == nil {
				return nil
			}
			return annotateTypeExpression(expr, node)
		}
	case "type_arrow", "interface_type_arrow":
		if node.NamedChildCount() >= 2 {
			paramTypes, ok := parseFunctionParameterTypes(node.NamedChild(0), source)
			if !ok {
				break
			}
			returnExpr := parseTypeExpression(node.NamedChild(1), source)
			if returnExpr != nil {
				return annotateTypeExpression(ast.NewFunctionTypeExpression(paramTypes, returnExpr), node)
			}
		}
		if child := firstNamedChild(node); child != nil && child != node {
			expr := parseTypeExpression(child, source)
			if expr == nil {
				return nil
			}
			return annotateTypeExpression(expr, node)
		}
	case "type_generic_application":
		if node.NamedChildCount() == 0 {
			break
		}
		base := parseTypeExpression(node.NamedChild(0), source)
		if base == nil {
			return nil
		}
		var args []ast.TypeExpression
		for i := uint(1); i < node.NamedChildCount(); i++ {
			arg := parseTypeExpression(node.NamedChild(i), source)
			if arg != nil {
				args = append(args, arg)
			}
		}
		if len(args) == 0 {
			return annotateTypeExpression(base, node)
		}
		return annotateTypeExpression(applyGenericType(base, args), node)
	case "type_union", "interface_type_union":
		var members []ast.TypeExpression
		for i := uint(0); i < node.NamedChildCount(); i++ {
			child := node.NamedChild(i)
			member := parseTypeExpression(child, source)
			if member != nil {
				members = append(members, member)
			}
		}
		if len(members) == 1 {
			return annotateTypeExpression(members[0], node)
		}
		if len(members) > 1 {
			return annotateTypeExpression(ast.NewUnionTypeExpression(members), node)
		}
	case "type_identifier":
		if child := firstNamedChild(node); child != nil && child != node {
			expr := parseTypeExpression(child, source)
			if expr == nil {
				return nil
			}
			return annotateTypeExpression(expr, node)
		}
	case "identifier":
		id, err := parseIdentifier(node, source)
		if err != nil {
			return nil
		}
		return annotateTypeExpression(ast.TyID(id), node)
	case "qualified_identifier":
		parts, err := parseQualifiedIdentifier(node, source)
		if err != nil || len(parts) == 0 {
			return nil
		}
		identifier := collapseQualifiedIdentifier(parts)
		if identifier == nil {
			return nil
		}
		return annotateTypeExpression(ast.TyID(identifier), node)
	default:
		if child := firstNamedChild(node); child != nil && child != node {
			if expr := parseTypeExpression(child, source); expr != nil {
				return annotateTypeExpression(expr, node)
			}
		}
	}
	text := strings.TrimSpace(sliceContent(node, source))
	if text == "" {
		return nil
	}
	return annotateTypeExpression(ast.Ty(strings.ReplaceAll(text, " ", "")), node)
}

// ParseContext helpers provide context-aware entry points so callers don't need
// to rethread the source buffer.
func (ctx *parseContext) parseTypeExpression(node *sitter.Node) ast.TypeExpression {
	return parseTypeExpression(node, ctx.source)
}

func (ctx *parseContext) parseReturnType(node *sitter.Node) ast.TypeExpression {
	return parseReturnType(node, ctx.source)
}

func (ctx *parseContext) parseTypeArgumentList(node *sitter.Node) ([]ast.TypeExpression, error) {
	return parseTypeArgumentList(node, ctx.source)
}

func identifiersToStrings(ids []*ast.Identifier) []string {
	result := make([]string, len(ids))
	for i, id := range ids {
		result[i] = id.Name
	}
	return result
}

func parseFunctionParameterTypes(node *sitter.Node, source []byte) ([]ast.TypeExpression, bool) {
	if node == nil {
		return nil, false
	}
	if params, ok := parseFnKeywordParameterTypes(node, source); ok {
		return params, true
	}

	current := node
	for {
		if current == nil {
			return nil, false
		}
		if nodeKind(current) == "parenthesized_type" {
			if current.NamedChildCount() == 0 {
				return []ast.TypeExpression{}, true
			}
			params := make([]ast.TypeExpression, 0, current.NamedChildCount())
			for i := uint(0); i < current.NamedChildCount(); i++ {
				child := current.NamedChild(i)
				if child == nil {
					return nil, false
				}
				param := parseTypeExpression(child, source)
				if param == nil {
					return nil, false
				}
				params = append(params, param)
			}
			return params, true
		}
		if nodeKind(current) != "type_suffix" && nodeKind(current) != "type_prefix" && nodeKind(current) != "type_atom" {
			break
		}
		if child := firstNamedChild(current); child != nil && child != current {
			current = child
			continue
		}
		break
	}

	param := parseTypeExpression(node, source)
	if param == nil {
		return nil, false
	}
	return []ast.TypeExpression{param}, true
}

func parseFnKeywordParameterTypes(node *sitter.Node, source []byte) ([]ast.TypeExpression, bool) {
	text := strings.TrimSpace(sliceContent(node, source))
	if !strings.HasPrefix(text, "fn(") || !strings.HasSuffix(text, ")") {
		return nil, false
	}
	current := node
	for current != nil && current.NamedChildCount() == 1 {
		current = current.NamedChild(0)
	}
	if current == nil || nodeKind(current) != "type_suffix" || current.NamedChildCount() != 2 {
		return nil, false
	}
	base, ok := parseTypeExpression(current.NamedChild(0), source).(*ast.SimpleTypeExpression)
	arguments := current.NamedChild(1)
	if !ok || base.Name == nil || base.Name.Name != "fn" || nodeKind(arguments) != "parenthesized_type" {
		return nil, false
	}
	// The parentheses contain a parameter list, not one grouped generic type.
	// Mapping them as a generic application silently discarded later parameters.
	return parseFunctionParameterTypes(arguments, source)
}

func parseTypeParameters(node *sitter.Node, source []byte) ([]*ast.GenericParameter, error) {
	if node == nil {
		return nil, nil
	}
	switch nodeKind(node) {
	case "declaration_type_parameters":
		if node.NamedChildCount() == 0 {
			return nil, nil
		}
		return parseTypeParameters(node.NamedChild(0), source)
	case "type_parameter_list":
		var params []*ast.GenericParameter
		for i := uint(0); i < node.NamedChildCount(); i++ {
			child := node.NamedChild(i)
			if child == nil || nodeKind(child) != "type_parameter" {
				continue
			}
			param, err := parseTypeParameter(child, source)
			if err != nil {
				return nil, err
			}
			params = append(params, param)
		}
		return params, nil
	case "generic_parameter_list":
		var params []*ast.GenericParameter
		for i := uint(0); i < node.NamedChildCount(); i++ {
			child := node.NamedChild(i)
			if child == nil || nodeKind(child) != "generic_parameter" {
				continue
			}
			param, err := parseGenericParameter(child, source)
			if err != nil {
				return nil, err
			}
			params = append(params, param)
		}
		return params, nil
	default:
		return nil, fmt.Errorf("parser: unsupported type parameter node %q", nodeKind(node))
	}
}

func parseTypeParameter(node *sitter.Node, source []byte) (*ast.GenericParameter, error) {
	if node == nil || nodeKind(node) != "type_parameter" {
		return nil, fmt.Errorf("parser: expected type_parameter node")
	}
	return buildGenericParameter(node, source)
}

func parseGenericParameter(node *sitter.Node, source []byte) (*ast.GenericParameter, error) {
	if node == nil || nodeKind(node) != "generic_parameter" {
		return nil, fmt.Errorf("parser: expected generic_parameter node")
	}
	return buildGenericParameter(node, source)
}

func buildGenericParameter(node *sitter.Node, source []byte) (*ast.GenericParameter, error) {
	if node == nil {
		return nil, fmt.Errorf("parser: nil generic parameter")
	}
	var nameNode *sitter.Node
	if node.NamedChildCount() > 0 {
		nameNode = node.NamedChild(0)
	}
	if nameNode == nil || nodeKind(nameNode) != "identifier" {
		return nil, fmt.Errorf("parser: generic parameter missing identifier")
	}
	name, err := parseIdentifier(nameNode, source)
	if err != nil {
		return nil, err
	}

	places := 0
	for 1+places < int(node.NamedChildCount()) && nodeKind(node.NamedChild(uint(1+places))) == "wildcard_type" {
		places++
	}
	var constraints []*ast.InterfaceConstraint
	if int(node.NamedChildCount()) > 1+places {
		boundsNode := node.NamedChild(uint(1 + places))
		typeExprs, err := parseTypeBoundList(boundsNode, source)
		if err != nil {
			return nil, err
		}
		for _, expr := range typeExprs {
			constraints = append(constraints, ast.NewInterfaceConstraint(expr))
		}
	}

	param := ast.NewGenericParameter(name, constraints)
	param.Places = places
	annotateSpan(param, node)
	return param, nil
}

func parseTypeBoundList(node *sitter.Node, source []byte) ([]ast.TypeExpression, error) {
	if node == nil {
		return nil, nil
	}
	var bounds []ast.TypeExpression
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child == nil {
			continue
		}
		if nodeKind(child) == "type_bound_list" {
			nested, err := parseTypeBoundList(child, source)
			if err != nil {
				return nil, err
			}
			bounds = append(bounds, nested...)
			continue
		}
		if expr := parseReturnType(child, source); expr != nil {
			bounds = append(bounds, expr)
		}
	}
	if len(bounds) == 0 {
		return nil, fmt.Errorf("parser: empty type bound list")
	}
	return bounds, nil
}

func parseWhereClause(node *sitter.Node, source []byte) ([]*ast.WhereClauseConstraint, error) {
	if node == nil {
		return nil, nil
	}
	if nodeKind(node) != "where_clause" {
		return nil, fmt.Errorf("parser: expected where clause, found %q", nodeKind(node))
	}
	var constraints []*ast.WhereClauseConstraint
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child == nil || nodeKind(child) != "where_constraint" {
			continue
		}
		constraint, err := parseWhereConstraint(child, source)
		if err != nil {
			return nil, err
		}
		constraints = append(constraints, constraint)
	}
	return constraints, nil
}

func parseWhereConstraint(node *sitter.Node, source []byte) (*ast.WhereClauseConstraint, error) {
	if node == nil || nodeKind(node) != "where_constraint" {
		return nil, fmt.Errorf("parser: expected where_constraint node")
	}
	if node.NamedChildCount() == 0 {
		return nil, fmt.Errorf("parser: empty where constraint")
	}
	subjectNode := childByFieldName(node, "subject")
	if subjectNode == nil {
		subjectNode = node.NamedChild(0)
	}
	if subjectNode == nil {
		return nil, fmt.Errorf("parser: where constraint missing subject")
	}
	subject := parseTypeExpression(subjectNode, source)
	if subject == nil {
		return nil, fmt.Errorf("parser: where constraint subject must be a type expression")
	}
	var constraintNode *sitter.Node
	for i := uint(0); i < node.NamedChildCount(); i++ {
		child := node.NamedChild(i)
		if child == nil || sameNode(child, subjectNode) {
			continue
		}
		constraintNode = child
		break
	}
	typeExprs, err := parseTypeBoundList(constraintNode, source)
	if err != nil {
		return nil, err
	}
	if len(typeExprs) == 0 {
		return nil, fmt.Errorf("parser: where constraint missing bounds")
	}
	interfaceConstraints := make([]*ast.InterfaceConstraint, 0, len(typeExprs))
	for _, expr := range typeExprs {
		interfaceConstraints = append(interfaceConstraints, ast.NewInterfaceConstraint(expr))
	}
	constraint := ast.NewWhereClauseConstraint(subject, interfaceConstraints)
	annotateSpan(constraint, node)
	return constraint, nil
}
