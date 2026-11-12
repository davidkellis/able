package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// The declaration owns conversions and native captures. Factories run in the
// caller; their Callable invokes the exact selected Program method later.
func (g *gen) dynamicNamedSpawnArguments(pool *constPool, fn *fnSig, owner string) ([]methodInfo, error) {
	minimum, maximum := len(fn.params), len(fn.params)
	if minimum > 0 && nullableParameter(fn.params[minimum-1]) {
		minimum--
	}
	callable := valType{kind: kindInterface, class: "java/util/concurrent/Callable"}
	var methods []methodInfo
	class := owner + "$Spawn"
	context := *g
	context.fn, context.subst, context.aliases = fn, fn.subst, aliasesOf(fn)
	body, err := context.emitSpawnClass(spawnSite{className: class, jvm: fn.jvm, desc: fn.desc, pure: context.dynamicPreparedSpawnIsPure(fn),
		argc: maximum, params: fn.params, ret: dynamicValueType(), bodyRet: fn.ret, openResult: fn.ret.kind != kindFieldValue})
	if err != nil {
		return nil, err
	}
	lambdaClasses = append(lambdaClasses, namedBytes{name: class, body: body})
	for arity := 0; arity <= maximum; arity++ {
		a := newAssembler(pool)
		params := make([]valType, arity)
		for index := range params {
			params[index] = fieldValueType()
			a.noteLocal(index, params[index].vinfo())
		}
		if arity < minimum {
			for index := range params {
				a.aload(index)
			}
			a.invoke(0xb8, owner, fmt.Sprintf("partial$%d", arity), methodDesc(params, fieldValueType()), false)
			a.invoke(0xb8, "able/prog/OpenSpawn", "result", methodDesc([]valType{fieldValueType()}, callable), false)
		} else {
			context := g.callableConversionContext(a, arity)
			context.fn, context.subst, context.aliases = fn, fn.subst, aliasesOf(fn)
			context.bindings, context.overlay, context.boxed, context.localVersions = map[string]binding{}, nil, nil, nil
			a.ldcString("")
			a.astore(context.scratchRef, "java/lang/String")
			var arguments []binding
			for index, want := range fn.params {
				_, err := context.emitKernelOperation(func() (valType, error) {
					if index < arity {
						a.aload(index)
						if !dynamicEntryLiteralArgument(fn, index) {
							context.adoptBoundaryInteger(want)
						}
						return want, context.coerce(fieldValueType(), want, fn.fn)
					}
					a.aconstNull()
					a.checkcast("java/lang/Object")
					return want, context.coerce(nilType(), want, fn.fn)
				})
				if err != nil {
					return nil, err
				}
				argument := context.allocDynamicCallStage(want)
				context.store(argument.slot, want)
				arguments = append(arguments, argument)
			}
			a.newObject(class)
			a.dup()
			for _, argument := range arguments {
				context.load(argument.slot, argument.typ)
			}
			a.invoke(0xb7, class, "<init>", methodDesc(fn.params, valType{kind: kindVoid}), true)
		}
		a.areturn()
		method, err := a.finish(0x0009, fmt.Sprintf("prepare$%d", arity), methodDesc(params, callable))
		if err != nil {
			return nil, err
		}
		methods = append(methods, method)
	}
	return methods, nil
}

func (g *gen) dynamicPreparedSpawnIsPure(fn *fnSig) bool {
	if fn == nil || fn.fn == nil || fn.fn.Body == nil || fn.extern != nil || fn.kernelDelegate {
		return false
	}
	if fn.exportedEntry {
		return g.dynamicForwardedSpawnIsPure(fn)
	}
	// Use the same closed-body proof as an exported lambda. It excludes live
	// helpers, free names, captured dictionaries and effectful conversions.
	return g.callableTaskProof(&ast.LambdaExpression{Params: fn.fn.Params, Body: fn.fn.Body}, fn)
}
