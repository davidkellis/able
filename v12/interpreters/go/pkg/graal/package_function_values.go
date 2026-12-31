package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) packageFunction(call *ast.FunctionCall) (*fnSig, *ast.FunctionCall, bool, error) {
	if sig, found, err := g.explicitImplementationFunction(call.Callee, call.Arguments, call.TypeArguments); found || err != nil {
		if err != nil {
			return nil, call, found, err
		}
		normalized := *call
		normalized.TypeArguments = nil // The selected implementation slot already bound them.
		sig, full, err := g.namedFunction(sig, nil, &normalized)
		return sig, full, true, err
	}
	mem, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || mem.Safe {
		return nil, call, false, nil
	}
	id, ok := mem.Object.(*ast.Identifier)
	if !ok || g.aliases[id.Name] == nil {
		return nil, call, false, nil
	}
	pkg := g.aliases[id.Name]
	member, ok := mem.Member.(*ast.Identifier)
	if !ok {
		return nil, call, true, g.fail(call, "package member must be a name")
	}
	if pkg.private[member.Name] {
		return nil, call, true, g.fail(call, "%s is private in %s", member.Name, pkg.full)
	}
	sig, normalized, err := g.namedFunction(pkg.fnByName[member.Name], pkg.generics[member.Name], call)
	if sig != nil || err != nil {
		return sig, normalized, true, err
	}
	if method, found, err := g.methodFunctionSig(pkg.types.globals, member.Name, call); found || err != nil {
		return method, call, true, err
	}
	return nil, call, true, g.fail(call, "%s.%s is not a function", id.Name, member.Name)
}

func (g *gen) packageFunctionValue(expr *ast.MemberAccessExpression) (*fnSig, bool, error) {
	id, ok := expr.Object.(*ast.Identifier)
	if !ok || g.aliases[id.Name] == nil {
		return nil, false, nil
	}
	pkg := g.aliases[id.Name]
	member, ok := expr.Member.(*ast.Identifier)
	if !ok {
		return nil, false, nil
	}
	if len(functionGroup(pkg.fnByName[member.Name], pkg.generics[member.Name])) == 0 && (pkg.types.globals == nil || len(pkg.types.globals.methodNames[member.Name]) == 0) {
		return nil, false, nil
	}
	if expr.Safe || pkg.private[member.Name] {
		return nil, true, g.fail(expr, "function %s is not available", member.Name)
	}
	if len(functionGroup(pkg.fnByName[member.Name], pkg.generics[member.Name])) == 0 {
		return g.methodValueSignature(pkg.types.globals, member)
	}
	sig, err := g.functionValueBinding(expr, member, pkg.fnByName[member.Name], pkg.generics[member.Name])
	return sig, true, err
}
