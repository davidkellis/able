package graal

import "able/interpreter-go/pkg/ast"

// Expansion of small functions. A call of a small function that is known at
// compile time is replaced by the function's body, lowered in the caller's
// method by a generator of its own: the arguments are already on the stack
// and become the body's parameters, `return` jumps behind the body, and where
// the call's consumer has a sink (outcome_sink.go) the body's results go
// straight to the consumer's code.
//
// The choice looks at the body's form and size only. A function on a call
// cycle keeps its calls, as does one with a loop, a task, a cleanup, a handler
// or a function value in it, and code defined at run time.

const (
	// expansionNodes and expansionCode bound the syntax and the bytecode of an
	// expanded body, with everything expanded inside it.
	expansionNodes = 80
	expansionCode  = 240
	// A method the JIT compiles stays one it compiles (HugeMethodLimit).
	hugeMethodCode = 8000
	expandedMethod = 6000
)

// expansion is the state of a generator whose body is part of its host's.
type expansion struct {
	sink    *outcomeSink
	prefix  []vinfo
	end     string
	callers string // source positions of the calls being expanded, innermost first
	base    int
	host    *gen
}

type expansionVerdict struct {
	probing, refused bool
	code             int
}

var expansionVerdicts map[string]*expansionVerdict

// callStatic calls sig with its arguments on the stack. The type is kindNever
// when the result went to the current sink.
func (g *gen) callStatic(sig *fnSig) (valType, error) {
	body := sig
	if sig.shared != nil {
		body = sig.shared // the caller's own types say nothing about the body
	}
	if g.expandable(body) {
		typ, err := g.expandCall(body, dictionarySpecKey(body.ret) == dictionarySpecKey(sig.ret))
		if err == nil && typ.kind != kindNever {
			typ = sig.ret
		}
		return typ, err
	}
	return g.invokeStatic(sig)
}

func (g *gen) callDiscarded(sig *fnSig) error {
	typ, err := g.callStatic(sig)
	if err == nil {
		g.discard(typ)
	}
	return err
}

func (g *gen) invokeStatic(sig *fnSig) (valType, error) {
	g.a.invoke(0xb8, programClass, sig.jvm, sig.desc, false)
	return sig.ret, nil
}

func (g *gen) expandable(sig *fnSig) bool {
	if g.fn == nil || g.fn.noExpansion || g.inDynamicRealm() || g.a.scratch == nil || !g.holdReady || !g.powReady || !g.euclidReady {
		return false
	}
	if !expandableForm(sig) {
		return false
	}
	verdict := g.probeExpansion(sig)
	return !verdict.refused && len(g.a.code)+verdict.code <= expandedMethod
}

func expandableForm(sig *fnSig) bool {
	fn := sig.fn
	if fn == nil || fn.Body == nil || sig.generic || sig.extern != nil || sig.importedProducer != nil || sig.formatting != nil ||
		sig.captureRoute != nil || pendingImplRoutes[sig] != nil || sig.namedMethod != nil || len(sig.polyCaptures) != 0 ||
		len(sig.captureNames) != 0 || len(sig.captureTypes) != 0 || sig.inferring || sig.spawnCallable != nil || sig.spawnTarget != nil ||
		sig.spawnResult != nil || sig.localReturns != nil || sig.lexicalReturns != nil || len(sig.dynImports) != 0 ||
		sig.home == nil || sig.home.dynamicSource || sig.name == spawnBlockName {
		return false
	}
	return smallBody(fn.Body)
}

// smallBodies caches the syntactic part of the choice.
var smallBodies map[*ast.BlockExpression]bool

func smallBody(body *ast.BlockExpression) bool {
	if small, known := smallBodies[body]; known {
		return small
	}
	nodes, plain := 0, true
	ast.Walk(body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.WhileLoop, *ast.ForLoop, *ast.LoopExpression, *ast.BreakpointExpression, *ast.SpawnExpression,
			*ast.AwaitExpression, *ast.EnsureExpression, *ast.RescueExpression, *ast.RethrowStatement, *ast.LambdaExpression,
			*ast.IteratorLiteral, *ast.YieldStatement, *ast.PlaceholderExpression, *ast.FunctionDefinition, *ast.DynImportStatement:
			plain = false
		}
		nodes++
		return plain && nodes <= expansionNodes
	})
	if smallBodies == nil {
		smallBodies = map[*ast.BlockExpression]bool{}
	}
	smallBodies[body] = plain && nodes <= expansionNodes
	return smallBodies[body]
}

