package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) arrayFactory(call *ast.FunctionCall) (string, []ast.Expression, bool) {
	if call == nil {
		return "", nil, false
	}
	mem, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return "", nil, false
	}
	obj, ok := mem.Object.(*ast.Identifier)
	if !ok || g.kernelConstructorKind(obj.Name) != kindArray {
		return "", nil, false
	}
	name, ok := mem.Member.(*ast.Identifier)
	if !ok {
		return "", nil, false
	}
	switch name.Name {
	case "new", "with_capacity":
		return name.Name, call.Arguments, true
	default:
		return "", nil, false
	}
}

func (g *gen) arrayFactoryType(call *ast.FunctionCall) (valType, bool, error) {
	name, args, ok := g.arrayFactory(call)
	if !ok {
		return valType{}, false, nil
	}
	var typ valType
	if g.hinted && g.hint.kind == kindArray && g.hint.elem != nil {
		typ = g.hint
	} else if g.hinted && comparisonOutcome(g.hint) {
		// A union expecting exactly one array type supplies it (`?Array T`,
		// `Array String | String`).
		var arrays []valType
		for _, member := range patternAlternatives(g.hint) {
			if member.kind == kindArray && member.elem != nil {
				arrays = append(arrays, member)
			}
		}
		if len(arrays) == 1 {
			typ = arrays[0]
		}
	}
	qualifier := call.Callee.(*ast.MemberAccessExpression).Object.(*ast.Identifier).Name
	if fixed, err := resolveTypeEnv(ast.Ty(qualifier), g.structs, g.ifaces, g.subst); err == nil && fixed.kind == kindArray {
		if typ.kind == kindArray && !typ.same(fixed) {
			return valType{}, true, g.fail(call, "array constructor does not match expected type")
		}
		typ = fixed
	}
	if len(call.TypeArguments) > 0 {
		if len(call.TypeArguments) != 1 {
			return valType{}, true, g.fail(call, "array constructor expects one type argument")
		}
		elem, err := resolveTypeEnv(call.TypeArguments[0], g.structs, g.ifaces, g.subst)
		if err != nil {
			return valType{}, true, err
		}
		explicit := arrayType(valueType(elem))
		if typ.kind == kindArray && !typ.same(explicit) {
			return valType{}, true, g.fail(call, "array constructor does not match expected type")
		}
		typ = explicit
	}
	switch name {
	case "new":
		if len(args) != 0 {
			return valType{}, true, g.fail(call, "Array.new expects no arguments")
		}
	case "with_capacity":
		if len(args) != 1 {
			return valType{}, true, g.fail(call, "Array.with_capacity expects one argument")
		}
		if g.statementTerminates(args[0]) {
			return valType{kind: kindNever}, true, nil
		}
	}
	if typ.kind != kindArray || typ.elem == nil {
		return valType{}, true, g.fail(call, "Array.%s needs an array type", name)
	}
	return g.trackArray(typ), true, nil
}

func (g *gen) emitArrayFactory(call *ast.FunctionCall) (valType, bool, error) {
	name, args, ok := g.arrayFactory(call)
	if !ok {
		return valType{}, false, nil
	}
	typ, _, err := g.arrayFactoryType(call)
	if err != nil {
		return valType{}, true, err
	}
	if typ.kind == kindNever {
		if err := g.emitKernelArrayCount(args[0]); err != nil {
			return valType{}, true, err
		}
		return valType{}, true, g.fail(call, "terminating capacity operand produced a value")
	}
	switch name {
	case "new":
		g.a.newObject(typ.class)
		g.a.dup()
		g.a.iconst(0)
		g.a.invoke(0xb7, typ.class, "<init>", "(I)V", true)
	case "with_capacity":
		if err := g.emitKernelArrayCount(args[0]); err != nil {
			return valType{}, true, err
		}
		g.a.dup2()
		g.a.lconst(0)
		g.a.lcmp()
		bad := g.fresh("capbad")
		okLabel := g.fresh("capok")
		g.a.ifBranch(0x9b, bad)
		g.a.gotoLabel(okLabel)
		kept := append([]vinfo(nil), g.a.stack...)
		g.a.setStack(kept)
		g.a.label(bad)
		g.a.popLong()
		emitArrayBufferError(g.a, "capacity must be a non-negative integer")
		g.a.setStack(kept)
		g.a.label(okLabel)
		g.a.l2i()
		g.a.istore(g.scratchInt)
		g.a.newObject(typ.class)
		g.a.dup()
		g.a.iload(g.scratchInt)
		g.a.invoke(0xb7, typ.class, "<init>", "(I)V", true)
		g.a.dup()
		g.a.iconst(0)
		g.a.putfield(typ.class, "size", "I")
	}
	return typ, true, nil
}
