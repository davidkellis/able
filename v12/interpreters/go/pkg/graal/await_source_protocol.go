package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const awaitProtocolClass = "able/prog/AwaitProtocol"
const awaitProtocolArmClass = awaitProtocolClass + "$Arm"

type sourceAwaitArm struct {
	expr                          ast.Expression
	typ                           valType
	ready, fallback, commit, wait *callableCandidate
	wake, cancel                  structField
	native                        *awaitArmSpec
	result                        valType
}

func (g *gen) sourceAwaitArms(expr *ast.AwaitExpression) ([]sourceAwaitArm, valType, bool, error) {
	list, ok := expr.Expression.(*ast.ArrayLiteral)
	if !ok {
		source, err := g.awaitCollection(expr)
		if err != nil {
			return nil, valType{}, true, err
		}
		collection, err := g.inferType(source)
		if err != nil {
			return nil, valType{}, true, err
		}
		if collection.kind != kindArray || collection.elem == nil {
			return nil, valType{}, false, nil
		}
		plan, err := g.planAwaitArm(expr.Expression, *collection.elem, nil)
		if err != nil {
			return nil, valType{}, true, err
		}
		return []sourceAwaitArm{plan}, plan.result, true, nil
	}
	if len(list.Elements) == 0 {
		return nil, unitType(), true, nil
	}
	var plans []sourceAwaitArm
	var results []valType
	for _, element := range list.Elements {
		spec, err := g.awaitArm(element)
		if err != nil {
			return nil, valType{}, true, err
		}
		var typ valType
		if spec.kind == 0 {
			typ, err = g.inferType(element)
			if err != nil {
				return nil, valType{}, true, err
			}
		}
		plan, err := g.planAwaitArm(element, typ, &spec)
		if err != nil {
			return nil, valType{}, true, err
		}
		plans = append(plans, plan)
		results = append(results, plan.result)
	}
	result, err := g.unifyTypes(results, expr)
	return plans, result, true, err
}

func (g *gen) planAwaitArm(expr ast.Expression, typ valType, spec *awaitArmSpec) (sourceAwaitArm, error) {
	plan := sourceAwaitArm{expr: expr, typ: typ, native: spec}
	if typ.kind == kindFieldValue {
		return plan, g.fail(expr, "a list for await needs elements of known types: write `tasks: Array (Future T) := ...`")
	}
	if spec != nil && spec.kind != 0 {
		callback, err := g.awaitCallbackType(*spec)
		if err != nil {
			return plan, err
		}
		plan.result = valueType(functionShape(callback).ret)
		return plan, nil
	}
	if typ.kind == kindFuture {
		plan.native = &awaitArmSpec{carrier: expr}
		plan.result = futureValueType(typ.futureResult())
		return plan, nil
	}
	if typ.kind == kindChannel && typ.elem != nil {
		plan.native = &awaitArmSpec{kind: receiveArm, carrier: expr}
		plan.result = outcomeType(kindOption, *typ.elem)
		return plan, nil
	}
	return g.sourceAwaitArm(expr, typ)
}

func (g *gen) sourceAwaitArm(expr ast.Expression, typ valType) (sourceAwaitArm, error) {
	plan := sourceAwaitArm{expr: expr, typ: typ}
	var err error
	for _, entry := range []struct {
		name   string
		target **callableCandidate
	}{{"is_ready", &plan.ready}, {"is_default", &plan.fallback}, {"commit", &plan.commit}} {
		name, target := entry.name, entry.target
		*target, err = g.protocolMethod(typ, "Awaitable", name, nil, expr)
		if err != nil {
			return plan, err
		}
		if *target == nil {
			return plan, g.fail(expr, "await arm needs the Awaitable.%s protocol method", name)
		}
	}
	if plan.ready.ret.kind != kindBool || plan.fallback.ret.kind != kindBool {
		return plan, g.fail(expr, "Awaitable readiness and default methods must return bool")
	}
	methods, err := methodsNamed(typ, "register", g.structs, g.ifaces, g.defaultInterfaceContext(typ))
	if err != nil {
		return plan, err
	}
	var candidates []*callableCandidate
	for _, method := range methods {
		if !interfaceHasProtocol(method.iface, "Awaitable", map[*ifaceLayout]bool{}) || len(method.method.params) != 1 || method.method.staticOnly {
			continue
		}
		bound := method
		params := append([]valType{methodReceiverType(typ, method)}, method.method.params...)
		candidates = append(candidates, &callableCandidate{bound: &bound, params: params,
			ret: method.method.ret, patterns: concreteCallableShapes(params)})
	}
	if len(candidates) == 0 {
		return plan, g.fail(expr, "await arm needs the Awaitable.register protocol method")
	}
	plan.wait, err = g.selectCallable(candidates, "register")
	if err != nil {
		return plan, err
	}
	plan.wake, err = g.awaitRegistrationField(plan.wait.params[1], "wake", expr)
	if err != nil {
		return plan, err
	}
	plan.cancel, err = g.awaitRegistrationField(plan.wait.ret, "cancel", expr)
	plan.result = valueType(plan.commit.ret)
	return plan, err
}

