package graal

import (
	"errors"
	"fmt"
)

func emitFunction(filename string, pool *constPool, fn *fnSig, fns map[string]*fnSig, spawns *[]spawnSite, structs map[string]*structLayout, arrays map[string]valType, ifaces map[string]*ifaceLayout, generics map[string]*fnSig, specs map[string]*fnSig) (methodInfo, error) {
	method, err := emitFunctionOnce(filename, pool, fn, fns, spawns, structs, arrays, ifaces, generics, specs)
	var tooLarge *methodTooLargeError
	if errors.As(err, &tooLarge) && !fn.chunkLiterals {
		// First fill large array literals from helper methods.
		copy := *fn
		copy.chunkLiterals = true
		fn = &copy
		method, err = emitFunctionOnce(filename, pool, fn, fns, spawns, structs, arrays, ifaces, generics, specs)
	}
	if split := splitOversizedFunction(fn, err); split != nil {
		return emitFunction(filename, pool, split, fns, spawns, structs, arrays, ifaces, generics, specs)
	}
	return method, err
}

func emitFunctionOnce(filename string, pool *constPool, fn *fnSig, fns map[string]*fnSig, spawns *[]spawnSite, structs map[string]*structLayout, arrays map[string]valType, ifaces map[string]*ifaceLayout, generics map[string]*fnSig, specs map[string]*fnSig) (methodInfo, error) {
	defer enterFunctionTypes(fn)()
	if fn.importedProducer != nil {
		return methodInfo{}, fmt.Errorf("imported producer function must use its original dynamic scope")
	}
	if fn.extern != nil {
		return emitJavaExternCall(pool, fn)
	}
	filename = sourceFile(fn.fn, filename)
	if fn.home != nil {
		fns = fn.home.fnByName
		structs = fn.home.structs
		ifaces = fn.home.ifaces
		generics = fn.home.generics
		specs = fn.home.specs
	}
	if fn.namedMethod != nil {
		return emitNamedImplementationAdapter(pool, fn, structs, ifaces)
	}
	g := &gen{
		file:          filename,
		fn:            fn,
		fns:           fns,
		bindings:      map[string]binding{},
		localVersions: &localVersionState{},
		spawns:        spawns,
		structs:       structs,
		ifaces:        ifaces,
		generics:      generics,
		specs:         specs,
		subst:         fn.subst,
		aliases:       aliasesOf(fn),
		arrays:        arrays,
	}
	if err := g.prescan(fn.fn); err != nil {
		return methodInfo{}, err
	}
	g.resetLocalVersions()
	g.a = newAssembler(pool)
	g.noteParams()
	g.a.growLocals(g.totalSlots)
	g.emitCaptureCheck()
	g.initializeSchedulerBudget()
	g.zeroArithmeticScratch()
	g.zeroNamedLocals()
	for _, b := range g.patternSlots {
		g.zeroLocal(b)
	}
	g.zeroScalarArraySlots()
	g.zeroUpdateSlots()
	for i := 0; i < tempCount; i++ {
		g.a.lconst(0)
		g.a.lstore(g.tempBase + i*2)
	}
	g.a.iconst(0)
	g.a.istore(g.scratchInt)
	g.a.ldcString("")
	g.a.astore(g.scratchRef, "java/lang/String")
	g.a.newObject("java/lang/Object")
	g.a.dup()
	g.a.invoke(0xb7, "java/lang/Object", "<init>", "()V", true)
	g.a.astore(g.scratchObj, "java/lang/Object")
	g.emitPolymorphicCaptures()
	if fn.formatting != nil {
		return g.emitFormattingBody(fn.formatting)
	}
	if handled, err := g.emitPrimitiveAppendFunction(); handled || err != nil {
		if err != nil {
			return methodInfo{}, err
		}
		return g.a.finish(0x0009, fn.jvm, fn.desc)
	}
	guard := g.beginStackOverflowGuard()
	terminated, err := g.emitFunctionBody(fn.fn.Body)
	if err != nil {
		return methodInfo{}, err
	}
	if !terminated {
		switch fn.ret.kind {
		case kindVoid:
			g.a.retV()
		case kindUnit:
			g.emitUnit()
			g.a.areturn()
		default:
			return methodInfo{}, g.fail(fn.fn, "function %s must produce a value", fn.name)
		}
	}
	g.endStackOverflowGuard(guard)
	return g.a.finish(0x0009, fn.jvm, fn.desc)
}
