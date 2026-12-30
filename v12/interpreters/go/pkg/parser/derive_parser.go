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
	for index := uint(0); index < declaration.ChildCount(); index++ {
		child := declaration.Child(index)
		if !child.IsNamed() {
			continue
		}
		switch declaration.FieldNameForChild(uint32(index)) {
		case "interface":
			parts, err := ctx.parseQualifiedIdentifier(child)
			if err != nil {
				return nil, err
			}
			impl := ast.NewImplementationDefinition(collapseQualifiedIdentifier(parts), target, nil, name, nil, nil, bounds, hasLeadingPrivate(declaration))
			impl.Derived = true
			annotateSpan(impl, node)
			impls = append(impls, impl)
		case "interface_args":
			args, err := ctx.parseInterfaceArguments(child)
			if err != nil {
				return nil, err
			}
			if len(impls) != 0 {
				impls[len(impls)-1].(*ast.ImplementationDefinition).InterfaceArgs = args
			}
		}
	}
	if name != nil && len(impls) != 1 {
		return nil, fmt.Errorf("parser: a named derive must list exactly one interface")
	}
	if len(impls) == 0 {
		return nil, fmt.Errorf("parser: derive missing interface")
	}
	return impls, nil
}

// parseDeriveRule maps `derive rule Interface Args for struct T where each
// field: Bounds { ... }`. `rule` and `each` are identifiers to the grammar.
func (ctx *parseContext) parseDeriveRule(node *sitter.Node) (*ast.DeriveRuleDefinition, error) {
	keyword, err := parseIdentifier(childByFieldName(node, "keyword"), ctx.source)
	if err != nil {
		return nil, err
	}
	if keyword.Name != "rule" {
		return nil, fmt.Errorf("parser: expected `derive Interface for Type` or `derive rule Interface for struct T { ... }`, found `derive %s`", keyword.Name)
	}
	parts, err := ctx.parseQualifiedIdentifier(childByFieldName(node, "interface"))
	if err != nil {
		return nil, err
	}
	args, err := ctx.parseInterfaceArguments(childByFieldName(node, "interface_args"))
	if err != nil {
		return nil, err
	}
	parameter, err := parseIdentifier(childByFieldName(node, "parameter"), ctx.source)
	if err != nil {
		return nil, err
	}
	where, err := parseWhereClause(childByFieldName(node, "where_clause"), ctx.source)
	if err != nil {
		return nil, err
	}
	var bounds []ast.TypeExpression
	for _, constraint := range where {
		if !isEachSubject(constraint.TypeParam) {
			return nil, fmt.Errorf("parser: a derive rule can constrain its fields only: `where each field: Interface`")
		}
		for _, bound := range constraint.Constraints {
			bounds = append(bounds, bound.InterfaceType)
		}
	}
	ctx.inRule = true
	defer func() { ctx.inRule = false }()
	var methods []*ast.FunctionDefinition
	for index := uint(0); index < node.NamedChildCount(); index++ {
		member := node.NamedChild(index)
		if nodeKind(member) != "method_member" {
			continue
		}
		method, err := ctx.parseFunctionDefinition(firstNamedChild(member))
		if err != nil {
			return nil, wrapParseError(member, err)
		}
		methods = append(methods, method)
	}
	rule := ast.NewDeriveRuleDefinition(collapseQualifiedIdentifier(parts), args, parameter, bounds, methods)
	annotateSpan(rule, node)
	return rule, nil
}

// isEachSubject reads `each field`, which the grammar takes for a type
// applied to an argument.
func isEachSubject(subject ast.TypeExpression) bool {
	applied, ok := subject.(*ast.GenericTypeExpression)
	if !ok || len(applied.Arguments) != 1 {
		return false
	}
	name, ok := applied.Base.(*ast.SimpleTypeExpression)
	_, single := applied.Arguments[0].(*ast.SimpleTypeExpression)
	return ok && single && name.Name != nil && name.Name.Name == "each"
}

func (ctx *parseContext) parseEachBinding(node *sitter.Node) (*ast.Identifier, error) {
	keyword, err := parseIdentifier(childByFieldName(node, "keyword"), ctx.source)
	if err != nil {
		return nil, err
	}
	if keyword.Name != "each" {
		return nil, fmt.Errorf("parser: unexpected name after `%s`", keyword.Name)
	}
	if !ctx.inRule {
		return nil, fmt.Errorf("parser: `each` stands for the fields of the struct in a `derive rule` only")
	}
	return parseIdentifier(childByFieldName(node, "binding"), ctx.source)
}

func (ctx *parseContext) parseEachStatement(node *sitter.Node) (ast.Statement, error) {
	binding, err := ctx.parseEachBinding(node)
	if err != nil {
		return nil, err
	}
	target, err := parseIdentifier(childByFieldName(node, "target"), ctx.source)
	if err != nil {
		return nil, err
	}
	body, err := ctx.parseBlock(childByFieldName(node, "body"))
	if err != nil {
		return nil, err
	}
	return annotateStatement(ast.NewEachStatement(binding, target, body), node), nil
}

func (ctx *parseContext) parseEachField(node *sitter.Node) (*ast.EachField, error) {
	binding, err := ctx.parseEachBinding(node)
	if err != nil {
		return nil, err
	}
	value, err := ctx.parseExpression(childByFieldName(node, "value"))
	if err != nil {
		return nil, err
	}
	each := ast.NewEachField(binding, value)
	annotateSpan(each, node)
	return each, nil
}
