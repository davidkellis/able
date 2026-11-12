package graal

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Contextual inference remains available for irrefutable stores. Only runtime
// source may postpone an incompatible known contract to an assignment result.
func (g *gen) checkedAssignmentNeeded(rhs ast.Expression, want valType) bool {
	if !g.inDynamicRealm() || want.kind == kindFieldValue || want.kind == kindUnit {
		return false
	}
	if g.directDynamicResult(rhs) {
		return true
	}
	if value := integerLiteralValue(rhs); value != nil && untypedInteger(rhs) {
		if target, ok := contextualNumericLiteralType(want); ok && (target.kind == kindLong || target.kind == kindWide) && !integerFits(value, target) {
			return true
		}
	}
	previous, hinted, raw := g.hint, g.hinted, g.rawFuture
	g.hint, g.hinted, g.rawFuture = want, true, true
	got, err := g.inferType(rhs)
	g.hint, g.hinted, g.rawFuture = previous, hinted, raw
	return err == nil && got.kind != kindNever && !g.assignable(got, want)
}

func assignmentContainsVoid(typ valType) bool {
	for _, variant := range patternAlternatives(typ) {
		if variant.kind == kindUnit {
			return true
		}
	}
	return false
}

// The returned carrier distinguishes a conversion miss from a successfully
// assigned Error value. No operand exception is caught in the caller's frame.
func (g *gen) emitAssignmentConversion(want valType) error {
	identity := typeIdentity(want) + dictionarySpecKey(want) + g.foreignAdapterScope() + fmt.Sprint(g.inDynamicRealm())
	key := sha256.Sum256([]byte(identity))
	class := fmt.Sprintf("able/prog/AssignmentConvert_%x", key[:12])
	found := false
	for _, known := range lambdaClasses {
		found = found || known.name == class
	}
	if !found {
		index := len(lambdaClasses)
		lambdaClasses = append(lambdaClasses, namedBytes{name: class})
		body, err := g.assignmentConverter(class, want)
		if err != nil {
			return err
		}
		lambdaClasses[index].body = body
	}
	g.a.invoke(0xb8, class, "convert", methodDesc([]valType{fieldValueType()}, outcomeType(kindResult, want)), false)
	return nil
}

func (g *gen) assignmentConverter(class string, want valType) ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, fieldValueType().vinfo())
	context := g.callableConversionContext(a, 1)
	a.ldcString("")
	a.astore(context.scratchRef, "java/lang/String")
	entry := append([]vinfo(nil), a.locals...)
	start, end, failed := context.fresh("assignment_convert"), context.fresh("assignment_converted"), context.fresh("assignment_mismatch")
	a.label(start)
	a.aload(0)
	context.adoptBoundaryIntegerWith(want, "assign")
	a.label(end)
	if want.kind == kindUnit || context.assignable(fieldValueType(), want) {
		if err := context.coerceFieldAssignment(want); err != nil {
			return nil, err
		}
		context.packSuccess(want)
	} else if err := context.projectSemanticMode(want, nil, projectionAssignmentOutcome); err != nil {
		return nil, err
	}
	a.areturn()
	a.setStack([]vinfo{{kind: vtObject, class: assignmentMismatchClass}})
	a.locals = entry
	a.label(failed)
	a.invoke(0xb6, "java/lang/Throwable", "getMessage", "()Ljava/lang/String;", true)
	a.astore(context.scratchRef, "java/lang/String")
	a.newObject("able/prog/MessageError")
	a.dup()
	a.invoke(0xb7, "able/prog/MessageError", "<init>", "()V", true)
	a.dup()
	a.aload(context.scratchRef)
	a.putfield("able/prog/MessageError", "message", "Ljava/lang/String;")
	context.packFailure()
	a.areturn()
	a.handlers = append(a.handlers, exRange{start: start, end: end, handler: failed, catch: assignmentMismatchClass})
	method, err := a.finish(0x0009, "convert", methodDesc([]valType{fieldValueType()}, outcomeType(kindResult, want)))
	if err != nil {
		return nil, err
	}
	return (&classImage{name: class, super: "java/lang/Object", access: 0x0031, pool: pool, methods: []methodInfo{method}}).bytes(), nil
}
