package graal

import "able/interpreter-go/pkg/ast"

// Type-qualified functions are exported declarations. A concrete qualifier
// selects that declaration before a same-named interface static. A constrained
// type variable retains its captured dictionary instead.
func (g *gen) declaredStaticTarget(owner, name string, args []ast.Expression, explicit []ast.TypeExpression) (*fnSig, bool, error) {
	typ, err := g.typeOf(ast.Ty(owner))
	if value, ok := g.definitionReceiver(owner); ok {
		typ, err = value, nil
	}
	if err != nil || len(typ.dictionaries) != 0 {
		return nil, false, nil
	}
	return g.staticMethodTarget(owner, name, args, explicit)
}

func (g *gen) emitDeclaredStaticTarget(owner, name string, args []ast.Expression, explicit []ast.TypeExpression) (valType, bool, error) {
	sig, found, err := g.declaredStaticTarget(owner, name, args, explicit)
	if !found || err != nil {
		return valType{}, found, err
	}
	if err := g.emitCallArguments(sig, &ast.FunctionCall{Arguments: args}); err != nil {
		return valType{}, true, err
	}
	g.a.invoke(0xb8, programClass, sig.jvm, sig.desc, false)
	return sig.ret, true, nil
}
