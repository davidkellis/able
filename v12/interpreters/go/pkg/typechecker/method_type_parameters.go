package typechecker

import "able/interpreter-go/pkg/ast"

// A method's type parameters are its own (spec 7.1.5, 10.1). One named like a
// parameter of the type it belongs to is renamed throughout the method, since
// Self still mentions the outer one.

const ownParameterMark = "'"

func separateMethodParameters(owner []*ast.GenericParameter, methods []*ast.FunctionDefinition) {
	outer := map[string]bool{}
	for _, param := range owner {
		if param != nil && param.Name != nil {
			outer[param.Name.Name] = true
		}
	}
	if len(outer) == 0 {
		return
	}
	for _, method := range methods {
		if method == nil {
			continue
		}
		renames := map[string]string{}
		for _, param := range method.GenericParams {
			if param != nil && param.Name != nil && !param.IsInferred && outer[param.Name.Name] {
				renames[param.Name.Name] = param.Name.Name + ownParameterMark
			}
		}
		renameTypeNames(method, renames)
	}
}

func renameTypeNames(root ast.Node, renames map[string]string) {
	if len(renames) == 0 {
		return
	}
	rename := func(id *ast.Identifier) {
		if id != nil && renames[id.Name] != "" {
			id.Name = renames[id.Name]
		}
	}
	ast.Walk(root, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.GenericParameter:
			rename(n.Name)
		case *ast.SimpleTypeExpression:
			rename(n.Name)
		case *ast.MemberAccessExpression: // K.make()
			if id, ok := n.Object.(*ast.Identifier); ok {
				rename(id)
			}
		case *ast.LambdaExpression, *ast.FunctionDefinition:
			var inner []*ast.GenericParameter
			if lambda, ok := n.(*ast.LambdaExpression); ok {
				inner = lambda.GenericParams
			} else {
				inner = n.(*ast.FunctionDefinition).GenericParams
			}
			if node == root || len(inner) == 0 {
				return true
			}
			kept := map[string]string{}
			for from, to := range renames {
				kept[from] = to
			}
			for _, param := range inner {
				if param != nil && param.Name != nil {
					delete(kept, param.Name.Name)
				}
			}
			if len(kept) == len(renames) {
				return true
			}
			renameTypeNames(node, kept)
			return false
		}
		return true
	})
}

// separateBinders renames the function's own type parameters that a type in
// subst mentions, so that substituting it cannot capture that type's.
func separateBinders(fn FunctionType, subst map[string]Type) FunctionType {
	renames := map[string]Type{}
	for _, param := range fn.TypeParams {
		if _, bound := subst[param.Name]; param.Name == "" || bound {
			continue
		}
		free := param.Name
		for substitutionMentions(subst, free) {
			free += ownParameterMark
		}
		if free != param.Name {
			renames[param.Name] = TypeParameterType{ParameterName: free}
		}
	}
	if len(renames) == 0 {
		return fn
	}
	params := make([]GenericParamSpec, len(fn.TypeParams))
	for i, param := range fn.TypeParams {
		if renamed, ok := renames[param.Name].(TypeParameterType); ok {
			param.Name = renamed.ParameterName
		}
		constraints := make([]Type, len(param.Constraints))
		for j, constraint := range param.Constraints {
			constraints[j] = substituteType(constraint, renames)
		}
		param.Constraints = constraints
		params[i] = param
	}
	where := append([]WhereConstraintSpec(nil), fn.Where...)
	for i, clause := range where {
		if renamed, ok := renames[clause.TypeParam].(TypeParameterType); ok {
			where[i].TypeParam = renamed.ParameterName
		}
		if clause.Subject != nil {
			where[i].Subject = substituteType(clause.Subject, renames)
		}
		where[i].Constraints = make([]Type, len(clause.Constraints))
		for j, constraint := range clause.Constraints {
			where[i].Constraints[j] = substituteType(constraint, renames)
		}
	}
	obligations := append([]ConstraintObligation(nil), fn.Obligations...)
	for i, obligation := range obligations {
		if renamed, ok := renames[obligation.TypeParam].(TypeParameterType); ok {
			obligations[i].TypeParam = renamed.ParameterName
		}
	}
	fn.Where, fn.Obligations = nil, obligations
	fn = substituteFunctionType(fn, renames)
	fn.TypeParams, fn.Where = params, where
	return fn
}

func substitutionMentions(subst map[string]Type, name string) bool {
	names := map[string]bool{name: true}
	for _, typ := range subst {
		if typeMentionsParameters(typ, names) {
			return true
		}
	}
	return false
}
