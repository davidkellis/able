package graal

import "able/interpreter-go/pkg/ast"

// The receiver is already on the stack. It and each argument are evaluated
// exactly once, in source order, regardless of the selected calling convention.
func (g *gen) emitMemberCallable(value valType, name string, args []ast.Expression, explicit []ast.TypeExpression, at ast.Node) (valType, bool, error) {
	candidate, found, err := g.memberCallable(value, name, args, explicit, at)
	if !found || err != nil {
		return valType{}, found, err
	}
	return g.emitCandidate(candidate, value, at)
}

// emitCandidate calls the candidate on the value on the stack.
func (g *gen) emitCandidate(candidate *callableCandidate, value valType, at ast.Node) (valType, bool, error) {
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
		got, region, err := g.emitArgument(arg, want, at)
		if err != nil {
			return valType{}, true, err
		}
		if err := g.coerce(methodPrerequisiteType(got, candidate), want, region); err != nil {
			return valType{}, true, err
		}
	}
	return g.callCandidate(candidate, value, at, g.callStatic)
}

// invokeMemberCandidate always calls: an operator, an index protocol or a
// synthetic caller may hold values in the scratch slots an expanded body uses.
func (g *gen) invokeMemberCandidate(candidate *callableCandidate, value valType, at ast.Node) (valType, bool, error) {
	return g.callCandidate(candidate, value, at, g.invokeStatic)
}

func (g *gen) callCandidate(candidate *callableCandidate, value valType, at ast.Node, static func(*fnSig) (valType, error)) (valType, bool, error) {
	if candidate.closure != nil {
		if err := g.invokeLexicalCallable(candidate); err != nil {
			return valType{}, true, err
		}
	} else if candidate.field != nil {
		if err := g.invokeFunctionValue(candidate.field.typ, at); err != nil {
			return valType{}, true, err
		}
	} else if candidate.sig != nil {
		typ, err := static(candidate.sig)
		if err != nil || typ.kind == kindNever {
			return typ, true, err
		}
	} else {
		bound := candidate.bound
		if (value.kind == kindInterface || bound.iface.className == errorClass) && bound.sig == nil && bound.jvm == "" {
			g.a.invokeInterfaceMethod(bound.iface, bound.method)
			if bound.method.selfRet && !bound.method.ret.same(candidate.ret) {
				g.a.checkcast(candidate.ret.class)
			}
		} else if bound.sig != nil {
			if bound.method.selfRet {
				g.a.invoke(0xb8, programClass, bound.sig.jvm, bound.sig.desc, false)
			} else if typ, err := static(bound.sig); err != nil || typ.kind == kindNever {
				return typ, true, err
			}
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
