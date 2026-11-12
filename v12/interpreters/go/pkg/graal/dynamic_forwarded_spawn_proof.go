package graal

import "able/interpreter-go/pkg/ast"

// A generated entry calls an immutable, already selected declaration. It may
// inherit that body's proof only when forwarding introduces no conversions,
// omissions, literal substitution, captures, or return-context adaptation.
// The selected body still excludes live helpers and free names.
func (g *gen) dynamicForwardedSpawnIsPure(entry *fnSig) bool {
	target := entry.exportedTarget
	if target == nil || target == entry || target.exportedEntry || target.fn == nil || target.fn.Body == nil ||
		target.extern != nil || target.kernelDelegate || entry.inferReturn || target.inferReturn ||
		!entry.ret.same(target.ret) || len(entry.params) != len(target.params) ||
		len(entry.captureTypes) != 0 || len(target.captureTypes) != 0 || len(entry.fn.Body.Body) != 1 {
		return false
	}
	call, ok := entry.fn.Body.Body[0].(*ast.FunctionCall)
	if !ok || len(call.Arguments) != len(entry.params) || len(entry.fn.Params) != len(entry.params) {
		return false
	}
	for index, parameter := range entry.fn.Params {
		name, named := parameter.Name.(*ast.Identifier)
		argument, forwarded := call.Arguments[index].(*ast.Identifier)
		if !named || !forwarded || name.Name != argument.Name || !entry.params[index].same(target.params[index]) {
			return false
		}
	}
	// Include forwarding syntax in the existing scheduler cost bound.
	cost := 0
	for _, body := range []*ast.BlockExpression{entry.fn.Body, target.fn.Body} {
		ast.Walk(body, func(node ast.Node) bool { cost++; return cost <= schedulerQuantum })
	}
	if cost > schedulerQuantum {
		return false
	}
	context := g.inferenceContext(target)
	return context.callableTaskProof(&ast.LambdaExpression{Params: target.fn.Params, Body: target.fn.Body}, target)
}
