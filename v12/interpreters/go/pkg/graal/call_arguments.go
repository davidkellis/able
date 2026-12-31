package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitCallArguments(sig *fnSig, call *ast.FunctionCall) error {
	args := completeCallArguments(sig.params, call.Arguments)
	if len(args) != len(sig.params) {
		return g.fail(call, "function %s expects %d arguments", sig.name, len(sig.params))
	}
	for i, arg := range args {
		if err := g.noteExpectedLambda(arg, sig.params[i]); err != nil {
			return err
		}
		prev, had := g.hint, g.hinted
		if sig.params[i].kind == kindFunc || sig.params[i].kind == kindArray {
			g.hint = sig.params[i]
			g.hinted = true
		}
		typ, at, err := g.emitArgument(arg, sig.params[i], call)
		g.hint, g.hinted = prev, had
		if err != nil {
			return err
		}
		typ, err = g.fitUnion(typ, sig.params[i])
		if err != nil {
			return err
		}
		if err := g.coerce(typ, sig.params[i], at); err != nil {
			return err
		}
	}
	return nil
}
