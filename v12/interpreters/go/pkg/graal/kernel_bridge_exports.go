package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) packageScalarBridge(call *ast.FunctionCall) (*ast.FunctionCall, bool) {
	mem, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok || mem.Safe {
		return nil, false
	}
	id, ok := mem.Object.(*ast.Identifier)
	if !ok {
		return nil, false
	}
	pkg := g.aliases[id.Name]
	if pkg == nil || pkg.types.globals == nil {
		return nil, false
	}
	member, ok := mem.Member.(*ast.Identifier)
	if !ok {
		return nil, false
	}
	canonical := pkg.types.globals.bridgeNames[member.Name]
	if canonical == "" {
		return nil, false
	}
	rewritten := *call
	rewritten.Callee = ast.ID(canonical)
	return &rewritten, true
}
