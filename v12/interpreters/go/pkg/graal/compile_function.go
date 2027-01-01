package graal

import (
	"cmp"
	"errors"
	"fmt"
)

func emitFunction(filename string, pool *constPool, fn *fnSig, fns map[string]*fnSig, spawns *[]spawnSite, structs map[string]*structLayout, arrays map[string]valType, ifaces map[string]*ifaceLayout, generics map[string]*fnSig, specs map[string]*fnSig) (methodInfo, error) {
	if fn.emittedAs == "" && len(replacedIn) != 0 {
		if statements := replacementsOf(fn); len(statements) != 0 {
			return emitReplaceable(filename, pool, fn, statements, fns, spawns, structs, arrays, ifaces, generics, specs)
		}
	}
	method, result, err := lowerFunction(filename, pool, fn, fns, spawns, structs, arrays, ifaces, generics, specs)
	var tooLarge *methodTooLargeError
	if result.expanded && (result.code > hugeMethodCode || errors.As(err, &tooLarge)) {
		// The calls expanded in it may be what made it too large.
		copy := *fn
		copy.noExpansion = true
		fn = &copy
		method, _, err = lowerFunction(filename, pool, fn, fns, spawns, structs, arrays, ifaces, generics, specs)
	}
	if errors.As(err, &tooLarge) && !fn.chunkLiterals {
		// First fill large array literals from helper methods.
		copy := *fn
		copy.chunkLiterals = true
		fn = &copy
		method, _, err = lowerFunction(filename, pool, fn, fns, spawns, structs, arrays, ifaces, generics, specs)
	}
	if split := splitOversizedFunction(fn, err); split != nil {
		return emitFunction(filename, pool, split, fns, spawns, structs, arrays, ifaces, generics, specs)
	}
	return method, err
}

// newFunctionGen prepares the lowering of fn's body in its own scope.
func newFunctionGen(filename string, fn *fnSig, fns map[string]*fnSig, spawns *[]spawnSite, structs map[string]*structLayout, arrays map[string]valType, ifaces map[string]*ifaceLayout, generics map[string]*fnSig, specs map[string]*fnSig) *gen {
	if fn.home != nil {
		fns = fn.home.fnByName
		structs = fn.home.structs
		ifaces = fn.home.ifaces
		generics = fn.home.generics
		specs = fn.home.specs
	}
	g := &gen{
		file:          sourceFile(fn.fn, filename),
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
	// Lambdas and specializations are not in the package's signature scan.
	g.trackArray(fn.ret)
	for _, param := range fn.params {
		g.trackArray(param)
	}
	return g
}

// zeroFrame gives the body's locals their first values.
func (g *gen) zeroFrame() {
	g.zeroNamedLocals()
	for _, b := range g.patternSlots {
		g.zeroLocal(b)
	}
	g.zeroScalarArraySlots()
	g.zeroUpdateSlots()
}

// lowered describes a method's code.
type lowered struct {
	code     int  // its size
	expanded bool // it has expanded calls
	handles  bool // it has exception handlers
}

func lowerFunction(filename string, pool *constPool, fn *fnSig, fns map[string]*fnSig, spawns *[]spawnSite, structs map[string]*structLayout, arrays map[string]valType, ifaces map[string]*ifaceLayout, generics map[string]*fnSig, specs map[string]*fnSig) (method methodInfo, result lowered, err error) {
	defer enterFunctionTypes(fn)()
	noteNetFunction(fn, cmp.Or(fn.emittedAs, fn.jvm))
	if fn.importedProducer != nil {
		return methodInfo{}, result, fmt.Errorf("imported producer function must use its original dynamic scope")
	}
	if fn.extern != nil {
		method, err = emitJavaExternCall(pool, fn)
		return method, result, err
	}
	g := newFunctionGen(filename, fn, fns, spawns, structs, arrays, ifaces, generics, specs)
	if fn.namedMethod != nil {
		method, err = emitNamedImplementationAdapter(pool, fn, g.structs, g.ifaces)
		return method, result, err
	}
	method, err = g.lowerBody(pool)
	if g.a != nil {
		result = lowered{code: len(g.a.code), expanded: g.expanded, handles: len(g.a.handlers) != 0}
	}
	return method, result, err
}

func (g *gen) lowerBody(pool *constPool) (method methodInfo, err error) {
	fn := g.fn
	defer func() { err = g.placeFailure(err) }()
	if err := g.prescan(fn.fn); err != nil {
		return methodInfo{}, err
	}
	g.resetLocalVersions()
	g.a = newAssembler(pool)
	g.noteParams()
	g.a.growLocals(g.totalSlots)
	g.planScratchInitializers()
	g.emitCaptureCheck()
	g.initializeSchedulerBudget()
	g.beginRounds()
	g.zeroFrame()
	g.emitPolymorphicCaptures()
	if fn.formatting != nil {
		return g.emitFormattingBody(fn.formatting)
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
	return g.a.finish(0x0009, cmp.Or(fn.emittedAs, fn.jvm), fn.desc)
}
