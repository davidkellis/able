package graal

import "able/interpreter-go/pkg/ast"

const outcomeClass = "able/prog/Outcome"

func outcomeType(kind kindTag, elem valType) valType {
	copied := elem
	return valType{kind: kind, class: outcomeClass, elem: &copied}
}

// nullableTypeOf is a written `?T`. `?(!T)` and `!(?T)` denote one union,
// `nil | Error | T` (§11.2.1), so they share the latter's representation.
func nullableTypeOf(elem valType) valType {
	if elem.kind == kindResult && elem.elem != nil {
		if elem.elem.kind == kindOption {
			return elem
		}
		return outcomeType(kindResult, outcomeType(kindOption, *elem.elem))
	}
	return outcomeType(kindOption, elem)
}

// canonicalOutcome is the one form of a type an operation built as `?(!T)`.
func canonicalOutcome(typ valType) valType {
	if typ.kind == kindOption && typ.elem != nil {
		return nullableTypeOf(*typ.elem)
	}
	return typ
}

func nilType() valType { return valType{kind: kindNil, class: "java/lang/Object"} }

func emitOutcomeClass() ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: outcomeClass})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.aload(0)
	a.iconst(0)
	a.putfield(outcomeClass, "ok", "Z")
	a.retV()
	init, err := a.finish(0x0001, "<init>", "()V")
	if err != nil {
		return nil, err
	}
	optional, err := emitOptionalFieldMethods(pool)
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:  outcomeClass,
		super: "java/lang/Object",
		fields: []fieldInfo{
			{access: 0x0001, name: "ok", desc: "Z"},
			{access: 0x0001, name: "error", desc: "Ljava/lang/Object;"},
			{access: 0x0001, name: "value", desc: "Ljava/lang/Object;"},
		},
		methods: append(optional, init),
		pool:    pool,
	}
	return image.bytes(), nil
}

func (g *gen) emitFreshOutcome() {
	g.a.newObject(outcomeClass)
	g.a.dup()
	g.a.invoke(0xb7, outcomeClass, "<init>", "()V", true)
}

func (g *gen) box(elem valType) {
	switch elem.kind {
	case kindFloat:
		g.a.invoke(0xb8, "java/lang/Float", "valueOf", "(F)Ljava/lang/Float;", false)
	case kindDouble:
		g.a.invoke(0xb8, "java/lang/Double", "valueOf", "(D)Ljava/lang/Double;", false)
	case kindLong:
		g.a.invoke(0xb8, "java/lang/Long", "valueOf", "(J)Ljava/lang/Long;", false)
	case kindBool:
		g.a.invoke(0xb8, "java/lang/Boolean", "valueOf", "(Z)Ljava/lang/Boolean;", false)
	}
}

func (g *gen) unbox(elem valType) {
	switch elem.kind {
	case kindFloat:
		g.a.checkcast("java/lang/Float")
		g.a.invoke(0xb6, "java/lang/Float", "floatValue", "()F", true)
	case kindDouble:
		g.a.checkcast("java/lang/Double")
		g.a.invoke(0xb6, "java/lang/Double", "doubleValue", "()D", true)
	case kindLong:
		g.a.checkcast("java/lang/Long")
		g.a.invoke(0xb6, "java/lang/Long", "longValue", "()J", true)
	case kindBool:
		g.a.checkcast("java/lang/Boolean")
		g.a.invoke(0xb6, "java/lang/Boolean", "booleanValue", "()Z", true)
	default:
		g.a.checkcast(elem.class)
	}
}

func (g *gen) packSuccess(elem valType) {
	g.box(elem)
	g.a.astore(g.scratchObj, "java/lang/Object")
	g.emitFreshOutcome()
	g.a.dup()
	g.a.iconst(1)
	g.a.putfield(outcomeClass, "ok", "Z")
	g.a.dup()
	g.a.aload(g.scratchObj)
	g.a.putfield(outcomeClass, "value", "Ljava/lang/Object;")
}

func (g *gen) packFailure() {
	g.a.astore(g.scratchObj, "java/lang/Object")
	g.emitFreshOutcome()
	g.a.dup()
	g.a.aload(g.scratchObj)
	g.a.putfield(outcomeClass, "error", "Ljava/lang/Object;")
}

func (g *gen) packNil() {
	g.emitFreshOutcome()
}

