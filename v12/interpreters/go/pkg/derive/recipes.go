package derive

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const defaultHelperName = "$deriveDefault"

func kernelName(name string) string {
	return "$deriveKernel" + name
}

func defaultHelper() *ast.FunctionDefinition {
	return ast.Fn(defaultHelperName, nil,
		[]ast.Statement{ast.CallExpr(ast.Member(ast.ID("T"), "default"))}, ast.Ty("T"),
		[]*ast.GenericParameter{ast.GenericParam("T", ast.InterfaceConstr(ast.Ty("Default")))}, nil, false, true)
}

func derivedMethod(name, result string, body ...ast.Statement) *ast.FunctionDefinition {
	var returned ast.TypeExpression = ast.Ty(result)
	params := []*ast.FunctionParameter{ast.Param("self", ast.Ty("Self"))}
	switch name {
	case "eq", "cmp", "partial_cmp":
		params = append(params, ast.Param("other", ast.Ty("Self")))
		if name == "partial_cmp" {
			returned = ast.NewNullableTypeExpression(returned)
		}
	case "hash":
		params = append(params, ast.Param("hasher", ast.Ty(kernelName("Hasher"))))
	case "default":
		params = nil
	}
	return ast.Fn(name, params, body, returned, nil, nil, false, false)
}

func ifaceMethod(iface, method string, args ...ast.Expression) *ast.FunctionCall {
	return ast.CallExpr(ast.Member(ast.ID(kernelName(iface)), method), args...)
}

func fieldMember(receiver string, decl *ast.StructDefinition, index int) ast.Expression {
	if decl.Kind == ast.StructKindPositional {
		return ast.Member(ast.ID(receiver), ast.Int(int64(index)))
	}
	return ast.Member(ast.ID(receiver), decl.Fields[index].Name.Name)
}

func structMethods(target ast.TypeExpression, recipe string, decl *ast.StructDefinition, fieldTypes []ast.TypeExpression, lookup Lookup) []*ast.FunctionDefinition {
	var methods []*ast.FunctionDefinition
	iface := recipe
	switch recipe {
	case "PartialEq", "Eq":
		var body ast.Expression = ast.Bool(true)
		for index := len(decl.Fields) - 1; index >= 0; index-- {
			left, right := fieldMember("self", decl, index), fieldMember("other", decl, index)
			var equal ast.Expression = ifaceMethod(iface, "eq", left, right)
			if equalityUsesUnionRule(fieldTypes[index], lookup) {
				equal = ast.Bin("==", left, right)
			}
			body = ast.Bin("&&", equal, body)
		}
		methods = append(methods, derivedMethod("eq", "bool", body))
	case "Hash":
		body := make([]ast.Statement, 0, len(decl.Fields))
		for index := range decl.Fields {
			body = append(body, ifaceMethod(iface, "hash", fieldMember("self", decl, index), ast.ID("hasher")))
		}
		methods = append(methods, derivedMethod("hash", "void", body...))
	case "Clone", "Default":
		fields := make([]*ast.StructFieldInitializer, len(decl.Fields))
		for index, field := range decl.Fields {
			var value ast.Expression
			if recipe == "Clone" {
				value = ifaceMethod(iface, "clone", fieldMember("self", decl, index))
			} else {
				value = ast.CallTS(defaultHelperName, []ast.TypeExpression{fieldTypes[index]})
			}
			fields[index] = ast.NewStructFieldInitializer(value, field.Name, false)
		}
		name, args := namedType(target)
		value := ast.StructLit(fields, decl.Kind == ast.StructKindPositional, name, nil, args)
		method := "clone"
		if recipe == "Default" {
			method = "default"
		}
		methods = append(methods, derivedMethod(method, "Self", value))
	case "PartialOrd":
		methods = append(methods, structureComparison(iface, "partial_cmp", decl))
	case "Ord":
		methods = append(methods, structureComparison(iface, "cmp", decl)) // partial_cmp follows from it
	}
	return methods
}

func equalityUsesUnionRule(typ ast.TypeExpression, lookup Lookup) bool {
	for depth := 0; depth < 32; depth++ {
		switch typ.(type) {
		case *ast.NullableTypeExpression, *ast.UnionTypeExpression:
			return true
		}
		name, _ := namedType(typ)
		declaration, scope := lookup(name)
		switch value := declaration.(type) {
		case *ast.UnionDefinition:
			return true
		case *ast.TypeAliasDefinition:
			typ = value.TargetType
			if scope != nil {
				lookup = scope
			}
		default:
			return false
		}
	}
	return false
}

// structureComparison compares field by field. Each field's own result is
// returned as it is, which costs less than joining the results of a match.
func structureComparison(iface, method string, decl *ast.StructDefinition) *ast.FunctionDefinition {
	var body []ast.Statement
	for index := range decl.Fields {
		comparison := ifaceMethod(iface, method, fieldMember("self", decl, index), fieldMember("other", decl, index))
		if index == len(decl.Fields)-1 {
			body = append(body, comparison)
			break
		}
		name := fmt.Sprintf("ordering%d", index)
		body = append(body, ast.Assign(ast.ID(name), comparison), ast.Match(ast.ID(name),
			ast.Mc(ast.StructP(nil, false, kernelName("Equal")), ast.Block()),
			ast.Mc(ast.NewWildcardPattern(), ast.Block(ast.Ret(ast.ID(name))))))
	}
	if len(body) == 0 {
		body = append(body, ast.ID(kernelName("Equal")))
	}
	return derivedMethod(method, kernelName("Ordering"), body...)
}

func memberPattern(member ast.TypeExpression, binding string) ast.Pattern {
	name, _ := namedType(member)
	if name == "nil" {
		return ast.NewLiteralPattern(ast.Nil())
	}
	return ast.TypedP(ast.ID(binding), member)
}

func unionMethods(recipe string, members []ast.TypeExpression) []*ast.FunctionDefinition {
	clauses := make([]*ast.MatchClause, 0, len(members))
	iface := recipe
	for _, member := range members {
		name, _ := namedType(member)
		var body ast.Expression
		switch recipe {
		case "Hash":
			if name == "nil" {
				kind := ast.IntegerTypeU8
				body = ast.CallExpr(ast.Member(ast.ID("hasher"), "write_u8"), ast.IntTyped(0, &kind))
			} else {
				body = ifaceMethod(iface, "hash", ast.ID("left"), ast.ID("hasher"))
			}
		case "Clone":
			body = ifaceMethod(iface, "clone", ast.ID("left"))
			if name == "nil" {
				body = ast.Nil()
			}
		case "Eq", "PartialEq":
			var sameMember ast.Expression = ast.Bool(true)
			if name != "nil" {
				sameMember = ifaceMethod(iface, "eq", ast.ID("left"), ast.ID("right"))
			}
			body = ast.Match(ast.ID("other"), ast.Mc(memberPattern(member, "right"), sameMember), ast.Mc(ast.NewWildcardPattern(), ast.Bool(false)))
		}
		clauses = append(clauses, ast.Mc(memberPattern(member, "left"), body))
	}
	result := ast.Match(ast.ID("self"), clauses...)
	switch recipe {
	case "Hash":
		return []*ast.FunctionDefinition{derivedMethod("hash", "void", result)}
	case "Clone":
		return []*ast.FunctionDefinition{derivedMethod("clone", "Self", result)}
	default:
		return []*ast.FunctionDefinition{derivedMethod("eq", "bool", result)}
	}
}
