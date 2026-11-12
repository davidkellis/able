package graal

import "able/interpreter-go/pkg/ast"

// Receiver evidence and explicit method arguments use the same completion rule
// as free functions. Explicit types must resolve before entering method scope.
func (g *gen) completeBoundMethodArguments(m *methodTarget, offset int, bound map[string]valType, args []ast.Expression, explicit []ast.TypeExpression, parameters []*ast.GenericParameter) []ast.Expression {
	home := &pkgScope{types: m.types, structs: m.structs, ifaces: m.ifaces}
	if m.site != nil && m.site.home != nil {
		home = m.site.home
	}
	declaration := &fnSig{generic: true, fn: m.fn, home: home, subst: bound}
	for _, parameter := range parameters {
		declaration.typeParams = append(declaration.typeParams, parameter.Name.Name)
	}
	call := &ast.FunctionCall{Arguments: append(make([]ast.Expression, offset), args...), TypeArguments: explicit}
	return completeFunctionCall(declaration, call, g.structs, g.ifaces, g.subst).Arguments[offset:]
}