func (g *gen) coerce(got, want valType, at ast.Node) error {
	g.trackArray(want)
	if got.kind == kindNever {
		return transferredOperand
	}
	if got.kind == kindPolyFunc && want.kind == kindFunc {
		return g.coerceGenericLambda(got, want, at)
	}
	if want.kind == kindUnit {
		if !got.same(want) {
			g.discard(got)
			g.emitUnit()
		}
		return nil
	}
	defer g.inRegion(at)()
	got = g.regionEvidence(got, want)
	if err := g.carriedNamedError(got, want, at); err != nil {
		return err
	}
	if got.same(want) {
		if narrowsOpaqueTypeEvidence(got, want) {
			return g.fail(at, "cannot select a concrete implementation for a joined captured proof")
		}
		if conflictingTypeEvidence(got, want) {
			return g.fail(at, "conflicting captured interface implementations")
		}
		return nil
	}
	if got.kind == kindFunc && want.kind == kindFunc && (equivalentFunctionCarrier(got, want, g.structs) || erasedFunctionCarrier(got, want, g.structs) || convertibleFunction(got, want, g.structs)) {
		return g.coerceFunctionCarrier(got, want, at)
	}
	if sameCallableRepresentation(got, want) && equivalentCallableMember(got, want, g.structs) {
		return nil
	}
	if got.kind == kindFieldValue && voidCompletionType(want) && g.assignable(got, want) {
		return g.coerceOpenVoidCompletion(want, at)
	}
	if got.kind == kindFieldValue && !g.assignable(got, want) {
		return g.projectSemanticValue(want, at)
	}
	if want.kind == kindFieldValue {
		return g.emitSemanticValue(got)
	}
	if primitiveWidening(got, want) {
		g.a.numericConvert(got, want)
		return nil
	}
	if want.kind == kindInterface && want.class == errorClass && isError(got, g.structs) {
		return g.emitAsError(got, at)
	}
	if want.kind == kindResult && valueError(got, g.structs) {
		if err := g.emitAsError(got, at); err != nil {
			return err
		}
		g.packFailure()
		return nil
	}
	if called := g.calledAsFunction(got, want); called != nil {
		if got.kind != kindOption && want.kind != kindFunc {
			fn := functionMember(want)
			if err := g.coerce(got, fn, at); err != nil {
				return err
			}
			return g.coerce(fn, want, at)
		}
		return g.emitCalledAsFunction(called, got, want, at)
	}
	if futureIsAwaitable(got, want) {
		return g.emitFutureAwaitable(got, want, at)
	}
	if want.kind == kindInterface && want.class != errorClass && !(got.kind == kindInterface && ifaceExtends(got.class, want.class)) && typeImplementsClass(got, want.class, g.structs) {
		return g.emitInterfaceView(got, want, at)
	}
	if integerLiteralExpected(got, want, at) {
		expr, _ := at.(ast.Expression)
		if ret, ok := at.(*ast.ReturnStatement); ok {
			expr = ret.Argument
		}
		value := integerLiteralValue(expr)
		if value != nil && !integerFits(value, want) {
			return g.fail(at, "literal %s does not fit in %s", value, want.integerName())
		}
		if want.kind == kindWide || got.kind == kindWide {
			g.a.numericConvert(got, want)
		}
		return nil
	}
	if got.kind == kindUnion {
		if (want.kind == kindOption || want.kind == kindResult) && want.elem != nil && want.elem.kind == kindInterface && typeImplementsClass(got, want.elem.class, g.structs) {
			// The union's own implementation, as for `view: Area := shape`.
			if err := g.coerce(got, *want.elem, at); err != nil {
				return err
			}
			g.packSuccess(*want.elem)
			return nil
		}
		return g.mapUnion(got, want, at)
	}
	if want.kind == kindUnion {
		fitted, err := g.fitUnion(got, want)
		if err != nil {
			return err
		}
		if fitted.same(want) {
			return nil
		}
	}
	if (got.kind == kindOption || got.kind == kindResult) && got.elem != nil {
		return g.mapOutcomeValue(got, want, at)
	}
	if want.kind == kindOption && want.elem != nil {
		if got.kind == kindNil {
			g.discard(got)
			g.packNil()
			return nil
		}
		if g.outcomeMemberAssignable(got, *want.elem) {
			if err := g.coerce(got, *want.elem, at); err != nil {
				return err
			}
			g.packSuccess(*want.elem)
			return nil
		}
	}
	if want.kind == kindResult && want.elem != nil {
		if isError(got, g.structs) {
			if err := g.emitAsError(got, at); err != nil {
				return err
			}
			g.packFailure()
			return nil
		}
		if g.outcomeMemberAssignable(got, *want.elem) {
			if err := g.coerce(got, *want.elem, at); err != nil {
				return err
			}
			g.packSuccess(*want.elem)
			return nil
		}
	}
	if assignableType(got, want, g.structs) {
		return nil
	}
	if bridge, ok := g.interfaceBridge(got, want); ok {
		return g.emitInterfaceBridge(got, bridge, want, at)
	}
	if g.assignable(got, want) {
		return nil
	}
	if g.inDynamicRealm() {
		return g.emitDynamicProjection(got, want, at)
	}
	return g.fail(at, "value does not match %s (got %s)", want.String(), got.String())
}

