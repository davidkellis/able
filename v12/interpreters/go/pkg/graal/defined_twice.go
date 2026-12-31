package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// rejectUnusableFunctions applies to code supplied at run time what the checker
// says about functions defined twice and recursion without an end.
func rejectUnusableFunctions(file string, module *ast.Module) error {
	if err := rejectDefinedTwice(file, module); err != nil {
		return err
	}
	return rejectEndlessRecursion(file, module)
}

// rejectDefinedTwice reports the second of two functions of a package that no
// call can tell apart (spec 7.7), a method counting with its receiver as the
// first parameter. The checker does so for checked code.
func rejectDefinedTwice(file string, module *ast.Module) error {
	seen := map[string]bool{}
	add := func(name string, fn *ast.FunctionDefinition, owner *ast.MethodsDefinition) error {
		key := name + "(" + parameterKey(fn, owner)
		if seen[key] {
			return fmt.Errorf("%s:%d: duplicate declaration '%s'", file, lineOf(fn), name)
		}
		seen[key] = true
		return nil
	}
	for _, stmt := range module.Body {
		switch def := stmt.(type) {
		case *ast.FunctionDefinition:
			if def.ID == nil {
				continue
			}
			if err := add(def.ID.Name, def, nil); err != nil {
				return err
			}
		case *ast.MethodsDefinition:
			for _, fn := range def.Definitions {
				if fn == nil || fn.ID == nil {
					continue
				}
				name := fn.ID.Name
				if methodIsStatic(fn, def.TargetType) {
					name = ast.TypeLabel(def.TargetType) + "." + name
				}
				if err := add(name, fn, def); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// parameterKey writes the parameter types of a function with its type
// parameters numbered in the order of their use, and their bounds.
func parameterKey(fn *ast.FunctionDefinition, owner *ast.MethodsDefinition) string {
	generics, where := fn.GenericParams, fn.WhereClause
	names := map[string]ast.TypeExpression{}
	if owner != nil {
		generics = append(append([]*ast.GenericParameter(nil), owner.GenericParams...), generics...)
		where = append(append([]*ast.WhereClauseConstraint(nil), owner.WhereClause...), where...)
		names["Self"] = owner.TargetType
	}
	parameters, bounds := map[string]bool{}, map[string][]string{}
	for _, param := range generics {
		if param == nil || param.Name == nil {
			continue
		}
		parameters[param.Name.Name] = true
		for _, constraint := range param.Constraints {
			bounds[param.Name.Name] = append(bounds[param.Name.Name], ast.TypeLabel(constraint.InterfaceType))
		}
	}
	for _, clause := range where {
		name := ast.TypeLabel(clause.TypeParam)
		for _, constraint := range clause.Constraints {
			bounds[name] = append(bounds[name], ast.TypeLabel(constraint.InterfaceType))
		}
	}
	var key strings.Builder
	numbered := map[string]ast.TypeExpression{}
	for i, param := range fn.Params {
		typ := param.ParamType
		if id, ok := param.Name.(*ast.Identifier); ok && typ == nil && i == 0 && owner != nil && id.Name == "self" {
			typ = ast.Ty("Self")
		}
		if typ == nil {
			fmt.Fprintf(&key, "?%d, ", i)
			continue
		}
		typ, _ = substituteTypeExprNames(typ, names, map[string]bool{"Self": owner != nil})
		ast.Walk(typ, func(node ast.Node) bool {
			if simple, ok := node.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
				if name := simple.Name.Name; parameters[name] && numbered[name] == nil {
					numbered[name] = ast.Ty(fmt.Sprintf("$%d:%s", len(numbered), strings.Join(bounds[name], "+")))
				}
			}
			return true
		})
		typ, _ = substituteTypeExprNames(typ, numbered, parameters)
		key.WriteString(ast.TypeLabel(typ) + ", ")
	}
	return key.String()
}
