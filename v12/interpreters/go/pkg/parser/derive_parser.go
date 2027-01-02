package parser

import (
	"fmt"
	"slices"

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
	return impls, ctx.parseUnionForm(declaration, impls)
}

// parseUnionForm reads how the derives write a union:
// `with field "type" { Circle: "circle" }`.
func (ctx *parseContext) parseUnionForm(declaration *sitter.Node, impls []ast.Statement) error {
	var kind *ast.StringLiteral
	if node := childByFieldName(declaration, "kind_field"); node != nil {
		if err := ctx.expectFieldOption(declaration); err != nil {
			return err
		}
		literal, err := ctx.parseExpression(node)
		if err != nil {
			return err
		}
		kind, _ = literal.(*ast.StringLiteral)
	}
	var names []ast.DerivedField
	if list := childByFieldName(declaration, "names"); list != nil {
		for index := uint(0); index < list.NamedChildCount(); index++ {
			entry := list.NamedChild(index)
			if nodeKind(entry) != "derive_name" {
				continue
			}
			parts, err := ctx.parseQualifiedIdentifier(childByFieldName(entry, "member"))
			if err != nil {
				return err
			}
			literal, err := ctx.parseExpression(childByFieldName(entry, "name"))
			if err != nil {
				return err
			}
			name, ok := literal.(*ast.StringLiteral)
			if !ok {
				return fmt.Errorf("parser: the name of a member is a string literal")
			}
			names = append(names, ast.DerivedField{Name: name.Value, Type: ast.Ty(collapseQualifiedIdentifier(parts).Name)})
		}
	}
	for _, statement := range impls {
		if impl, ok := statement.(*ast.ImplementationDefinition); ok {
			impl.KindField, impl.MemberNames = ast.Copy(kind), slices.Clone(names)
		}
	}
	return nil
}

// expectFieldOption checks the word after `with`.
func (ctx *parseContext) expectFieldOption(node *sitter.Node) error {
	option, err := parseIdentifier(childByFieldName(node, "option"), ctx.source)
	if err == nil && option.Name != "field" {
		err = fmt.Errorf("parser: expected `with field`, found `with %s`", option.Name)
	}
	return err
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
	isUnion := nodeKind(childByFieldName(node, "kind")) == "union"
	var kindField *ast.Identifier
	if name := childByFieldName(node, "kind_field"); name != nil {
		if err := ctx.expectFieldOption(node); err != nil {
			return nil, err
		}
		if !isUnion {
			return nil, fmt.Errorf("parser: `with field` is for a rule for unions: the field says which member a value has")
		}
		if kindField, err = parseIdentifier(name, ctx.source); err != nil {
			return nil, err
		}
	}
	constraints := map[string][]ast.TypeExpression{}
	for _, constraint := range where {
		quantifier := quantifierOf(constraint.TypeParam)
		if quantifier != "each" && (!isUnion || quantifier != "one" && quantifier != "empty") {
			if isUnion {
				return nil, fmt.Errorf("parser: a derive rule can constrain the members only: `where each member: Interface`, `one member: Interface` for what at most one of them may be, `empty member: Interface` for what those without fields count as")
			}
			return nil, fmt.Errorf("parser: a derive rule can constrain its fields only: `where each field: Interface`")
		}
		for _, bound := range constraint.Constraints {
			constraints[quantifier] = append(constraints[quantifier], bound.InterfaceType)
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
	rule := ast.NewDeriveRuleDefinition(collapseQualifiedIdentifier(parts), args, parameter, constraints["each"], methods)
	rule.IsUnion, rule.KindField = isUnion, kindField
	rule.SingleBounds, rule.EmptyBounds = constraints["one"], constraints["empty"]
	annotateSpan(rule, node)
	return rule, nil
}

// quantifierOf gives the first word of `each field`, which the grammar takes
// for a type applied to an argument.
func quantifierOf(subject ast.TypeExpression) string {
	applied, ok := subject.(*ast.GenericTypeExpression)
	if !ok || len(applied.Arguments) != 1 {
		return ""
	}
	name, ok := applied.Base.(*ast.SimpleTypeExpression)
	if _, single := applied.Arguments[0].(*ast.SimpleTypeExpression); !ok || !single || name.Name == nil {
		return ""
	}
	return name.Name.Name
}

// parseEachEmpty reads the word between `each` and the name it binds.
func (ctx *parseContext) parseEachEmpty(node *sitter.Node) (bool, error) {
	modifier := childByFieldName(node, "modifier")
	if modifier == nil {
		return false, nil
	}
	word, err := parseIdentifier(modifier, ctx.source)
	if err == nil && word.Name != "empty" {
		err = fmt.Errorf("parser: expected `each member` or `each empty member`, found `each %s`", word.Name)
	}
	return true, err
}

// parseMatchEach reads `case each member => value`.
func (ctx *parseContext) parseMatchEach(node *sitter.Node) (*ast.MatchClause, error) {
	binding, err := ctx.parseEachBinding(node)
	if err != nil {
		return nil, err
	}
	empty, err := ctx.parseEachEmpty(node)
	if err != nil {
		return nil, err
	}
	body, err := ctx.parseClauseBody(node)
	if err != nil {
		return nil, err
	}
	clause := ast.NewMatchClause(nil, body, nil)
	clause.Each, clause.OfEmpty = binding, empty
	annotateSpan(clause, node)
	return clause, nil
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
		return nil, fmt.Errorf("parser: `each` stands for the fields or members of the type in a `derive rule` only")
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
	each := ast.NewEachStatement(binding, target, body)
	if each.OfEmpty, err = ctx.parseEachEmpty(node); err != nil {
		return nil, err
	}
	return annotateStatement(each, node), nil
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