func (g *gen) outcomeMemberAssignable(got, member valType) bool {
	if member.kind == kindUnit {
		return got.kind == kindUnit || got.kind == kindNever || got.kind == kindFieldValue
	}
	return g.assignable(got, member)
}

func (g *gen) failureReturn(outcomeOnStack bool) {
	if !outcomeOnStack {
		g.a.aload(g.scratchObj)
	}
	g.a.areturn()
}

func (g *gen) adaptReturn(got valType, node ast.Node) error {
	saved := g.adaptingReturn
	g.adaptingReturn = true
	defer func() { g.adaptingReturn = saved }()
	defer g.inRegion(node)()
	ret := g.fn.ret
	if g.expansion != nil {
		return g.deliver(g.expansion.sink, got, ret, node)
	}
	if got.kind == kindFieldValue && ret.kind != kindFieldValue && ret.kind != kindUnit && g.inDynamicRealm() && !g.assignable(got, ret) && !voidCompletionType(ret) {
		if err := g.emitBoundaryConversion(ret, "Return type mismatch: expected "); err != nil {
			return err
		}
		return g.returnValue(ret)
	}
	if got.kind == kindFieldValue || ret.kind == kindFieldValue {
		if err := g.coerce(got, ret, node); err != nil {
			return err
		}
		return g.returnValue(ret)
	}
	if g.assignable(got, ret) {
		if err := g.coerce(got, ret, node); err != nil {
			return err
		}
		return g.returnValue(ret)
	}
	if ret.kind == kindUnion {
		fitted, err := g.fitUnion(got, ret)
		if err != nil {
			return err
		}
		got = fitted
	}
	if got.same(ret) {
		return g.returnValue(got)
	}
	if ret.kind == kindResult || ret.kind == kindOption {
		if ret.elem != nil && integerLiteralExpected(got, *ret.elem, node) {
			if err := g.coerce(got, *ret.elem, node); err != nil {
				return err
			}
			g.packSuccess(*ret.elem)
			return g.returnValue(ret)
		}
	}
	if g.assignable(got, ret) {
		return g.returnValue(got)
	}
	if g.inDynamicRealm() {
		if err := g.emitSemanticValue(got); err != nil {
			return err
		}
		if err := g.emitBoundaryConversion(ret, "Return type mismatch: expected "); err != nil {
			return err
		}
		return g.returnValue(ret)
	}
	return g.fail(node, "function %s returns %s (got %s)", g.fn.name, ret.String(), got.String())
}

func (g *gen) emitValueMethod(obj valType, name string, args []ast.Expression, typeArgs []ast.TypeExpression, at ast.Node) (valType, error) {
	if obj.kind == kindResult && len(args) == 0 && (name == "message" || name == "cause") {
		return g.emitResultErrorMethod(obj, name, at)
	}
	if typ, ok, err := g.emitIfaceMethod(obj, name, args, typeArgs, at); ok || err != nil {
		return typ, err
	}
	if obj.kind == kindStruct {
		if typ, ok, err := g.emitStructMethod(obj, name, args, typeArgs, at); ok || err != nil {
			return typ, err
		}
		if layout := g.layoutByClass(obj.class); layout != nil {
			if _, static := findStructMethod(layout.name, name, true); static {
				return valType{}, g.fail(at, "%s is a type-qualified function; call %s.%s(...)", name, layout.name, name)
			}
		}
	}
	for _, layout := range implementationLayoutsFor(obj, g.structs) {
		if err := layout.unmetMethods[name]; err != nil {
			return valType{}, g.fail(at, "%v", err)
		}
	}
	if g.inDynamicRealm() {
		return valType{}, g.failCall(at, args, "missing field '%s'", name)
	}
	return valType{}, g.failCall(at, args, "method %s on %s is not supported here", name, obj)
}
