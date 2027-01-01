package graal

import (
	"errors"
	"fmt"
	"sort"

	"able/interpreter-go/pkg/ast"
)

func allImplementationLayouts(structs map[string]*structLayout) []*structLayout {
	seen := map[string]bool{}
	var layouts []*structLayout
	add := func(layout *structLayout) {
		if layout != nil && !seen[layout.className] {
			seen[layout.className] = true
			layouts = append(layouts, layout)
		}
	}
	for _, layout := range structs {
		add(layout)
	}
	for _, layout := range allStructs {
		add(layout)
	}
	for _, layout := range primitiveImplLayouts {
		add(layout)
	}
	sort.Slice(layouts, func(i, j int) bool { return layouts[i].className < layouts[j].className })
	return layouts
}

func (g *gen) emitCheckedInterfaceCast(got, target valType, at ast.Node) error {
	if got.kind == kindInterface && target.class != errorClass && typeImplementsClass(got, target.class, g.structs) {
		return g.coerce(got, target, at)
	}
	if got.kind == kindUnion {
		return g.castUnionToInterface(got, target, at)
	}
	if got.kind == kindOption || got.kind == kindResult {
		return g.castOutcomeToInterface(got, target, at)
	}
	g.box(got)
	g.a.astore(g.scratchObj, "java/lang/Object")
	prefix := append([]vinfo(nil), g.a.stack...)
	existing, done := g.fresh("cast_existing_view"), g.fresh("cast_interface_done")
	g.a.aload(g.scratchObj)
	g.a.instanceof(target.class)
	g.a.ifBranch(0x9a, existing)
	if got.kind == kindInterface {
		for _, layout := range allImplementationLayouts(g.structs) {
			value := layoutSelfType(layout)
			if !typeImplementsClass(value, got.class, g.structs) || !typeImplementsClass(g.regionEvidence(value, target), target.class, g.structs) {
				continue
			}
			next := g.fresh("cast_next_type")
			g.a.aload(g.scratchObj)
			if got.class == errorClass {
				g.testErrorHolds(value)
			} else {
				g.a.checkcast(interfaceViewClass)
				g.a.invokeInterface(interfaceViewClass, "$typeIdentity", "()Ljava/lang/String;")
				g.a.ldcString(typeIdentity(value))
				g.a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
			}
			g.a.ifBranch(0x99, next)
			g.a.aload(g.scratchObj)
			if got.class != errorClass {
				g.a.checkcast(interfaceViewClass)
				g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
			} else if valueErrorImpls {
				g.emitHeldByError()
			}
			if message := g.ambiguousCast(value, target); message != "" {
				g.a.popCat1()
				g.a.ldcString(message)
				g.emitStringRaise()
			} else {
				g.unbox(value)
				if err := g.coerce(value, target, at); err != nil {
					return err
				}
				g.a.gotoLabel(done)
			}
			g.a.setStack(prefix)
			g.a.label(next)
		}
	}
	g.a.ldcString("value does not implement " + interfaceLabel(target.class))
	g.emitStringRaise()
	g.a.setStack(prefix)
	g.a.label(existing)
	g.a.aload(g.scratchObj)
	g.a.checkcast(target.class)
	g.a.setStack(append(prefix, target.vinfo()))
	g.a.label(done)
	return nil
}

// ambiguousCast is the error a cast raises once it meets a value whose type
// has no single most specific implementation (§10.3.4), or "".
func (g *gen) ambiguousCast(value, target valType) string {
	want, err := interfaceValueLayout(target, g.structs, g.ifaces)
	if err != nil || want == nil {
		return ""
	}
	_, err = selectTypeInterfaceImplementation(g.regionEvidence(value, target), want, g.structs)
	if ambiguity := (*ambiguousImplementationError)(nil); errors.As(err, &ambiguity) {
		return fmt.Sprintf("ambiguous implementations of %s for %s", want.name, patternTypeLabel(value))
	}
	return ""
}

func (g *gen) emitErrorPayloadCast(got, target valType, at ast.Node) error {
	if got.kind == kindInterface && got.class != errorClass {
		g.a.checkcast(interfaceViewClass)
		g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
	} else if got.kind == kindInterface && valueErrorImpls {
		g.emitHeldByError()
	}
	g.a.astore(g.scratchObj, "java/lang/Object")
	prefix := append([]vinfo(nil), g.a.stack...)
	matched := g.fresh("cast_error_payload")
	g.a.aload(g.scratchObj)
	g.a.instanceof(target.class)
	g.a.ifBranch(0x9a, matched)
	g.a.ldcString("error payload does not match " + target.class)
	g.emitStringRaise()
	g.a.setStack(prefix)
	g.a.label(matched)
	g.a.aload(g.scratchObj)
	g.a.checkcast(target.class)
	return nil
}

func (g *gen) castUnionToInterface(got, target valType, at ast.Node) error {
	layout := unionValueLayout(got)
	if layout == nil {
		return g.fail(at, "missing union layout")
	}
	g.a.astore(g.scratchObj, "java/lang/Object")
	prefix := append([]vinfo(nil), g.a.stack...)
	done := g.fresh("cast_union_done")
	for i, variant := range layout.variants {
		next := g.fresh("cast_union_next")
		g.a.aload(g.scratchObj)
		g.a.checkcast(got.class)
		g.a.getfield(got.class, "tag", "I")
		g.a.iconst(i)
		g.a.ifIcmp(0xa0, next)
		g.a.aload(g.scratchObj)
		g.a.checkcast(got.class)
		g.loadUnionPayload(got, i)
		if group, grouped := g.servingGroup(layout, variant, target); grouped {
			if err := g.coerce(variant, group, at); err != nil {
				return err
			}
			variant = group
		}
		if g.assignable(variant, target) {
			if err := g.coerce(variant, target, at); err != nil {
				return err
			}
		} else if err := g.emitCheckedInterfaceCast(variant, target, at); err != nil {
			return err
		}
		g.a.gotoLabel(done)
		g.a.setStack(prefix)
		g.a.label(next)
	}
	g.a.ldcString("invalid union tag in interface cast")
	g.emitStringRaise()
	g.a.setStack(append(prefix, target.vinfo()))
	g.a.label(done)
	return nil
}

func (g *gen) castOutcomeToInterface(got, target valType, at ast.Node) error {
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	absent, done := g.fresh("cast_outcome_failure"), g.fresh("cast_outcome_done")
	g.a.dup()
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x99, absent)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(*got.elem)
	if g.assignable(*got.elem, target) {
		if err := g.coerce(*got.elem, target, at); err != nil {
			return err
		}
	} else if err := g.emitCheckedInterfaceCast(*got.elem, target, at); err != nil {
		return err
	}
	g.a.gotoLabel(done)
	g.a.setStack(append(append([]vinfo(nil), prefix...), got.vinfo()))
	g.a.label(absent)
	failure := errorType()
	if got.kind == kindOption {
		g.a.popCat1()
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
		failure = nilType()
	} else {
		g.a.getfield(outcomeClass, "error", "Ljava/lang/Object;")
		g.a.checkcast(errorClass)
	}
	if err := g.emitCheckedInterfaceCast(failure, target, at); err != nil {
		return err
	}
	g.a.setStack(append(prefix, target.vinfo()))
	g.a.label(done)
	return nil
}
