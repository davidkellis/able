package graal

import "able/interpreter-go/pkg/ast"

var primitiveDivModTemplate *structTemplate

// /% is a language syntax boundary. Its kernel-provided result uses the same
// generic nominal layout/field machinery as every source-defined struct.
func ensureDivModTemplate(structs map[string]*structLayout) {
	if structTemplates == nil {
		structTemplates = map[string]*structTemplate{}
	}
	if primitiveDivModTemplate == nil {
		primitiveDivModTemplate = &structTemplate{name: "DivMod", prefix: "kernel", typeParams: []string{"T"},
			fields: []structFieldAST{{name: "quotient", typ: ast.Ty("T")}, {name: "remainder", typ: ast.Ty("T")}}, specs: map[string]*structLayout{}}
	}
	if layout := structs["DivMod"]; structTemplates["DivMod"] == nil && (layout == nil || layout.className == divModClass) {
		structTemplates["DivMod"] = primitiveDivModTemplate
	}
	if layout := structs["DivMod"]; layout != nil && layout.className == divModClass {
		layout.subst, layout.template = map[string]valType{"T": longType()}, primitiveDivModTemplate
		primitiveDivModTemplate.specs[structClassName(primitiveDivModTemplate, []valType{longType()})] = layout
	}
}

func (g *gen) typedDivModType(typ valType) (valType, error) {
	ensureDivModTemplate(g.structs)
	layout, err := instantiateStruct(primitiveDivModTemplate, []valType{typ}, g.structs, g.ifaces)
	if err != nil {
		return valType{}, err
	}
	return valType{kind: kindStruct, class: layout.className}, nil
}

func (g *gen) emitTypedDivMod(typ valType) (valType, error) {
	result, err := g.typedDivModType(typ)
	if err != nil {
		return valType{}, err
	}
	g.a.astore(g.scratchObj, "java/lang/Object")
	g.a.newObject(result.class)
	g.a.dup()
	g.a.invoke(0xb7, result.class, "<init>", "()V", true)
	for _, field := range []string{"quotient", "remainder"} {
		g.a.dup()
		g.a.aload(g.scratchObj)
		g.a.checkcast(wideDivisionClass)
		g.a.getfield(wideDivisionClass, field, wideDesc)
		if typ.kind == kindLong {
			g.a.getfield(wideClass, "low", "J")
			g.checkIntegerRange(typ)
		}
		g.a.putfield(result.class, field, typ.descriptor())
	}
	return result, nil
}
