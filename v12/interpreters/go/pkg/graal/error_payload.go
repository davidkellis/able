package graal

import (
	"strings"

	"able/interpreter-go/pkg/ast"
)

const errorPayloadMethod = "$errorValue"

func (g *gen) errorPayloadMember(obj valType, expr *ast.MemberAccessExpression) bool {
	member, ok := expr.Member.(*ast.Identifier)
	if !ok || member.Name != "value" {
		return false
	}
	if obj.kind == kindInterface {
		return obj.class == errorClass || extendsError(obj)
	}
	if obj.kind != kindStruct {
		return false
	}
	layout := g.layoutByClass(obj.class)
	if layout == nil || !layout.implementsError {
		return false
	}
	// A concrete error's declared value field keeps ordinary nominal semantics.
	for _, field := range layout.fields {
		if field.name == "value" {
			return false
		}
	}
	return true
}

func emitAbsentErrorPayload(pool *constPool) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, errorType().vinfo())
	emitNilFieldValue(a)
	a.areturn()
	return a.finish(0x0001, errorPayloadMethod, "()"+fieldValueType().descriptor())
}

func emitNilFieldValue(a *assembler) {
	recordDynamicSemanticType(nilType())
	a.newObject(fieldValueClass)
	a.dup()
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.ldcString(typeIdentity(nilType()))
	a.iconst(fieldValueKind(nilType()))
	a.iconst(0)
	a.iconst(0)
	a.aconstNull()
	a.checkcast(nominalFieldsClass)
	a.aconstNull()
	a.checkcast("java/lang/Object")
	a.invoke(0xb7, fieldValueClass, "<init>", "(Ljava/lang/Object;Ljava/lang/String;IZZL"+nominalFieldsClass+";Ljava/lang/Object;)V", true)
}

// An Error's implementation class is its original language payload. Preserve
// that object's nominal identity and live fields, without enumerating errors or
// reflecting on arbitrary host values. Message-only host errors inherit nil.
func emitErrorPayload(pool *constPool, layout *structLayout) (methodInfo, bool, error) {
	if !layout.implementsError || strings.HasPrefix(layout.name, "$") {
		return methodInfo{}, false, nil
	}
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: layout.className})
	g := nominalCodecContext(layout, a, 1)
	a.aload(0)
	if err := g.emitFieldValue(layoutSelfType(layout)); err != nil {
		return methodInfo{}, true, err
	}
	a.areturn()
	method, err := a.finish(0x0001, errorPayloadMethod, "()"+fieldValueType().descriptor())
	return method, true, err
}

// emitViewedErrorPayload is emitErrorPayload for the view of a value that has
// no class of its own (value_error.go).
func emitViewedErrorPayload(pool *constPool, name string, value valType) (methodInfo, error) {
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: name})
	a.aload(0)
	a.getfield(name, "value", value.descriptor())
	if err := nominalCodecContext(&structLayout{name: name, className: name}, a, 1).emitFieldValue(value); err != nil {
		return methodInfo{}, err
	}
	a.areturn()
	return a.finish(0x0001, errorPayloadMethod, "()"+fieldValueType().descriptor())
}