// probeExpansion lowers sig once on its own, which tells its size and whether
// a call in it, or in what it expands, leads back to it.
func (g *gen) probeExpansion(sig *fnSig) *expansionVerdict {
	key := sig.jvm + sig.desc
	verdict := expansionVerdicts[key]
	if verdict != nil {
		if verdict.probing {
			verdict.refused = true
		}
		return verdict
	}
	if expansionVerdicts == nil {
		expansionVerdicts = map[string]*expansionVerdict{}
	}
	verdict = &expansionVerdict{probing: true}
	expansionVerdicts[key] = verdict
	if sig.inferReturn {
		if _, err := g.functionReturn(sig); err != nil {
			delete(expansionVerdicts, key)
			return &expansionVerdict{refused: true}
		}
	}
	_, code, err := lowerFunction(g.file, g.a.pool, sig, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
	verdict.probing = false
	verdict.code = code
	if err != nil || code > expansionCode || sig.captureRoute != nil {
		verdict.refused = true
	}
	return verdict
}

// expandCall lowers sig's body in place of a call. Its results may go to the
// caller's sink only where they have the types the caller sees.
func (g *gen) expandCall(sig *fnSig, sameTypes bool) (_ valType, err error) {
	leave := enterFunctionTypes(sig)
	defer leave()
	sink := g.tail
	if sink != nil && (!sameTypes || !sig.ret.same(sink.want)) {
		sink = nil
	}
	a := g.a
	prefix := append([]vinfo(nil), a.stack[:len(a.stack)-len(sig.params)]...)
	e := newFunctionGen(g.file, sig, g.fns, g.spawns, g.structs, g.arrays, g.ifaces, g.generics, g.specs)
	e.expansion = &expansion{sink: sink, prefix: prefix, base: max(g.totalSlots, g.nextSlot, len(a.locals)), host: g}
	if a.sourceSite > 0 {
		e.expansion.callers = "\n" + sourceSites[a.sourceSite-1]
	}
	if err := e.prescan(sig.fn); err != nil {
		return valType{}, err
	}
	e.resetLocalVersions()
	e.a, e.labelN = a, g.labelN
	e.expansion.end = e.fresh("expanded")
	locals := append([]vinfo(nil), a.locals...)
	site := a.sourceSite
	a.growLocals(e.totalSlots)
	slot := e.paramSlots
	for i := len(sig.params) - 1; i >= 0; i-- {
		slot -= sig.params[i].slots()
		e.storeRaw(slot, sig.params[i])
	}
	e.zeroFrame()
	terminated, err := e.emitFunctionBody(sig.fn.Body)
	if err != nil {
		return valType{}, e.placeFailure(err)
	}
	if !terminated {
		if sig.ret.kind == kindUnit {
			e.emitUnit()
		} else if sig.ret.kind != kindVoid {
			return valType{}, e.fail(sig.fn, "function %s must produce a value", sig.name)
		}
		e.rawReturn(sig.ret)
	}
	a.setSource(site)
	g.labelN = e.labelN
	a.locals = locals
	if sink != nil {
		sink.used = true
		return valType{kind: kindNever}, nil
	}
	if sig.ret.kind == kindVoid {
		a.setStack(prefix)
	} else {
		a.setStack(append(prefix, sig.ret.vinfo()))
	}
	a.label(e.expansion.end)
	return sig.ret, nil
}

// storeRaw stores into a parameter's own slot, before a captured parameter
// moves to its cell.
func (g *gen) storeRaw(slot int, typ valType) {
	switch typ.kind {
	case kindVoid:
	case kindFloat, kindDouble:
		g.a.floatStore(slot, typ.vinfo())
	case kindLong:
		g.a.lstore(slot)
	case kindBool:
		g.a.istore(slot)
	default:
		g.a.astore(slot, typ.class)
	}
}

// adoptHostScratch replaces the end of a function's frame layout: an expanded
// body uses its host's scratch slots, as any expression of the host does.
func (g *gen) adoptHostScratch() {
	h := g.expansion.host
	g.euclidBase, g.euclidReady = h.euclidBase, h.euclidReady
	g.powBase, g.powReady = h.powBase, h.powReady
	g.holdBase, g.holdReady = h.holdBase, h.holdReady
	g.floatBase = h.floatBase
	g.tempBase, g.scratchInt, g.scratchRef, g.scratchObj = h.tempBase, h.scratchInt, h.scratchRef, h.scratchObj
	g.totalSlots = g.nextSlot
}

// leaveExpansion ends an expanded body with its result, if any, on the stack.
func (g *gen) leaveExpansion(typ valType) error {
	x := g.expansion
	if x.sink != nil {
		return g.deliver(x.sink, typ, g.fn.ret, nil)
	}
	g.trimBelow(x.prefix, typ)
	g.a.gotoLabel(x.end)
	g.a.stack = nil
	return nil
}

// trimBelow removes what lies between prefix and the value on the stack.
func (g *gen) trimBelow(prefix []vinfo, typ valType) {
	if typ.kind == kindVoid {
		g.trimOperandStack(prefix)
		return
	}
	if len(g.a.stack) == len(prefix)+1 {
		return
	}
	locals := append([]vinfo(nil), g.a.locals...)
	slot := max(g.totalSlots, g.nextSlot, len(g.a.locals))
	g.a.growLocals(slot + typ.slots())
	g.storeRaw(slot, typ)
	g.trimOperandStack(prefix)
	g.load(slot, typ)
	g.a.locals = locals
}

// offerReturn offers the sink of an expanded call to the value the body
// returns.
func (g *gen) offerReturn(value ast.Node) func() {
	if g.expansion == nil || g.expansion.sink == nil {
		return func() {}
	}
	return g.offerSink(g.expansion.sink, value)
}
