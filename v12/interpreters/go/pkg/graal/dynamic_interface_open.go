package graal

import (
	"cmp"
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
)

// Erased snapshots keep their original captured view as well as the semantic
// payload. Prefer that view before selecting a new dictionary at this site.
func (g *gen) adaptOpenInterface(target valType, at ast.Node) error {
	saved := g.fieldTransportSlot(fieldValueType(), true)
	g.store(saved.slot, saved.typ)
	base := append([]vinfo(nil), g.a.stack...)
	locals := append([]vinfo(nil), g.a.locals...)
	done, fresh := g.fresh("adapt_open_done"), g.fresh("adapt_open_fresh")
	g.load(saved.slot, saved.typ)
	g.a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
	g.a.instanceof(target.class)
	g.a.ifBranch(0x99, fresh)
	g.load(saved.slot, saved.typ)
	g.a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
	g.a.checkcast(target.class)
	g.packSuccess(target)
	g.a.gotoLabel(done)
	g.a.setStack(base)
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(fresh)
	actuals := append([]valType(nil), fieldPatternPrimitives()...)
	for _, layout := range allImplementationLayouts(g.structs) {
		actuals = append(actuals, layoutSelfType(layout))
	}
	seen := map[string]bool{}
	var missing []valType
	cannotImplement := g.cannotImplement(target.class)
	for _, actual := range actuals {
		if actual.kind == kindUnion || actual.kind == kindOption || actual.kind == kindResult || seen[typeKey(actual)] {
			continue
		}
		seen[typeKey(actual)] = true
		if cannotImplement(actual) || !typeImplementsClass(actual, target.class, g.structs) {
			missing = append(missing, actual)
			continue
		}
		next := g.fresh("adapt_open_next")
		// The captured reference already failed this exact interface check.
		// An identical payload cannot make that same check succeed.
		if actual.kind == kindInterface && actual.class == target.class {
			g.load(saved.slot, saved.typ)
			g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
			g.load(saved.slot, saved.typ)
			g.a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
			g.a.pop(vtObject)
			g.a.pop(vtObject)
			g.a.branch(0xa5, next) // if_acmpeq
		}
		g.openInterfaceTypeTest(saved, actual)
		g.a.ifBranch(0x99, next)
		g.load(saved.slot, saved.typ)
		g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		g.unbox(actual)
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
	// Keep the successful proof dispatch small enough for inlining. A separate
	// cold method distinguishes known nonconformance from an unsupported ABI.
	class := fmt.Sprintf("%s%d", interfaceMissClass, len(lambdaClasses))
	body, err := g.openInterfaceMissClass(class, target, missing)
	if err != nil {
		return err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	g.load(saved.slot, saved.typ)
	g.a.invoke(0xb8, class, "miss", methodDesc([]valType{saved.typ}, outcomeType(kindOption, target)), false)
	g.a.setStack(append(base, outcomeType(kindOption, target).vinfo()))
	g.a.locals = append([]vinfo(nil), locals...)
	g.a.label(done)
	return nil
}

// cannotImplement returns a test for types that no implementation can give the
// interface: none that could supply it has such a target. The test applies
// nothing, while asking typeImplementsClass applies all implementations of the
// program that fit the type. false says only that it has to be asked.
func (g *gen) cannotImplement(class string) func(value valType) bool {
	iface := allIfaces[class]
	if class == errorClass || iface == nil || iface.home == nil || iface.home.full == kernelPackage || iface.composite {
		// The kernel's have rules of their own, and a type has a composite one
		// through the implementations of its constituents.
		return func(valType) bool { return false }
	}
	var suppliers []*interfaceImplTemplate
	for _, template := range interfaceImplTemplates {
		if template.home != nil && libraryPackage(template.home.full) && !libraryPackage(iface.home.full) {
			continue // the library does not know it
		}
		supplies := map[string]bool{}
		known := suppliedInterfaces(namedInterface(template), supplies)
		if !known || supplies[iface.name] {
			suppliers = append(suppliers, template)
		}
	}
	return func(value valType) bool {
		switch value.kind {
		case kindUnion, kindOption, kindResult, kindFuture:
			return false
		case kindInterface:
			if value.class == class || ifaceExtends(value.class, class) {
				return false
			}
		}
		if len(value.dictionaries) != 0 || slices.ContainsFunc(suppliers, func(template *interfaceImplTemplate) bool { return !template.staticallyRejects(value) }) {
			return false
		}
		for _, layout := range implementationLayoutsWithCarrier(value, implementationCarrierLayout(value, g.structs)) {
			for _, bound := range layout.methodImpls {
				if interfaceProvides(bound.iface, class) {
					return false
				}
			}
			for _, impl := range layout.genericImpls {
				if via := cmp.Or(impl.via, impl.method.owner); via == nil || interfaceProvides(via, class) {
					return false
				}
			}
		}
		return true
	}
}

func (g *gen) openInterfaceTypeTest(saved binding, actual valType) {
	g.load(saved.slot, saved.typ)
	if actual.kind == kindStruct || actual.kind == kindInterface {
		g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		g.a.instanceof(actual.class)
	} else {
		g.a.getfield(fieldValueClass, "identity", "Ljava/lang/String;")
		g.a.ldcString(typeIdentity(actual))
		g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
	}
}

// interfaceMissClass begins the name of a class that says whether a value is of
// a type without an implementation of an interface.
const interfaceMissClass = "able/prog/InterfaceMiss_"

func (g *gen) openInterfaceMissClass(class string, target valType, missing []valType) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	entry := append([]vinfo(nil), a.locals...)
	context := &gen{a: a, file: g.file, scratchRef: 1}
	known := context.fresh("adapt_known_nonconformance")
	published := context.fresh("adapt_published_proof")
	g.emitUnionView(context, target, published)
	a.aload(0)
	a.getfield(fieldValueClass, "kind", "I")
	a.ifBranch(0x9a, known)
	// A retained dictionary can conform even when this scope has no visible
	// implementation for its payload. Consult it before known-payload misses.
	if target.class != errorClass {
		a.aload(0)
		desc := "(L" + fieldValueClass + ";)Z"
		a.invokeDynamicIndex(pool.foreignInterfaceCaptureIndex(foreignInterfaceIdentity(allIfaces[target.class]), desc), desc)
		a.ifBranch(0x9a, published)
	}
	var tested []valType
	for _, actual := range missing {
		if fieldValueKind(actual) != 0 {
			continue
		}
		// The class of a type that a dynimport brings may be missing here. The
		// bridge knows what its package publishes for it.
		if actual.kind == kindStruct {
			if layout := g.layoutByClass(actual.class); layout != nil && layout.restored() {
				continue
			}
		}
		tested = append(tested, actual)
	}
	var helpers []methodInfo
	if len(tested) <= maxInterfaceMissTests {
		g.emitInterfaceMissTests(context, target, tested, entry, known, published)
	} else {
		for chunk := range slices.Chunk(tested, maxInterfaceMissTests) {
			name := fmt.Sprintf("classify_%d", len(helpers))
			helper, err := g.interfaceMissHelper(pool, name, target, chunk)
			if err != nil {
				return nil, err
			}
			helpers = append(helpers, helper)
			next := context.fresh("adapt_missing_chunk")
			a.aload(0)
			a.invoke(0xb8, class, name, interfaceMissHelperDesc, false)
			a.istore(1)
			a.iload(1)
			a.ifBranch(0x99, next)
			a.iload(1)
			a.iconst(1)
			a.pop(vtInt)
			a.pop(vtInt)
			a.branch(0x9f, known) // if_icmpeq
			a.gotoLabel(published)
			a.setStack(nil)
			a.locals = append([]vinfo(nil), entry...)
			a.label(next)
		}
	}
	a.label(published)
	// The foreign inventory distinguishes absent evidence from an unavailable
	// dictionary, and its typed bridge retains the producer's actual carrier.
	if target.class == errorClass {
		// Error is the shared kernel interface. A conforming foreign Error was
		// already accepted by the captured-value check before this cold path.
		a.gotoLabel(known)
	} else {
		request, err := g.openArrayViewRequest(target)
		if err != nil {
			return nil, err
		}
		if request != "" {
			context.emitOpenArrayView(target, request)
		}
		a.aload(0)
		a.invoke(0xb8, g.foreignInterfaceBridge(target), "adapt", methodDesc([]valType{fieldValueType()}, outcomeType(kindOption, target)), false)
		a.areturn()
	}
	a.setStack(nil)
	a.locals = append([]vinfo(nil), entry...)
	a.label(known)
	context.packNil()
	a.areturn()
	method, err := a.finish(0x0009, "miss", methodDesc([]valType{fieldValueType()}, outcomeType(kindOption, target)))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: append([]methodInfo{method}, helpers...)}).bytes(), nil
}

