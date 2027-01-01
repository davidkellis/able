package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) dynamicInterfaceTarget(args []ast.Expression, at ast.Node) (valType, error) {
	if len(args) != 2 {
		return valType{}, g.fail(at, "dyn.as_interface expects a value and an interface definition")
	}
	definition, err := g.inferType(args[1])
	if err != nil {
		return valType{}, err
	}
	if definition.kind == kindDefinition {
		if target := definitionTypes[definition.class]; target.kind == kindInterface {
			return target, nil
		}
	}
	return valType{}, g.fail(args[1], "dyn.as_interface expects a fully bound interface definition")
}

func (g *gen) emitDynamicInterface(args []ast.Expression, at ast.Node) (valType, error) {
	target, err := g.dynamicInterfaceTarget(args, at)
	if err != nil {
		return valType{}, err
	}
	value, err := g.emitExpr(args[0])
	if err != nil {
		return valType{}, err
	}
	definition, err := g.emitExpr(args[1])
	if err != nil {
		return valType{}, err
	}
	g.discard(definition)
	if err := g.emitCheckedInterfaceAdaptation(value, target, at); err != nil {
		return valType{}, err
	}
	return outcomeType(kindOption, target), nil
}

func (g *gen) emitCheckedInterfaceAdaptation(value, target valType, at ast.Node) error {
	class := fmt.Sprintf("able/prog/DynamicAdapter_%d", len(lambdaClasses))
	index := len(lambdaClasses)
	lambdaClasses = append(lambdaClasses, namedBytes{name: class})
	body, err := g.dynamicInterfaceAdapter(class, value, target, at)
	if err != nil {
		return err
	}
	lambdaClasses[index].body = body
	g.a.invoke(0xb8, class, "adapt", methodDesc([]valType{value}, outcomeType(kindOption, target)), false)
	return nil
}

func (g *gen) dynamicInterfaceAdapter(class string, value, target valType, at ast.Node) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, value.vinfo())
	context := &gen{a: a, file: g.file, fn: g.fn, structs: g.structs, ifaces: g.ifaces, subst: g.subst,
		dynNames:   g.capturedDynImports(),
		scratchObj: value.slots(), nextSlot: value.slots() + 1, totalSlots: value.slots() + 1}
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.astore(context.scratchObj, "java/lang/Object")
	context.load(0, value)
	if err := context.adaptInterfaceValue(value, target, at, false); err != nil {
		return nil, err
	}
	a.areturn()
	method, err := a.finish(0x0009, "adapt", methodDesc([]valType{value}, outcomeType(kindOption, target)))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{method}}).bytes(), nil
}

// Adaptation tests conformance before constructing a normal captured view.
// It must not swallow ambiguity or failures while constructing a dictionary.
func (g *gen) adaptInterfaceValue(value, target valType, at ast.Node, runtimeProof bool) error {
	if value.kind == kindUnion {
		return g.adaptInterfaceUnion(value, target, at)
	}
	if value.kind == kindOption || value.kind == kindResult {
		return g.adaptInterfaceOutcome(value, target, at)
	}
	if value.kind == kindFieldValue {
		return g.adaptOpenInterface(target, at)
	}
	if value.kind == kindStruct && target.class != errorClass {
		return g.adaptNominalInterface(value, target, at, runtimeProof)
	}
	return g.adaptDirectInterface(value, target, at, runtimeProof)
}

func (g *gen) adaptDirectInterface(value, target valType, at ast.Node, runtimeProof bool) error {
	if typeImplementsClass(value, target.class, g.structs) {
		if value.kind != kindInterface && target.class != errorClass {
			if _, err := selectTypeInterfaceImplementation(value, interfaceLayoutForClass(g.ifaces, target.class), g.structs); err != nil {
				if !runtimeProof {
					return g.fail(at, "%v", err)
				}
				g.discard(value)
				g.a.ldcString(err.Error())
				g.emitStringRaise()
				return nil
			}
		}
		if err := g.coerce(value, target, at); err != nil {
			return err
		}
		g.packSuccess(target)
		return nil
	}
	if value.kind == kindInterface {
		return g.adaptInterfaceView(value, target, at)
	}
	g.discard(value)
	g.packNil()
	return nil
}

