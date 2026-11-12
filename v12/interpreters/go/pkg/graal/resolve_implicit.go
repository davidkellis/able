package graal

import "able/interpreter-go/pkg/ast"

func firstParameterID(params []*ast.FunctionParameter) *ast.Identifier {
	if len(params) == 0 || params[0] == nil {
		return nil
	}
	switch name := params[0].Name.(type) {
	case *ast.Identifier:
		return name
	case *ast.TypedPattern:
		id, _ := name.Pattern.(*ast.Identifier)
		return id
	}
	return nil
}

// Resolve before capture analysis: an implicit read is a lexical use of the
// current function's first parameter, even when another binding is named self.
func (r *bindingResolver) implicitMember(expr *ast.ImplicitMemberExpression) (*ast.MemberAccessExpression, error) {
	if expr == nil || expr.Member == nil {
		return nil, r.fail(expr, "implicit member is missing a name")
	}
	if r.receiver == nil {
		return nil, r.fail(expr, "implicit member requires a first parameter")
	}
	object := ast.NewIdentifier(r.receiver.Name)
	ast.SetSpan(object, expr.Span())
	member := ast.NewMemberAccessExpression(object, expr.Member)
	if name := r.lookup(expr.Member.Name); name != "" {
		lexicalUFCSNames[expr.Member] = name
	}
	ast.SetSpan(member, expr.Span())
	return member, nil
}