// maxInterfaceMissTests bounds the payload types one method tests. A large
// program has thousands, whose tests exceed the JVM's branch and code limits.
// Tests lower it to cover the helpers.
var maxInterfaceMissTests = 512

const interfaceMissHelperDesc = "(L" + fieldValueClass + ";)I"

// emitInterfaceMissTests jumps to known for a payload of a tested type that
// has no implementation, to published for one another loader implements, and
// falls through for any other payload.
func (g *gen) emitInterfaceMissTests(context *gen, target valType, tested []valType, entry []vinfo, known, published string) {
	a := context.a
	for _, actual := range tested {
		context.openInterfaceTypeTest(binding{slot: 0, typ: fieldValueType()}, actual)
		if actual.kind == kindStruct && target.class != errorClass {
			next := context.fresh("adapt_missing_next")
			a.ifBranch(0x99, next)
			a.invokeDynamicIndex(a.pool.supplementalProofIndex(actual.class, foreignInterfaceIdentity(allIfaces[target.class]), g.foreignAdapterScope()), "()Z")
			a.ifBranch(0x9a, published)
			a.gotoLabel(known)
			a.setStack(nil)
			a.locals = append([]vinfo(nil), entry...)
			a.label(next)
		} else {
			a.ifBranch(0x9a, known)
		}
	}
}

// interfaceMissHelper returns 1 for known, 2 for published, 0 for neither.
func (g *gen) interfaceMissHelper(pool *constPool, name string, target valType, tested []valType) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	entry := append([]vinfo(nil), a.locals...)
	context := &gen{a: a, file: g.file, scratchRef: 1}
	known, published := context.fresh("known"), context.fresh("published")
	g.emitInterfaceMissTests(context, target, tested, entry, known, published)
	a.iconst(0)
	a.ireturn()
	for _, outcome := range []struct {
		label string
		code  int
	}{{known, 1}, {published, 2}} {
		if !a.targets[outcome.label] {
			continue
		}
		a.setStack(nil)
		a.locals = append([]vinfo(nil), entry...)
		a.label(outcome.label)
		a.iconst(outcome.code)
		a.ireturn()
	}
	return a.finish(0x000a, name, interfaceMissHelperDesc)
}