func (g *gen) awaitRegistrationField(typ valType, name string, at ast.Node) (structField, error) {
	layout := implementationLayout(typ, g.structs)
	if typ.kind == kindStruct && layout != nil {
		for _, field := range layout.fields {
			if field.name == name && field.typ.kind == kindFunc {
				shape := functionShape(field.typ)
				if len(shape.params) == 0 && valueType(shape.ret).kind == kindUnit {
					return field, nil
				}
			}
		}
	}
	return structField{}, g.fail(at, "Awaitable registration requires a %s: fn()->void field", name)
}

func (g *gen) emitSourceAwait(expr *ast.AwaitExpression) (valType, bool, error) {
	plans, result, found, err := g.sourceAwaitArms(expr)
	if !found || err != nil {
		return valType{}, found, err
	}
	if _, literal := expr.Expression.(*ast.ArrayLiteral); !literal {
		ret, err := g.emitSourceAwaitArray(expr, plans[0], result)
		return ret, true, err
	}
	g.a.iconst(len(plans))
	g.a.anewarray(awaitProtocolArmClass)
	slot := g.storeAwaitObject("[L" + awaitProtocolArmClass + ";")
	for index, plan := range plans {
		if plan.native != nil {
			if err := g.emitNativeAwaitArm(*plan.native); err != nil {
				return valType{}, true, err
			}
			from := plan.result
			if plan.typ.kind == kindFuture {
				from = plan.typ
			}
			if err := g.emitAwaitResultAdapter(from, result, plan.expr); err != nil {
				return valType{}, true, err
			}
			arm := g.storeAwaitObject(awaitProtocolArmClass)
			g.a.aload(slot)
			g.a.iconst(index)
			g.a.aload(arm)
			g.a.xastore(0x53, vinfo{kind: vtObject, class: awaitProtocolArmClass})
			continue
		}
		class := fmt.Sprintf("able/prog/AwaitSource_%d", len(lambdaClasses))
		body, err := g.emitSourceAwaitClass(class, plan, result)
		if err != nil {
			return valType{}, true, err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
		got, err := g.emitExpr(plan.expr)
		if err != nil {
			return valType{}, true, err
		}
		if err := g.coerce(got, plan.typ, plan.expr); err != nil {
			return valType{}, true, err
		}
		value := g.totalSlots
		g.totalSlots += plan.typ.slots()
		g.a.growLocals(g.totalSlots)
		g.store(value, plan.typ)
		g.a.aload(slot)
		g.a.iconst(index)
		g.a.newObject(class)
		g.a.dup()
		g.load(value, plan.typ)
		g.a.invoke(0xb7, class, "<init>", methodDesc([]valType{plan.typ}, valType{kind: kindVoid}), true)
		g.a.xastore(0x53, vinfo{kind: vtObject, class: awaitProtocolArmClass})
	}
	ret, err := g.emitKernelOperation(func() (valType, error) {
		g.a.aload(slot)
		g.a.invoke(0xb8, awaitProtocolClass, "chooseCollected", "([L"+awaitProtocolArmClass+";)Ljava/lang/Object;", false)
		g.unbox(result)
		return result, nil
	})
	return ret, true, err
}
