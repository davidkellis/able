package graal

import "able/interpreter-go/pkg/ast"

// inferSignatureGenerics gives interface method signatures the implicit
// generic parameters of §10.1: a type name in a signature that names no
// type, interface type parameter or Self binder is a type parameter of that
// method (`fn apply(self: Self, x: U) -> U`).
func inferSignatureGenerics(sigs []*ast.FunctionSignature, bound []string, structs map[string]*structLayout, ifaces map[string]*ifaceLayout) {
	for _, sig := range sigs {
		if sig == nil || sig.Name == nil {
			continue
		}
		probe := &ast.FunctionDefinition{ID: sig.Name, Params: sig.Params, ReturnType: sig.ReturnType, GenericParams: sig.GenericParams}
		inferFreeGenerics(probe, bound, structs, ifaces)
		sig.GenericParams = probe.GenericParams
		sig.WhereClause = settleConstructorParameters(sig.GenericParams, ast.SignatureTypes(sig.Params, sig.ReturnType), sig.WhereClause, ifaces)
	}
}
