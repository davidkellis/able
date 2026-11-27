package graal

import "able/interpreter-go/pkg/ast"

// Canonical kernel methods retain ordinary declaration and callable identities.
// Their bodies delegate to the language/kernel carrier operations rather than
// interpreting the reference kernel's private storage handles. Static Array
// constructors bind Self through the same method specialization as nominal types.
func kernelMethodExport(fn *ast.FunctionDefinition, target ast.TypeExpression) *ast.FunctionDefinition {
	if fn == nil || fn.ID == nil {
		return nil
	}
	if methodIsStatic(fn, target) {
		base := target
		if applied, ok := base.(*ast.GenericTypeExpression); ok {
			base = applied.Base
		}
		name, named := typeNameOf(base)
		if !named || declaredKernelKind(name) != kindArray || fn.ID.Name != "new" && fn.ID.Name != "with_capacity" {
			return nil
		}
		var arguments []ast.Expression
		for _, parameter := range fn.Params {
			id, ok := parameter.Name.(*ast.Identifier)
			if !ok {
				return nil
			}
			arguments = append(arguments, ast.ID(id.Name))
		}
		copy := *fn
		copy.Body = ast.Block(ast.CallExpr(ast.Member(ast.ID("Self"), fn.ID.Name), arguments...))
		inheritSyntaxSource(fn, &copy)
		return &copy
	}
	if len(fn.Params) == 0 {
		return nil
	}
	var arguments []ast.Expression
	for _, parameter := range fn.Params[1:] {
		id, ok := parameter.Name.(*ast.Identifier)
		if !ok {
			return nil
		}
		arguments = append(arguments, ast.ID(id.Name))
	}
	receiver, ok := fn.Params[0].Name.(*ast.Identifier)
	if !ok {
		return nil
	}
	copy := *fn
	copy.Body = ast.Block(ast.CallExpr(ast.Member(ast.ID(receiver.Name), fn.ID.Name), arguments...))
	inheritSyntaxSource(fn, &copy)
	return &copy
}
