package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const semanticOwnerClass = "able/prog/SemanticValueOwner"

func (g *gen) fieldTransportSlot(typ valType, standalone bool) binding {
	if !standalone {
		return g.allocSlot(typ)
	}
	slot := max(g.totalSlots, g.nextSlot, len(g.a.locals))
	g.totalSlots = slot + typ.slots()
	g.a.growLocals(g.totalSlots)
	return binding{slot: slot, typ: typ}
}

func (g *gen) emitSemanticNilFallback() {
	prefix := append([]vinfo(nil), g.a.stack...)
	present := g.fresh("semantic_present")
	g.a.dup()
	g.a.ifNonNull(present)
	g.a.popCat1()
	emitNilFieldValue(g.a)
	g.a.gotoLabel(present)
	g.a.setStack(prefix)
	g.a.label(present)
}

// Static functions have no nominal owner in local zero. Use the same field
// projection and formatter contract with a compiler-owned fallback instead.
func (g *gen) semanticPackerClass(typ valType) string {
	identity := typeIdentity(typ) + dictionarySpecKey(typ)
	if semanticCompositeText(typ) {
		identity += "\n" + g.foreignAdapterScope()
	}
	key := sha256.Sum256([]byte(identity))
	return fmt.Sprintf("able/prog/SemanticPack_%x", key[:12])
}

func (g *gen) emitSemanticValue(typ valType) error {
	if typ.kind == kindFieldValue {
		return nil
	}
	class, err := g.ensureSemanticPacker(typ)
	if err != nil {
		return err
	}
	g.a.invoke(0xb8, class, "pack", methodDesc([]valType{typ}, fieldValueType()), false)
	return nil
}

// generatorInterface is the `Iterator T` of a generator. Without the kernel
// there is no such interface, and the generator keeps its own type.
func (g *gen) generatorInterface(typ valType) (valType, error) {
	if compilingWithoutKernel {
		kernelRequired = true
	}
	element, ok := typeExprOf(*typ.elem)
	if !ok {
		return typ, nil
	}
	context := *g
	if context.ifaces["Iterator"] == nil && kernelHashScope != nil {
		context.structs, context.ifaces = kernelHashScope.structs, kernelHashScope.ifaces
	}
	// The generator of another compilation unit has no implementation here yet.
	if err := context.bindGeneratorProtocol(generatorFamilyFor(typ)); err != nil {
		return valType{}, err
	}
	return resolveTypeEnv(ast.Gen(ast.Ty("Iterator"), element), context.structs, context.ifaces, nil)
}

func (g *gen) ensureSemanticPacker(typ valType) (string, error) {
	if err := ensureSemanticOwner(); err != nil {
		return "", err
	}
	class := g.semanticPackerClass(typ)
	for _, known := range lambdaClasses {
		if known.name == class {
			return class, nil
		}
	}
	index := len(lambdaClasses)
	lambdaClasses = append(lambdaClasses, namedBytes{name: class})
	body, err := g.emitSemanticPacker(class, typ)
	if err != nil {
		return "", err
	}
	lambdaClasses[index].body = body
	return class, nil
}

func (g *gen) emitSemanticPacker(class string, typ valType) ([]byte, error) {
	g = g.semanticSourceContext()
	g.nominalClass = ""
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, typ.vinfo())
	context := g.callableConversionContext(a, typ.slots())
	if intrinsicSemanticLeaf(typ) {
		context = &gen{a: a, nextSlot: typ.slots(), totalSlots: typ.slots()}
	}
	context.bindings, context.overlay, context.localVersions = nil, nil, nil
	context.semanticTypeOwner = class
	var formatter []binding
	if semanticCompositeText(typ) {
		b := context.fieldTransportSlot(nilType(), true)
		a.getstatic(class, "INSTANCE", "L"+class+";")
		a.astore(b.slot, class)
		formatter = append(formatter, b)
	}
	context.load(0, typ)
	if err := context.emitFieldValueOwned(typ, true, formatter...); err != nil {
		return nil, err
	}
	a.areturn()
	pack, err := a.finish(0x0009, "pack", methodDesc([]valType{typ}, fieldValueType()))
	if err != nil {
		return nil, err
	}
	image := &classImage{name: class, super: "java/lang/Object", access: 0x0031,
		pool: pool, methods: []methodInfo{pack}}
	if semanticCompositeText(typ) {
		if err := g.addSemanticText(image, typ); err != nil {
			return nil, err
		}
	}
	return image.bytes(), nil
}

// Open value consumers use the same memoized decoder as stored Future handles.
// No scalar-only linker observer is needed for nominal or callable payloads.
func (g *gen) emitSemanticObservedPacker(class string, typ valType) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, typ.vinfo())
	context := g.callableConversionContext(a, typ.slots())
	context.bindings, context.overlay, context.localVersions = nil, nil, nil
	context.load(0, typ)
	if err := context.emitSemanticValue(typ); err != nil {
		return nil, err
	}
	a.invoke(0xb6, fieldValueClass, "valueView", "()"+fieldValueType().descriptor(), true)
	a.areturn()
	pack, err := a.finish(0x0009, "pack", methodDesc([]valType{typ}, fieldValueType()))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{pack}}).bytes(), nil
}

func ensureSemanticOwner() error {
	for _, class := range lambdaClasses {
		if class.name == semanticOwnerClass {
			return nil
		}
	}
	layout := &structLayout{name: "$SemanticValueOwner", className: semanticOwnerClass}
	pool := newConstPool()
	init, err := emitStructInit(pool, layout)
	if err != nil {
		return err
	}
	methods, err := emitNominalFields(pool, layout)
	if err != nil {
		return err
	}
	a := newAssembler(pool)
	a.newObject(semanticOwnerClass)
	a.dup()
	a.invoke(0xb7, semanticOwnerClass, "<init>", "()V", true)
	a.putstatic(semanticOwnerClass, "INSTANCE", "L"+semanticOwnerClass+";")
	a.retV()
	clinit, err := a.finish(0x0008, "<clinit>", "()V")
	if err != nil {
		return err
	}
	methods = append(methods, init, clinit)
	body := (&classImage{name: semanticOwnerClass, super: "java/lang/Object", access: 0x0031,
		interfaces: []string{nominalFieldsClass}, pool: pool, methods: methods,
		fields: []fieldInfo{{access: 0x0019, name: "INSTANCE", desc: "L" + semanticOwnerClass + ";"}}}).bytes()
	lambdaClasses = append(lambdaClasses, namedBytes{name: semanticOwnerClass, body: body})
	return nil
}
