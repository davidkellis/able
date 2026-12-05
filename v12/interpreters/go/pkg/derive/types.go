package derive

import (
	"fmt"
	"strconv"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func namedType(expr ast.TypeExpression) (string, []ast.TypeExpression) {
	var args []ast.TypeExpression
	if generic, ok := expr.(*ast.GenericTypeExpression); ok {
		expr, args = generic.Base, generic.Arguments
	}
	if simple, ok := expr.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
		return simple.Name.Name, args
	}
	return "", nil
}

func resolveTarget(expr ast.TypeExpression, lookup Lookup, visited map[*ast.TypeAliasDefinition]bool) (ast.Statement, []ast.TypeExpression, error) {
	name, args := namedType(expr)
	if name == "" {
		return nil, nil, fmt.Errorf("derive needs a struct or union type: %s", ast.TypeLabel(expr))
	}
	decl, scope := lookup(name)
	if alias, ok := decl.(*ast.TypeAliasDefinition); ok {
		if visited[alias] {
			return nil, nil, fmt.Errorf("derive target alias %s is recursive", name)
		}
		bindings, err := bindArguments(alias.GenericParams, args, name)
		if err != nil {
			return nil, nil, err
		}
		if visited == nil {
			visited = make(map[*ast.TypeAliasDefinition]bool)
		}
		visited[alias] = true
		if scope == nil {
			scope = lookup
		}
		return resolveTarget(substitute(alias.TargetType, bindings), scope, visited)
	}
	return decl, args, nil
}

func bindArguments(params []*ast.GenericParameter, args []ast.TypeExpression, target string) (map[string]ast.TypeExpression, error) {
	if len(params) != len(args) {
		return nil, fmt.Errorf("cannot derive for %s: expected %d type arguments, got %d", target, len(params), len(args))
	}
	if len(params) == 0 {
		return nil, nil
	}
	bindings := make(map[string]ast.TypeExpression, len(params))
	for index, param := range params {
		bindings[param.Name.Name] = args[index]
	}
	return bindings, nil
}

func substitute(expr ast.TypeExpression, bindings map[string]ast.TypeExpression) ast.TypeExpression {
	if len(bindings) == 0 {
		return expr
	}
	switch typ := expr.(type) {
	case *ast.SimpleTypeExpression:
		if typ.Name != nil && bindings[typ.Name.Name] != nil {
			return bindings[typ.Name.Name]
		}
	case *ast.GenericTypeExpression:
		return ast.NewGenericTypeExpression(substitute(typ.Base, bindings), substituteAll(typ.Arguments, bindings))
	case *ast.NullableTypeExpression:
		return ast.NewNullableTypeExpression(substitute(typ.InnerType, bindings))
	case *ast.ResultTypeExpression:
		return ast.NewResultTypeExpression(substitute(typ.InnerType, bindings))
	case *ast.UnionTypeExpression:
		return ast.NewUnionTypeExpression(substituteAll(typ.Members, bindings))
	case *ast.FunctionTypeExpression:
		return ast.NewFunctionTypeExpression(substituteAll(typ.ParamTypes, bindings), substitute(typ.ReturnType, bindings))
	}
	return expr
}

func substituteAll(types []ast.TypeExpression, bindings map[string]ast.TypeExpression) []ast.TypeExpression {
	out := make([]ast.TypeExpression, len(types))
	for index, typ := range types {
		out[index] = substitute(typ, bindings)
	}
	return out
}

func isPrimitiveType(name string) bool {
	switch name {
	case "bool", "char", "String", "string", "f32", "f64", "nil", "void":
		return true
	}
	if len(name) > 1 && (name[0] == 'u' || name[0] == 'i') {
		bits, err := strconv.Atoi(name[1:])
		if err == nil && (bits == 8 || bits == 16 || bits == 32 || bits == 64 || bits == 128) {
			return true
		}
	}
	return false
}

func inferBounds(impl *ast.ImplementationDefinition, recipe string, fields []ast.TypeExpression, lookup Lookup) []*ast.WhereClauseConstraint {
	used := make(map[string]bool)
	for _, field := range fields {
		ast.Walk(field, func(node ast.Node) bool {
			if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
				used[simple.Name.Name] = true
			}
			return true
		})
	}
	_, args := namedType(impl.TargetType)
	var bounds []*ast.WhereClauseConstraint
	for _, arg := range args {
		ast.Walk(arg, func(node ast.Node) bool {
			simple, ok := node.(*ast.SimpleTypeExpression)
			if !ok || simple.Name == nil {
				return true
			}
			name := simple.Name.Name
			if !used[name] || knownTypeName(name, lookup) {
				return true
			}
			delete(used, name)
			iface := ast.TypeExpression(ast.Ty(impl.InterfaceName.Name))
			if recipe == "PartialEq" || recipe == "PartialOrd" {
				iface = ast.Gen(iface, ast.Ty(name))
			}
			bounds = append(bounds, ast.WhereConstraint(ast.Ty(name), ast.InterfaceConstr(iface)))
			return true
		})
	}
	return bounds
}

func knownTypeName(name string, lookup Lookup) bool {
	if strings.ContainsRune(name, '.') {
		return true
	}
	switch name {
	case "Array", "Error", "Future", "Iterator", "Channel", "Mutex", "Range", "Option", "Result", "Ordering":
		return true
	}
	if isPrimitiveType(name) {
		return true
	}
	decl, _ := lookup(name)
	return decl != nil
}
