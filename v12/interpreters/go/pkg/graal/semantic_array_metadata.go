package graal

import "able/interpreter-go/pkg/ast"

// Open-boundary projections belong to the producer's actual typed Array.
// Stable static Array operations keep their primitive/native carriers.
func (g *gen) semanticArrayMetadata(pool *constPool, class string, owner valType) ([]methodInfo, error) {
	var methods []methodInfo
	for _, write := range []bool{false, true} {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		a.noteLocal(1, fieldValueType().vinfo())
		a.noteLocal(2, stringType().vinfo())
		first := 3
		if write {
			a.noteLocal(3, fieldValueType().vinfo())
			first++
		}
		context := g.callableConversionContext(a, first)
		a.ldcString("")
		a.astore(context.scratchRef, "java/lang/String")
		locals := append([]vinfo(nil), a.locals...)
		failed := context.fresh("metadata_mismatch")
		for _, name := range []string{"length", "capacity"} {
			next := context.fresh("metadata_next")
			a.aload(2)
			a.ldcString(name)
			a.invoke(0xb6, "java/lang/String", "equals", "(Ljava/lang/Object;)Z", true)
			a.ifBranch(0x99, next)
			target := integerType(32, false)
			var value binding
			if write {
				start, end := context.fresh("metadata_convert"), context.fresh("metadata_converted")
				a.label(start)
				a.aload(3)
				context.adoptBoundaryIntegerWith(target, "assign")
				if err := context.coerceFieldAssignment(target); err != nil {
					return nil, err
				}
				a.label(end)
				a.handlers = append(a.handlers, exRange{start: start, end: end, handler: failed, catch: assignmentMismatchClass})
				value = context.allocDynamicCallStage(target)
				context.store(value.slot, target)
			}
			a.aload(1)
			a.getfield(fieldValueClass, "value", "Ljava/lang/Object;")
			a.checkcast(owner.class)
			if write {
				context.load(value.slot, target)
				a.invoke(0xb6, owner.class, "$set_"+name, "(J)V", true)
				context.load(value.slot, target)
			} else if _, err := context.emitArrayMetadataField(&ast.MemberAccessExpression{Member: ast.ID(name)}, owner); err != nil {
				return nil, err
			}
			if err := context.emitFieldValue(target); err != nil {
				return nil, err
			}
			a.areturn()
			a.setStack(nil)
			a.locals = append([]vinfo(nil), locals...)
			a.label(next)
		}
		a.aconstNull()
		a.checkcast(fieldValueClass)
		a.areturn()
		params := []valType{fieldValueType(), stringType()}
		method := "field"
		if write {
			a.setStack([]vinfo{{kind: vtObject, class: assignmentMismatchClass}})
			a.locals = append([]vinfo(nil), locals...)
			a.label(failed)
			a.invoke(0xb6, "java/lang/Throwable", "getMessage", "()Ljava/lang/String;", true)
			a.astore(context.scratchRef, "java/lang/String")
			a.newObject("able/prog/MessageError")
			a.dup()
			a.invoke(0xb7, "able/prog/MessageError", "<init>", "()V", true)
			a.dup()
			a.aload(context.scratchRef)
			a.putfield("able/prog/MessageError", "message", "Ljava/lang/String;")
			if err := context.emitFieldValue(errorType()); err != nil {
				return nil, err
			}
			a.areturn()
			method = "assignField"
			params = append(params, fieldValueType())
		}
		result, err := a.finish(0x0001, method, methodDesc(params, fieldValueType()))
		if err != nil {
			return nil, err
		}
		methods = append(methods, result)
	}
	return methods, nil
}
