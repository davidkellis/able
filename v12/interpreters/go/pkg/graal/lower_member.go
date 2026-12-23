package graal

import "able/interpreter-go/pkg/ast"

func (g *gen) emitMember(expr *ast.MemberAccessExpression) (valType, error) {
	if plan, err := g.openMemberCall(expr); plan != nil || err != nil {
		if err != nil {
			return valType{}, err
		}
		return g.emitOpenMemberCall(plan)
	}
	if plan, found, err := g.packageGenericValue(expr); found || err != nil {
		if err != nil {
			return valType{}, err
		}
		return g.emitNamedGenericValue(plan)
	}
	if sig, found, err := g.packageFunctionValue(expr); found || err != nil {
		if err != nil {
			return valType{}, err
		}
		return g.emitFunctionValue(sig)
	}
	if plan, found, err := g.typeGenericMethodValue(expr); found || err != nil {
		if err != nil {
			return valType{}, err
		}
		return g.emitNamedGenericValue(plan)
	}
	if sig, found, err := g.typeMethodValue(expr); found || err != nil {
		if err != nil {
			return valType{}, err
		}
		return g.emitFunctionValue(sig)
	}
	if field, found, err := g.packageGlobal(expr); found || err != nil {
		if err != nil {
			return valType{}, err
		}
		g.load(field.slot, field.typ)
		return field.typ, nil
	}
	if expr != nil && expr.Safe {
		return g.emitSafeMember(expr)
	}
	obj, err := g.emitMemberObject(expr)
	if err != nil {
		return valType{}, err
	}
	return g.emitLoadedMember(expr, obj)
}

func (g *gen) loadedMemberType(obj valType, expr *ast.MemberAccessExpression) (valType, error) {
	if g.openFieldReceiver(obj) {
		_, err := g.openFieldName(expr)
		return dynamicValueType(), err
	}
	obj = g.dynamicOperatorType(obj)
	if g.errorPayloadMember(obj, expr) {
		if extendsError(obj) {
			g.emitErrorOfView()
		}
		return fieldValueType(), nil
	}
	if obj.kind == kindArray {
		if method, ok := semanticArrayMethodType(obj, expr); ok {
			return method, nil
		}
		return g.arrayMetadataFieldType(expr)
	}
	if obj.kind == kindString {
		return g.stringFieldType(expr)
	}
	if structForm, ok := rangeStructType(obj); ok {
		obj = structForm
	}
	if obj.kind != kindStruct {
		return valType{}, g.fail(expr, "field access requires a struct")
	}
	layout := g.layoutByClass(obj.class)
	if layout == nil {
		return valType{}, g.fail(expr, "unknown struct value")
	}
	field, err := g.memberValueField(obj, layout, expr.Member)
	if err != nil {
		return valType{}, err
	}
	if typ, ok := g.erasedFieldType(obj, layout, field); ok {
		return typ, nil
	}
	return field.typ, nil
}

func (g *gen) emitLoadedMember(expr *ast.MemberAccessExpression, obj valType) (valType, error) {
	if g.openFieldReceiver(obj) {
		return g.emitOpenFieldRead(expr, obj)
	}
	var err error
	obj, err = g.emitDynamicOperand(obj, expr)
	if err != nil {
		return valType{}, err
	}
	if g.errorPayloadMember(obj, expr) {
		g.a.invokeInterface(errorClass, errorPayloadMethod, "()"+fieldValueType().descriptor())
		return fieldValueType(), nil
	}
	if obj.kind == kindArray {
		if _, ok := semanticArrayMethodType(obj, expr); ok {
			return g.emitArrayBoundMember(obj, expr)
		}
		return g.emitArrayMetadataField(expr, obj)
	}
	if obj.kind == kindString {
		return g.emitStringField(expr)
	}
	if _, ok := rangeStructType(obj); ok {
		if obj, err = g.emitRangeStruct(obj, expr); err != nil {
			return valType{}, err
		}
	}
	if obj.kind != kindStruct {
		return valType{}, g.fail(expr, "field access requires a struct")
	}
	layout := g.layoutByClass(obj.class)
	if layout == nil {
		return valType{}, g.fail(expr, "unknown struct value")
	}
	field, err := g.memberValueField(obj, layout, expr.Member)
	if err != nil {
		return valType{}, err
	}
	g.getStructField(layout.className, field.name, field.typ)
	if typ, ok := g.erasedFieldType(obj, layout, field); ok {
		return typ, g.projectSemanticValue(typ, expr)
	}
	return field.typ, nil
}

func (g *gen) emitSafeMember(expr *ast.MemberAccessExpression) (valType, error) {
	obj, err := g.emitMemberObject(expr)
	if err != nil {
		return valType{}, err
	}
	if g.openFieldReceiver(obj) {
		return g.emitOpenFieldRead(expr, obj)
	}
	if fieldReceiver(obj) {
		return g.emitLoadedMember(expr, obj)
	}
	if obj.kind != kindOption || obj.elem == nil || !fieldReceiver(*obj.elem) {
		return valType{}, g.fail(expr, "safe navigation requires an optional field receiver")
	}
	fieldType, err := g.loadedMemberType(*obj.elem, expr)
	if err != nil {
		return valType{}, err
	}
	result := fieldType
	if fieldType.kind != kindOption && fieldType.kind != kindFieldValue {
		result = outcomeType(kindOption, fieldType)
	}
	ref, _, _, _ := g.holdSlots()
	present := g.fresh("safeyes")
	done := g.fresh("safedone")
	g.a.astore(ref, "java/lang/Object")
	prefix := append([]vinfo(nil), g.a.stack...)
	g.a.aload(ref)
	g.a.checkcast(outcomeClass)
	g.a.getfield(outcomeClass, "ok", "Z")
	g.a.ifBranch(0x9a, present)
	if fieldType.kind == kindFieldValue {
		emitNilFieldValue(g.a)
	} else {
		g.packNil()
	}
	g.a.gotoLabel(done)
	g.a.setStack(prefix)
	g.a.label(present)
	g.a.aload(ref)
	g.a.checkcast(outcomeClass)
	g.a.getfield(outcomeClass, "value", "Ljava/lang/Object;")
	g.unbox(*obj.elem)
	if _, err := g.emitLoadedMember(expr, *obj.elem); err != nil {
		return valType{}, err
	}
	if fieldType.kind != kindOption && fieldType.kind != kindFieldValue {
		g.packSuccess(fieldType)
	}
	g.a.gotoLabel(done)
	g.a.setStack(append(prefix, result.vinfo()))
	g.a.label(done)
	return result, nil
}

func fieldReceiver(typ valType) bool {
	return typ.kind == kindStruct || typ.kind == kindString || typ.kind == kindArray || typ.kind == kindInterface && typ.class == errorClass
}
