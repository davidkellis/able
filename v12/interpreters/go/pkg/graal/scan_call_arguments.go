package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) scanCallArguments(call *ast.FunctionCall) error {
	params := g.callArgumentParameters(call)
	if err := g.scanCallArgs(call.Arguments, params); err != nil {
		return err
	}
	if !g.inDynamicRealm() && len(params) == len(call.Arguments) && !containsPlaceholder(call) {
		if g.checkingUnreachableOperands && !g.callableArgumentsMatch(params, call.Arguments) {
			return g.fail(call, "function arguments do not match the selected signature")
		}
		for _, arg := range call.Arguments {
			if g.statementTerminates(arg) && !g.callableArgumentsMatch(params, call.Arguments, g.inDynamicRealm()) {
				return g.fail(call, "function arguments do not match the selected signature")
			}
		}
	}
	return nil
}

func (g *gen) scanCallArgs(args []ast.Expression, params []valType) error {
	for i, arg := range args {
		saved, hinted := g.hint, g.hinted
		if i < len(params) {
			g.hint, g.hinted = params[i], true
			if err := g.noteExpectedLambda(arg, params[i]); err != nil {
				g.hint, g.hinted = saved, hinted
				return err
			}
		} else {
			g.hinted = false
		}
		err := g.scanExpr(arg)
		g.hint, g.hinted = saved, hinted
		if err != nil {
			return err
		}
	}
	return nil
}

// passesPlaceholder reports a call one of whose arguments is `@` alone.
func passesPlaceholder(call *ast.FunctionCall) bool {
	return slices.ContainsFunc(call.Arguments, func(arg ast.Expression) bool {
		_, placeholder := arg.(*ast.PlaceholderExpression)
		return placeholder
	})
}

func (g *gen) callArgumentParameters(call *ast.FunctionCall) []valType {
	defer g.atStaticSite(call)()
	if parameters, known := g.kernelConstructorParameters(call); known {
		return parameters
	}
	if _, sig, found, err := g.genericLambdaCall(call); found {
		if err == nil {
			return sig.params
		}
		return nil
	}
	if id, ok := call.Callee.(*ast.Identifier); ok {
		if bound, ok := g.lookupBinding(id.Name); ok {
			if view := g.callableSignatureType(bound.typ); view.kind == kindFunc {
				return functionShape(view).params
			}
		}
		if group := functionGroup(g.fns[id.Name], g.generics[id.Name]); len(group) == 1 && group[0].generic && passesPlaceholder(call) {
			// The call is a function by itself: `@` has the type of its
			// parameter, and no specialization for it exists yet.
			params, err := g.partialFunctionParameters(group[0], call.Arguments, call.TypeArguments)
			if err != nil {
				return nil
			}
			return params
		}
		if sig, _, err := g.selectFunction(g.fns[id.Name], g.generics[id.Name], call); err == nil && sig != nil {
			return sig.params
		}
		if sig, found, err := g.methodFunctionSig(activeGlobals, id.Name, call); err == nil && found {
			return sig.params
		}
		return nil
	}
	if mem, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		if field, found, err := g.packageGlobal(mem); found && err == nil {
			if view := g.callableSignatureType(field.typ); view.kind == kindFunc {
				return functionShape(view).params
			}
		}
		if sig, _, found, err := g.packageFunction(call); found {
			if err == nil && sig != nil {
				return sig.params
			}
			return nil
		}
		if owner, ok := mem.Object.(*ast.Identifier); ok && !mem.Safe {
			if bound, exists := g.lookupBinding(owner.Name); !exists || bound.typ.kind == kindDefinition {
				if name, ok := mem.Member.(*ast.Identifier); ok {
					if g.boundStatic(mem) {
						// The bounds of the type parameter supply it, below.
					} else if sig, found, err := g.declaredStaticTarget(owner.Name, name.Name, call.Arguments, call.TypeArguments); found {
						if err == nil {
							return sig.params
						}
						return nil
					}
					if sig, found, err := g.staticInterfaceImpl(owner.Name, name.Name, call.Arguments, call.TypeArguments, mem); found {
						if err == nil {
							return sig.params
						}
						return nil
					}
					if sig, found, err := g.staticMethodTarget(owner.Name, name.Name, call.Arguments, call.TypeArguments); found && err == nil {
						return sig.params
					}
				}
			}
		}
		value, err := g.inferMemberReceiver(mem, call)
		if err != nil {
			return nil
		}
		if field, found := g.callableValueField(value, mem); found {
			if view := g.fieldCallableType(value, mem, field); view.kind == kindFunc {
				return functionShape(view).params
			}
		}
		id, ok := mem.Member.(*ast.Identifier)
		if !ok {
			return nil
		}
		candidate, found, err := g.memberCallable(value, id.Name, call.Arguments, call.TypeArguments, mem)
		if err == nil && found {
			if candidate.field != nil {
				return candidate.params
			}
			return candidate.params[1:]
		}
		if err == nil {
			if parameters, known := kernelArrayWriteParameters(value, id.Name); known {
				return parameters
			}
		}
		return nil
	}
	if typ, err := g.inferType(call.Callee); err == nil {
		if view := g.callableSignatureType(typ); view.kind == kindFunc {
			return functionShape(view).params
		}
	}
	return nil
}
