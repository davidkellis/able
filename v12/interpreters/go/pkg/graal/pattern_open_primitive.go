package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func primitivePatternType(typ valType) bool {
	if typ.kind == kindOption || typ.kind == kindResult {
		return typ.elem != nil && primitivePatternType(*typ.elem)
	}
	if typ.kind == kindUnion {
		layout := unionValueLayout(typ)
		if layout == nil || layout.source != "" {
			return false
		}
		for _, member := range layout.variants {
			if !primitivePatternType(member) {
				return false
			}
		}
		return true
	}
	return typ.kind != kindFuture && typ.kind != kindFieldValue && dynamicScalarArgument(typ)
}

// Destructuring probes an open value without committing any bindings. Reuse
// the ordinary semantic typed-pattern matcher, including numeric widening.
func (g *gen) emitOpenPrimitivePatternTest(typ valType, miss string) error {
	sum := sha256.Sum256([]byte(typeIdentity(typ)))
	class := fmt.Sprintf("able/prog/PrimitivePattern_%x", sum[:12])
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		body, err := g.openPrimitivePatternHelper(class, typ)
		if err != nil {
			return err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	}
	g.a.invoke(0xb8, class, "matches", methodDesc([]valType{fieldValueType()}, boolType()), false)
	g.a.ifBranch(0x99, miss)
	return nil
}

func (g *gen) openPrimitivePatternHelper(class string, typ valType) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	context := g.callableConversionContext(a, 1)
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	p := &ast.TypedPattern{Pattern: &ast.WildcardPattern{}}
	converted := context.allocSlot(typ)
	context.zeroLocal(converted)
	context.typedConversions = map[*ast.TypedPattern]binding{p: converted}
	retry, observed, mismatch := context.fresh("primitive_pattern"), context.fresh("primitive_pattern_observe"), context.fresh("primitive_pattern_miss")
	a.label(retry)
	if err := context.emitFieldTypedPattern(p, typ, observed, func() { a.aload(0) }); err != nil {
		return nil, err
	}
	a.iconst(1)
	a.ireturn()
	a.setStack(nil)
	a.label(observed)
	a.aload(0)
	a.invoke(0xb6, fieldValueClass, "observedLayer", "()"+fieldValueType().descriptor(), true)
	a.dup()
	a.ifNull(mismatch)
	a.astore(0, fieldValueClass)
	a.gotoLabel(retry)
	a.setStack([]vinfo{fieldValueType().vinfo()})
	a.label(mismatch)
	a.popCat1()
	a.iconst(0)
	a.ireturn()
	method, err := a.finish(0x0009, "matches", methodDesc([]valType{fieldValueType()}, boolType()))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{method}}).bytes(), nil
}

// Return the selected view itself so an interface proof is not re-selected
// between matching and publication, including during dynamic replacement.
func (g *gen) emitOpenInterfacePatternProbe(typ valType, at ast.Node, miss string) error {
	identity := typeIdentity(typ) + dictionarySpecKey(typ) + "\n" + g.foreignAdapterScope()
	sum := sha256.Sum256([]byte(identity))
	class := fmt.Sprintf("able/prog/InterfacePattern_%x", sum[:12])
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		body, err := g.openInterfacePatternHelper(class, typ, at)
		if err != nil {
			return err
		}
		lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	}
	base := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	outcome := outcomeType(kindOption, typ)
	g.a.invoke(0xb8, class, "probe", methodDesc([]valType{fieldValueType()}, outcome), false)
	present := g.fresh("interface_pattern_present")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x9a, present)
	g.a.popCat1()
	g.a.gotoLabel(miss)
	g.a.setStack(append(base, outcome.vinfo()))
	g.a.label(present)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(typ)
	return nil
}

func (g *gen) openInterfacePatternHelper(class string, typ valType, at ast.Node) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	context := g.callableConversionContext(a, 1)
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	retry, accepted, miss := context.fresh("interface_pattern_retry"), context.fresh("interface_pattern_accept"), context.fresh("interface_pattern_miss")
	outcome := outcomeType(kindOption, typ)
	a.label(retry)
	a.aload(0)
	if err := context.emitCheckedInterfaceAdaptation(fieldValueType(), typ, at); err != nil {
		return nil, err
	}
	a.dup()
	a.getfield(outcomeClass, "ok", "Z")
	a.ifBranch(0x9a, accepted)
	a.popCat1()
	a.aload(0)
	a.invoke(0xb6, fieldValueClass, "observedLayer", "()"+fieldValueType().descriptor(), true)
	a.dup()
	a.ifNull(miss)
	a.astore(0, fieldValueClass)
	a.gotoLabel(retry)
	a.setStack([]vinfo{fieldValueType().vinfo()})
	a.label(miss)
	a.popCat1()
	context.packNil()
	a.areturn()
	a.setStack([]vinfo{outcome.vinfo()})
	a.label(accepted)
	a.areturn()
	method, err := a.finish(0x0009, "probe", methodDesc([]valType{fieldValueType()}, outcome))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{method}}).bytes(), nil
}
