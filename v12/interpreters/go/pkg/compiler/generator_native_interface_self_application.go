package compiler

import "able/interpreter-go/pkg/ast"

// A method that applies its own interface to other arguments (for example
// `Iterator T`'s `fn enumerate(self) -> Iterator (Indexed T)`) would make the
// native shape of `Iterator X` require `Iterator (Indexed X)`, then
// `Iterator (Indexed (Indexed X))`, without end. Such methods stay out of the
// native interface shape and are reached through dynamic dispatch.
func signatureAppliesOwnerToOtherArguments(def *ast.InterfaceDefinition, sig *ast.FunctionSignature) bool {
	if def == nil || def.ID == nil || sig == nil {
		return false
	}
	own := make([]string, 0, len(def.GenericParams))
	for _, param := range def.GenericParams {
		if param == nil || param.Name == nil {
			return false
		}
		own = append(own, param.Name.Name)
	}
	if appliesInterfaceToOtherArguments(sig.ReturnType, def.ID.Name, own) {
		return true
	}
	for _, param := range sig.Params {
		if param != nil && appliesInterfaceToOtherArguments(param.ParamType, def.ID.Name, own) {
			return true
		}
	}
	return false
}

func appliesInterfaceToOtherArguments(expr ast.TypeExpression, name string, own []string) bool {
	switch t := expr.(type) {
	case *ast.GenericTypeExpression:
		if t == nil {
			return false
		}
		if base, ok := t.Base.(*ast.SimpleTypeExpression); ok && base != nil && base.Name != nil && base.Name.Name == name && !ownArguments(t.Arguments, own) {
			return true
		}
		for _, arg := range t.Arguments {
			if appliesInterfaceToOtherArguments(arg, name, own) {
				return true
			}
		}
	case *ast.NullableTypeExpression:
		return t != nil && appliesInterfaceToOtherArguments(t.InnerType, name, own)
	case *ast.ResultTypeExpression:
		return t != nil && appliesInterfaceToOtherArguments(t.InnerType, name, own)
	case *ast.UnionTypeExpression:
		if t == nil {
			return false
		}
		for _, member := range t.Members {
			if appliesInterfaceToOtherArguments(member, name, own) {
				return true
			}
		}
	case *ast.FunctionTypeExpression:
		if t == nil {
			return false
		}
		if appliesInterfaceToOtherArguments(t.ReturnType, name, own) {
			return true
		}
		for _, param := range t.ParamTypes {
			if appliesInterfaceToOtherArguments(param, name, own) {
				return true
			}
		}
	}
	return false
}

func ownArguments(args []ast.TypeExpression, own []string) bool {
	if len(args) != len(own) {
		return false
	}
	for i, arg := range args {
		simple, ok := arg.(*ast.SimpleTypeExpression)
		if !ok || simple == nil || simple.Name == nil || simple.Name.Name != own[i] {
			return false
		}
	}
	return true
}
