package graal

import "able/interpreter-go/pkg/ast"

// The receiver is already on the stack. It and each argument are evaluated
// exactly once, in source order, regardless of the selected calling convention.
func (g *gen) emitMemberCallable(value valType, name string, args []ast.Expression, explicit []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	candidate, found, err := g.memberCallable(value, name, args, explicit, at)
	if !found || err != nil {
		return valType{}, found, err
	}
	offset := 1
	if candidate.closure != nil {
		if err := g.prepareLexicalCallable(candidate, value, at); err != nil {
			return valType{}, true, err
		}
	} else if candidate.field != nil {
		g.a.loadField(value.class, candidate.field.name, candidate.field.typ)
		offset = 0
	} else if err := g.coerce(methodPrerequisiteType(value, candidate), candidate.params[0], at); err != nil {
		return valType{}, true, err
	}
	for i, arg := range candidate.arguments {
		want := candidate.params[i+offset]
		if err := g.noteExpectedLambda(arg, want); err != nil {
			return valType{}, true, err
		}
		got, err := g.emitExpected(arg, want)
		if err != nil {
			return valType{}, true, err
		}
		if err := g.coerce(methodPrerequisiteType(got, candidate), want, arg); err != nil {
			return valType{}, true, err
		}
	}
	return g.invokeMemberCandidate(candidate, value, at)
}

func (g *gen) invokeMemberCandidate(candidate *callableCandidate, value valType, at ast.Node) (valType, bool, error) {
	if candidate.closure != nil {
		if err := g.invokeLexicalCallable(candidate); err != nil {
			return valType{}, true, err
		}
	} else if candidate.field != nil {
		if err := g.invokeFunctionValue(candidate.field.typ, at); err != nil {
			return valType{}, true, err
		}
	} else if candidate.sig != nil {
		g.a.invoke(0xb8, programClass, candidate.sig.jvm, candidate.sig.desc, false)
	} else {
		bound := candidate.bound
		if (value.kind == kindInterface || bound.iface.className == errorClass) && bound.sig == nil && bound.jvm == "" {
			g.a.invokeInterface(bound.iface.className, interfaceMethodJVM(bound.method), methodDesc(bound.method.params, bound.method.ret))
			if bound.method.selfRet && !bound.method.ret.same(candidate.ret) {
				g.a.checkcast(candidate.ret.class)
			}
		} else if bound.sig != nil {
			g.a.invoke(0xb8, programClass, bound.sig.jvm, bound.sig.desc, false)
			if bound.method.selfRet && bound.sig.ret.kind == kindInterface && !bound.sig.ret.same(value) {
				if err := g.unwrapInterfaceSelf(candidate.ret, bound.sig.params[0], at); err != nil {
					return valType{}, true, err
				}
			}
		} else {
			g.a.invoke(0xb8, programClass, bound.jvm, methodDesc(candidate.params, candidate.ret), false)
		}
	}
	return candidate.ret, true, nil
}
