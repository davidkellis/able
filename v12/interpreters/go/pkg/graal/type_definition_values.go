package graal

import (
	"crypto/sha256"
	"fmt"
)

// A package can explicitly bind a definition, e.g. Ordering := KernelOrdering.
// Type-only aliases are deliberately absent from this value lookup. General
// dynamic operations on definition values remain a separate boundary.
var definitionValues map[string]string
var definitionKinds map[string]kindTag
var definitionTypes map[string]valType

func (g *gen) definitionValue(name string) (valType, bool) {
	id := ""
	kernelKind := kindVoid
	var concrete valType
	if bound, ok := g.subst[name]; ok && (bound.kind == kindStruct || bound.kind == kindUnion || bound.kind == kindInterface) {
		concrete = bound
		switch bound.kind {
		case kindStruct:
			id = "struct:" + bound.class
		case kindUnion:
			id = "union:" + bound.class
		case kindInterface:
			id = "interface:" + bound.class
		}
	} else if template := structTemplates[name]; template != nil {
		id = "struct:" + template.prefix + ":" + template.name
		kernelKind = template.kernelKind
	} else if layout := g.structs[name]; layout != nil && !layout.singleton {
		id = "struct:" + layout.className
		concrete = layoutSelfType(layout)
		if layout.primitiveType != nil {
			kernelKind = layout.primitiveType.kind
		}
	} else if template := unionTemplates[name]; template != nil {
		id = "union:" + template.prefix + ":" + template.name
	} else if layout := compileUnions[name]; layout != nil {
		id = "union:" + layout.className
		concrete = unionType(layout)
	} else if iface := g.ifaces[name]; iface != nil {
		id = "interface:" + iface.className
		if iface.className == "" {
			id = "interface:" + iface.idPrefix + ":" + iface.name
		} else {
			concrete = valType{kind: kindInterface, class: iface.className}
		}
	}
	if id == "" {
		return valType{}, false
	}
	digest := sha256.Sum256([]byte(id))
	class := fmt.Sprintf("able/prog/Definition_%x", digest[:16])
	definitionValues[class] = id
	definitionKinds[class] = kernelKind
	definitionTypes[class] = concrete
	if structure, union := structTemplates[name], unionTemplates[name]; structure != nil || union != nil {
		definitionFactories[class] = definitionFactory{structure, union}
	}
	return valType{kind: kindDefinition, class: class}, true
}

func (g *gen) definitionReceiver(name string) (valType, bool) {
	var typ valType
	if bound, ok := g.lookupBinding(name); ok {
		typ = bound.typ
	} else if activeGlobals != nil {
		if field := activeGlobals.byID[name]; field != nil && field.infer() == nil {
			typ = field.typ
		}
	}
	if typ.kind != kindDefinition {
		return valType{}, false
	}
	concrete := definitionTypes[typ.class]
	return concrete, concrete.kind != kindVoid
}

func emitDefinitionClass(class string) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: class})
	a.aload(0)
	a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	a.retV()
	init, err := a.finish(0x0001, "<init>", "()V")
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", pool: pool, methods: []methodInfo{init}}).bytes(), nil
}
