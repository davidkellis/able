package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) emitSourceAwaitArray(expr *ast.AwaitExpression, plan sourceAwaitArm, result valType) (valType, error) {
	class := fmt.Sprintf("able/prog/AwaitSource_%d", len(lambdaClasses))
	if plan.native == nil {
		body, err := g.emitSourceAwaitClass(class, plan, result)
		if err != nil {
			return valType{}, err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	}
	source, err := g.awaitCollection(expr)
	if err != nil {
		return valType{}, err
	}
	collection, err := g.emitExpr(source)
	if err != nil {
		return valType{}, err
	}
	array := g.storeAwaitObject(collection.class)
	g.a.aload(array)
	g.emitArrayCount(collection.class)
	length := g.totalSlots
	g.totalSlots++
	g.a.growLocals(g.totalSlots)
	g.a.istore(length)
	g.a.iload(length)
	g.a.anewarray(awaitProtocolArmClass)
	arms := g.storeAwaitObject("[L" + awaitProtocolArmClass + ";")
	index, value := g.totalSlots, g.totalSlots+1
	g.totalSlots += 1 + plan.typ.slots()
	g.a.growLocals(g.totalSlots)
	g.a.iconst(0)
	g.a.istore(index)
	g.zeroLocal(binding{slot: value, typ: plan.typ})
	loop, done := g.fresh("await_collect"), g.fresh("await_collected")
	g.a.label(loop)
	g.a.iload(index)
	g.a.iload(length)
	g.a.ifIcmp(0xa2, done)
	g.a.aload(array)
	g.a.iload(index)
	g.a.i2l()
	g.a.invoke(0xb6, collection.class, "get", "(J)"+plan.typ.descriptor(), true)
	g.store(value, plan.typ)
	g.a.aload(arms)
	g.a.iload(index)
	if plan.native != nil {
		g.emitNativeAwaitFromSlot(plan.native.kind, value, plan.typ)
		from := result
		if plan.typ.kind == kindFuture {
			from = plan.typ
		}
		if err := g.emitAwaitResultAdapter(from, result, expr); err != nil {
			return valType{}, err
		}
	} else {
		g.a.newObject(class)
		g.a.dup()
		g.load(value, plan.typ)
		g.a.invoke(0xb7, class, "<init>", methodDesc([]valType{plan.typ}, valType{kind: kindVoid}), true)
	}
	g.a.xastore(0x53, vinfo{kind: vtObject, class: awaitProtocolArmClass})
	g.a.iload(index)
	g.a.iconst(1)
	g.a.iadd()
	g.a.istore(index)
	g.a.gotoLabel(loop)
	g.a.label(done)
	return g.emitKernelOperation(func() (valType, error) {
		g.a.aload(arms)
		g.a.invoke(0xb8, awaitProtocolClass, "chooseCollected", "([L"+awaitProtocolArmClass+";)Ljava/lang/Object;", false)
		g.unbox(result)
		return result, nil
	})
}
