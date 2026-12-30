package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitPackageCall(call *ast.FunctionCall) (valType, bool, error) {
	if rewritten, ok := g.packageScalarBridge(call); ok {
		return g.emitKernelBridge(rewritten, true)
	}
	sig, ok, err := g.preparePackageCall(call)
	if !ok || err != nil {
		return valType{}, ok, err
	}
	if _, err := g.functionReturn(sig); err != nil {
		return valType{}, true, err
	}
	ret, err := g.callStatic(sig)
	return ret, true, err
}

func (g *gen) preparePackageCall(call *ast.FunctionCall) (*fnSig, bool, error) {
	sig, normalized, found, err := g.packageFunction(call)
	if !found || err != nil {
		return nil, found, err
	}
	return sig, true, g.emitCallArguments(sig, normalized)
}

func (g *gen) packageCallType(mem *ast.MemberAccessExpression, call *ast.FunctionCall) (valType, bool, error) {
	if rewritten, ok := g.packageScalarBridge(call); ok {
		return g.kernelBridgeType(rewritten, true)
	}
	sig, _, found, err := g.packageFunction(call)
	if !found || err != nil {
		return valType{}, found, err
	}
	return sig.ret, true, nil
}
