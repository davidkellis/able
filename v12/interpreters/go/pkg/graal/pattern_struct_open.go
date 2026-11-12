package graal

import (
	"strconv"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) scanOpenStructPattern(p *ast.StructPattern) error {
	plan := &structPatternPlan{open: true, receiver: g.allocSlot(valType{kind: kindInterface, class: nominalFieldsClass}), semantic: g.allocSlot(fieldValueType())}
	seen := map[string]bool{}
	for _, field := range p.Fields {
		if field == nil || field.Pattern == nil || !p.IsPositional && field.FieldName == nil {
			return g.fail(p, "struct pattern field is missing a name or pattern")
		}
		if field.FieldName != nil {
			name := field.FieldName.Name
			if seen[name] {
				return g.fail(field, "field %s is matched twice", name)
			}
			seen[name] = true
		}
		pattern := field.Pattern
		if field.TypeAnnotation != nil {
			pattern = ast.NewTypedPattern(pattern, field.TypeAnnotation)
		}
		plan.patterns = append(plan.patterns, pattern)
		plan.fields = append(plan.fields, g.allocSlot(fieldValueType()))
		if err := g.scanPattern(pattern, fieldValueType()); err != nil {
			return err
		}
		var whole ast.Pattern
		if field.Binding != nil {
			whole = field.Binding
			if field.TypeAnnotation != nil {
				whole = ast.NewTypedPattern(whole, field.TypeAnnotation)
			}
			if err := g.scanPattern(whole, fieldValueType()); err != nil {
				return err
			}
		}
		plan.wholes = append(plan.wholes, whole)
	}
	if g.structPatterns == nil {
		g.structPatterns = map[*ast.StructPattern]*structPatternPlan{}
	}
	g.structPatterns[p] = plan
	return nil
}

func (g *gen) emitOpenStructPattern(p *ast.StructPattern, plan *structPatternPlan, expect valType, miss string, load func()) error {
	if expect.kind != kindStruct && expect.kind != kindInterface && expect.kind != kindFieldValue {
		g.skipArm(miss)
		return nil
	}
	base := append([]vinfo(nil), g.a.stack...)
	if expect.kind == kindFieldValue {
		load()
		g.store(plan.semantic.slot, plan.semantic.typ)
	}
	loadObject := func() {
		if expect.kind == kindFieldValue {
			g.load(plan.semantic.slot, plan.semantic.typ)
		} else {
			load()
		}
		if expect.kind == kindFieldValue {
			g.a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
		} else if expect.kind == kindInterface && expect.class != errorClass {
			g.a.checkcast(interfaceViewClass)
			g.a.invokeInterface(interfaceViewClass, "$payload", "()Ljava/lang/Object;")
		}
	}
	loadObject()
	g.a.instanceof(nominalFieldsClass)
	g.a.ifBranch(0x99, miss)
	loadObject()
	g.a.checkcast(nominalFieldsClass)
	g.store(plan.receiver.slot, plan.receiver.typ)
	positional, ready := g.fresh("open_positional"), g.fresh("open_shape")
	g.load(plan.receiver.slot, plan.receiver.typ)
	g.a.invokeInterface(nominalFieldsClass, "$arity", "()I")
	g.a.iconst(-1)
	g.a.ifIcmp(0xa0, positional)
	if p.IsPositional {
		g.a.gotoLabel(miss)
	} else {
		g.a.gotoLabel(ready)
	}
	g.a.setStack(base)
	g.a.label(positional)
	g.load(plan.receiver.slot, plan.receiver.typ)
	g.a.invokeInterface(nominalFieldsClass, "$arity", "()I")
	g.a.iconst(len(p.Fields))
	g.a.ifIcmp(0xa0, miss)
	g.a.label(ready)
	for i, field := range p.Fields {
		nameReady := g.fresh("open_field_name")
		g.load(plan.receiver.slot, plan.receiver.typ)
		g.a.invokeInterface(nominalFieldsClass, "$arity", "()I")
		g.a.iconst(-1)
		g.a.ifIcmp(0xa0, nameReady)
		loadFieldReceiver := func() {
			if expect.kind == kindFieldValue {
				g.load(plan.semantic.slot, plan.semantic.typ)
			} else {
				g.load(plan.receiver.slot, plan.receiver.typ)
			}
		}
		loadFieldReceiver()
		name := ""
		if field.FieldName != nil {
			name = field.FieldName.Name
		}
		g.a.ldcString(name)
		done := g.fresh("open_field_loaded")
		g.a.gotoLabel(done)
		g.a.setStack(base)
		g.a.label(nameReady)
		loadFieldReceiver()
		g.a.ldcString(strconv.Itoa(i))
		g.a.label(done)
		if expect.kind == kindFieldValue {
			g.a.invoke(0xb6, fieldValueClass, "dataField", "(Ljava/lang/String;)L"+fieldValueClass+";", true)
		} else {
			g.a.invokeInterface(nominalFieldsClass, "$field", "(Ljava/lang/String;)L"+fieldValueClass+";")
		}
		bound := plan.fields[i]
		g.store(bound.slot, bound.typ)
		g.load(bound.slot, bound.typ)
		g.a.ifNull(miss)
		if err := g.emitPatternOn(plan.patterns[i], bound.typ, miss, func() { g.load(bound.slot, bound.typ) }); err != nil {
			return err
		}
		if whole := plan.wholes[i]; whole != nil {
			if err := g.emitPatternOn(whole, bound.typ, miss, func() { g.load(bound.slot, bound.typ) }); err != nil {
				return err
			}
		}
	}
	return nil
}
