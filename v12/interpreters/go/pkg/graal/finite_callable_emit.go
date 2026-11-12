package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitFiniteCallableWrite(expr *ast.AssignmentExpression) bool {
	if g.finiteCallables == nil {
		return false
	}
	write, found := g.finiteCallables.writes[expr]
	if !found {
		return false
	}
	g.a.iconst(write.tag)
	g.store(write.value.tag.slot, write.value.tag.typ)
	return true
}

func (g *gen) emitFiniteCallableCall(call *ast.FunctionCall) (valType, bool, error) {
	if g.finiteCallables == nil || g.finiteCallables.calls[call] == nil {
		return valType{}, false, nil
	}
	plan := g.finiteCallables.calls[call]
	shape := plan.sigs[0]
	for index, target := range plan.value.targets {
		if err := g.emitGenericLambdaSpec(target, plan.sigs[index]); err != nil {
			return valType{}, true, err
		}
	}
	// Evaluate the selected callee before arguments, then evaluate arguments
	// exactly once, left to right, with the ordinary typed-call conversions.
	g.load(plan.value.tag.slot, plan.value.tag.typ)
	if err := g.emitCallArguments(shape, call); err != nil {
		return valType{}, true, err
	}
	for index := len(plan.args) - 1; index >= 0; index-- {
		arg := plan.args[index]
		g.store(arg.slot, arg.typ)
	}
	err := g.emitFiniteBranches(len(plan.actuals), func(index int) error {
		for _, arg := range plan.args {
			g.load(arg.slot, arg.typ)
		}
		actual := plan.actuals[index]
		g.a.invoke(0xb8, programClass, actual.jvm, actual.desc, false)
		if actual.ret.kind == kindVoid && shape.ret.kind == kindUnit {
			g.emitUnit()
		} else if actual.ret.kind == kindUnit && shape.ret.kind == kindVoid {
			g.a.popCat1()
		}
		return nil
	})
	return shape.ret, true, err
}

// A compiler-created read can still materialize the stateless reference. The
// source proof excludes observed aliases/identity; ordinary source escapes
// never enter this representation.
func (g *gen) emitFiniteCallableValue(id *ast.Identifier) (valType, bool, error) {
	if g.finiteCallables == nil || g.finiteCallables.values[id.Name] == nil {
		return valType{}, false, nil
	}
	value := g.finiteCallables.values[id.Name]
	g.load(value.tag.slot, value.tag.typ)
	err := g.emitFiniteBranches(len(value.targets), func(index int) error {
		if _, err := g.emitNamedGenericValue(value.targets[index]); err != nil {
			return err
		}
		g.a.checkcast(value.typ.class)
		return nil
	})
	return value.typ, true, err
}

// The tag is already on the operand stack. Each arm consumes it and leaves
// the same typed result (or no result); retain the complete enclosing stack.
func (g *gen) emitFiniteBranches(count int, emit func(int) error) error {
	prefix := append([]vinfo(nil), g.a.stack...)
	end := g.fresh("finite_end")
	var result []vinfo
	for index := 0; index < count; index++ {
		next := g.fresh("finite_next")
		if index != count-1 {
			g.a.dup()
			g.a.iconst(index)
			g.a.ifIcmp(0xa0, next)
		}
		g.discard(boolType())
		if err := emit(index); err != nil {
			return err
		}
		result = append([]vinfo(nil), g.a.stack...)
		if index != count-1 {
			g.a.gotoLabel(end)
			g.a.setStack(prefix)
			g.a.label(next)
		}
	}
	g.a.setStack(result)
	g.a.label(end)
	return nil
}