func (g *gen) adaptInterfaceOutcome(value, target valType, at ast.Node) error {
	base := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	locals := append([]vinfo(nil), g.a.locals...)
	absent, done := g.fresh("adapt_absent"), g.fresh("adapt_outcome_done")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, absent)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(*value.elem)
	if err := g.adaptInterfaceValue(*value.elem, target, at, true); err != nil {
		return err
	}
	if len(g.a.stack) > len(base) {
		g.a.gotoLabel(done)
	}
	g.a.setStack(append(append([]vinfo(nil), base...), value.vinfo()))
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(absent)
	failure := nilType()
	if value.kind == kindResult {
		failure = errorType()
		g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
		g.unbox(failure)
	} else {
		g.a.popCat1()
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
	}
	if err := g.adaptInterfaceValue(failure, target, at, true); err != nil {
		return err
	}
	if len(g.a.stack) > len(base) {
		// Keep a nested view join distinct from the outer join: the nested
		// path may have locals that the successful outcome never initialized.
		g.a.u8(0x00)
	}
	g.a.setStack(append(base, outcomeType(kindOption, target).vinfo()))
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(done)
	return nil
}

func (g *gen) adaptInterfaceUnion(value, target valType, at ast.Node) error {
	saved := g.fieldTransportSlot(value, true)
	g.store(saved.slot, value)
	base := append([]vinfo(nil), g.a.stack...)
	locals := append([]vinfo(nil), g.a.locals...)
	done := g.fresh("adapt_union_done")
	for tag, variant := range unionValueLayout(value).variants {
		next := g.fresh("adapt_union_next")
		g.load(saved.slot, value)
		g.a.getfield(value.class, "tag", "I")
		g.a.iconst(tag)
		g.a.ifIcmp(0xa0, next)
		g.load(saved.slot, value)
		g.loadUnionPayload(value, tag)
		if err := g.adaptInterfaceValue(variant, target, at, true); err != nil {
			return err
		}
		if len(g.a.stack) > len(base) {
			g.a.gotoLabel(done)
		}
		g.a.setStack(base)
		g.a.locals = append([]vinfo(nil), locals...)
		g.a.label(next)
	}
	emitStateThrow(g.a, "invalid interface adaptation union tag")
	g.a.setStack(append(base, outcomeType(kindOption, target).vinfo()))
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(done)
	return nil
}

func (g *gen) adaptInterfaceView(value, target valType, at ast.Node) error {
	saved := g.fieldTransportSlot(value, true)
	g.store(saved.slot, value)
	base := append([]vinfo(nil), g.a.stack...)
	locals := append([]vinfo(nil), g.a.locals...)
	done := g.fresh("adapt_view_done")
	for _, layout := range allImplementationLayouts(g.structs) {
		actual := layoutSelfType(layout)
		if !typeImplementsClass(actual, value.class, g.structs) || !typeImplementsClass(actual, target.class, g.structs) {
			continue
		}
		next := g.fresh("adapt_view_next")
		g.load(saved.slot, value)
		if value.class == errorClass {
			g.testErrorHolds(actual)
		} else {
			g.a.checkcast(interfaceViewClass)
			g.a.invokeInterface(interfaceViewClass, "$typeIdentity", "()Ljava/lang/String;")
			g.a.ldcString(typeIdentity(actual))
			g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
		}
		g.a.ifBranch(0x99, next)
		g.load(saved.slot, value)
		if value.class == errorClass {
			g.takeFromError(actual)
		} else {
			g.a.checkcast(interfaceViewClass)
			g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
			g.unbox(actual)
		}
		if err := g.adaptInterfaceValue(actual, target, at, true); err != nil {
			return err
		}
		if len(g.a.stack) > len(base) {
			g.a.gotoLabel(done)
		}
		g.a.setStack(base)
		g.a.locals = append([]vinfo(nil), locals...)
		g.a.label(next)
	}
	g.packNil()
	g.a.setStack(append(base, outcomeType(kindOption, target).vinfo()))
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(done)
	return nil
}
