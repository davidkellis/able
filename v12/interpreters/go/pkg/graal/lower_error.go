package graal

import (
	"slices"

	"able/interpreter-go/pkg/ast"
)

const (
	raisedClass     = "able/prog/Raised"
	indexErrorClass = "able/prog/IndexError"
	rangeErrorClass = "able/prog/RangeError"
)

type rescueState struct {
	raised  binding
	payload binding
	prefix  binding
	result  valType
	handles bool // every result is a Future, and passes through unjoined
}

type ensureState struct {
	result binding
	thrown binding
}

func builtinErrorLayouts() []*structLayout {
	return []*structLayout{
		{name: "$MessageError", className: "able/prog/MessageError", implementsError: true, fields: []structField{{name: "message", typ: stringType()}}},
		{name: "FutureError", className: futureErrorClass, implementsError: true, fields: []structField{{name: "details", typ: stringType()}}},
		{name: "DivisionByZeroError", className: "able/prog/DivisionByZeroError", implementsError: true},
		{name: "MatchError", className: matchErrorClass, implementsError: true, fields: []structField{{name: "message", typ: stringType()}}},
		{name: "ShiftOutOfRangeError", className: "able/prog/ShiftOutOfRangeError", implementsError: true, fields: []structField{{name: "shift", typ: integerType(32, false)}}},
		{name: "OverflowError", className: "able/prog/OverflowError", implementsError: true, fields: []structField{{name: "operation", typ: stringType()}}},
		{name: "NegativeExponentError", className: "able/prog/NegativeExponentError", implementsError: true},
		{name: "UnwrapError", className: "able/prog/UnwrapError", implementsError: true},
		{name: "DivMod", className: divModClass, fields: []structField{
			{name: "quotient", typ: longType()},
			{name: "remainder", typ: longType()},
		}},
		{name: "IndexError", className: indexErrorClass, implementsError: true, fields: []structField{
			{name: "index", typ: longType()},
			{name: "length", typ: longType()},
		}},
		{name: "RangeError", className: rangeErrorClass, implementsError: true, fields: []structField{
			{name: "message", typ: stringType()},
		}},
	}
}

func addBuiltinErrors(structs map[string]*structLayout, order []*structLayout) []*structLayout {
	for _, layout := range builtinErrorLayouts() {
		// Mark the layout ambient before it can become the program-wide one:
		// a package that declares the name (the kernel declares the standard
		// errors) still registers it, and its formatting must stay the
		// runtime codec rather than source-level member lookup.
		layout.makeAmbient()
		if allStructs[layout.className] == nil {
			allStructs[layout.className] = layout
		}
		name := layout.name
		if own, exists := structs[name]; exists {
			if own.className == layout.className {
				continue
			}
			name = "$runtime:" + name // the program's own type has the name
		}
		structs[name] = layout
		order = append(order, layout)
	}
	ensureFutureStatusTypes(structs)
	ensureKernelErrorTypes(structs)
	ensureDivModTemplate(structs)
	order = addParseErrorLayouts(structs, order)
	return ensureIterStep(structs, order)
}

func ensureIterStep(structs map[string]*structLayout, order []*structLayout) []*structLayout {
	if _, ok := structs["IteratorEnd"]; !ok {
		layout := &structLayout{name: "IteratorEnd", className: iterEndClass, singleton: true}
		layout.makeAmbient()
		structs["IteratorEnd"] = layout
		order = append(order, layout)
	}
	if compileUnions == nil {
		compileUnions = map[string]*unionLayout{}
	}
	end := structs["IteratorEnd"]
	if _, ok := compileUnions[iterStepName]; !ok {
		layout := allUnions[iterStepClass]
		if layout == nil {
			iterEndEmitClass = end.className
			layout = &unionLayout{
				name:      iterStepName,
				className: iterStepClass,
				variants: []valType{
					longType(),
					{kind: kindStruct, class: end.className},
				},
			}
		}
		// One emitted class has one immutable tag layout. Later packages may
		// declare another sentinel; their unions need their own JVM identity.
		registerUnion(iterStepName, layout)
	}
	if _, ok := compileUnions[grapStepName]; !ok {
		layout := allUnions[grapStepClass]
		if layout == nil {
			layout = &unionLayout{
				name:      grapStepName,
				className: grapStepClass,
				variants: []valType{
					graphemeValueType(),
					{kind: kindStruct, class: iterEndEmitClass},
				},
			}
		}
		registerUnion(grapStepName, layout)
	}
	return order
}

func emitRaisedClass() ([]byte, error) {
	pool := newConstPool()
	a := newAssembler(pool)
	a.noteLocal(0, vinfo{kind: vtObject, class: raisedClass})
	a.noteLocal(1, vinfo{kind: vtObject, class: "java/lang/Object"})
	a.aload(0)
	a.invoke(0xb7, "java/lang/RuntimeException", "<init>", "()V", true)
	a.aload(0)
	a.aload(1)
	a.putfield(raisedClass, "value", "Ljava/lang/Object;")
	a.retV()
	init, err := a.finish(0x0001, "<init>", "(Ljava/lang/Object;)V")
	if err != nil {
		return nil, err
	}
	image := &classImage{
		name:    raisedClass,
		super:   "java/lang/RuntimeException",
		fields:  []fieldInfo{{access: 0x0001, name: "value", desc: "Ljava/lang/Object;"}},
		methods: []methodInfo{init},
		pool:    pool,
	}
	return image.bytes(), nil
}

func (g *gen) wrapRaised() {
	g.a.newObject(raisedClass)
	g.a.dupX1()
	g.a.swap()
	g.a.invoke(0xb7, raisedClass, "<init>", "(Ljava/lang/Object;)V", true)
	g.a.athrow()
}

func (g *gen) raiseEmpty(name string) {
	g.newEmptyError(name)
	g.wrapRaised()
}

func (g *gen) newEmptyError(name string) {
	layout := g.languageErrorLayout(name)
	g.a.newObject(layout.className)
	g.a.dup()
	g.a.invoke(0xb7, layout.className, "<init>", "()V", true)
}

// raiseOverflow raises OverflowError with its declared `operation` field
// filled in ("integer overflow").
func (g *gen) raiseOverflow() {
	layout := g.newArithmeticError("OverflowError")
	g.a.dup()
	g.a.ldcString("integer overflow")
	g.a.putfield(layout.className, "operation", "Ljava/lang/String;")
	g.wrapRaised()
}

// raiseShiftOutOfRange consumes the long shift count on the stack and raises
// ShiftOutOfRangeError with its declared `shift` field set to that count (0
// when the count does not fit i32).
func (g *gen) raiseShiftOutOfRange() {
	g.a.invoke(0xb8, "able/prog/Numerics", "shiftErrorCount", "(J)J", false)
	layout := g.newArithmeticError("ShiftOutOfRangeError")
	g.a.dupX2() // count obj -> obj count obj
	g.a.dupX2() // -> obj obj count obj
	g.a.popCat1()
	g.a.putfield(layout.className, "shift", "J")
	g.wrapRaised()
}

// raiseShiftOutOfRangeBelow raises from the operand pair `left count`,
// using only the operand stack (no scratch local changes frame types).
func (g *gen) raiseShiftOutOfRangeBelow() {
	g.a.invoke(0xb8, "able/prog/Numerics", "shiftErrorCount", "(JJ)J", false)
	g.raiseShiftOutOfRange()
}

func (g *gen) newArithmeticError(name string) *structLayout {
	layout := g.languageErrorLayout(name)
	g.a.newObject(layout.className)
	g.a.dup()
	g.a.invoke(0xb7, layout.className, "<init>", "()V", true)
	return layout
}

func (g *gen) emitCheckedDiv(rem bool) {
	g.a.dup2()
	g.a.lconst(0)
	g.a.lcmp()
	fail := g.fresh("div0")
	done := g.fresh("divok")
	g.a.ifBranch(0x99, fail)
	if rem {
		g.a.lrem()
	} else {
		g.a.ldiv()
	}
	g.a.gotoLabel(done)
	g.a.setStack([]vinfo{{kind: vtLong}, {kind: vtLong}})
	g.a.label(fail)
	g.a.popLong()
	g.a.popLong()
	g.raiseEmpty("DivisionByZeroError")
	g.a.setStack([]vinfo{{kind: vtLong}})
	g.a.label(done)
}

func (g *gen) emitRaise(expr ast.Expression) error {
	if pattern, ok := g.forPatternMismatches[expr]; ok {
		return g.emitForPatternMismatch(pattern, expr)
	}
	typ, err := g.emitExpr(expr)
	if err != nil {
		return err
	}
	if typ.kind == kindString {
		g.emitStringRaise()
		return nil
	}
	if !g.implementsError(typ) {
		// A union of errors or a view holds one; that value is raised.
		// What an open value holds shows at run time.
		if typ.kind != kindFieldValue && (typ.kind != kindUnion && typ.kind != kindInterface || !g.assignable(typ, errorType())) {
			return g.fail(expr, "raise requires an Error")
		}
		if err := g.coerce(typ, errorType(), expr); err != nil {
			return err
		}
	}
	g.wrapRaised()
	return nil
}

func (g *gen) emitStringRaise() {
	g.a.astore(g.scratchRef, "java/lang/String")
	g.a.newObject("able/prog/MessageError")
	g.a.dup()
	g.a.invoke(0xb7, "able/prog/MessageError", "<init>", "()V", true)
	g.a.dup()
	g.a.aload(g.scratchRef)
	g.a.putfield("able/prog/MessageError", "message", "Ljava/lang/String;")
	g.wrapRaised()
}

func (g *gen) scanRescue(expr *ast.RescueExpression) error {
	if expr == nil {
		return nil
	}
	if _, ok := g.rescues[expr]; ok {
		return nil
	}
	if err := g.scanExpr(expr.MonitoredExpression); err != nil {
		return err
	}
	state := rescueState{
		raised:  g.allocSlot(valType{kind: kindStruct, class: raisedClass}),
		payload: g.allocSlot(errorType()),
		prefix:  g.allocSlot(valType{kind: kindInterface, class: "[Ljava/lang/Object;"}),
	}
	g.rescues[expr] = state
	monitored, err := g.inferType(expr.MonitoredExpression)
	if err != nil {
		return err
	}
	types, handles := []valType{monitored}, []valType{}
	results := []ast.Expression{resultExpression(expr.MonitoredExpression)}
	if handles, err = g.appendFutureHandle(handles, expr.MonitoredExpression); err != nil {
		return err
	}
	saved := g.handler
	savedOn := g.handling
	g.handler = state.raised
	g.handling = true
	for _, clause := range expr.Clauses {
		if clause == nil {
			g.handling = savedOn
			g.handler = saved
			return g.fail(expr, "rescue clause is missing")
		}
		if err := g.scanPattern(clause.Pattern, state.payload.typ); err != nil {
			g.handling = savedOn
			g.handler = saved
			return err
		}
		previous := g.overlay
		overlay, err := g.overlayOf(clause.Pattern)
		if err != nil {
			return err
		}
		g.overlay = overlay
		if clause.Guard != nil {
			if err := g.scanExpr(clause.Guard); err != nil {
				g.handling = savedOn
				g.handler = saved
				return err
			}
		}
		if body := resultExpression(clause.Body); g.openEmptyLiteral(body) {
			var siblings siblingTypes
			for _, typ := range types {
				siblings.add(typ)
			}
			if err := g.adoptSiblingType(body, siblings); err != nil {
				return err
			}
		}
		if err := g.scanExpr(clause.Body); err != nil {
			g.handling = savedOn
			g.handler = saved
			return err
		}
		typ, err := g.inferType(clause.Body)
		if err != nil {
			g.overlay = previous
			g.handling = savedOn
			g.handler = saved
			return err
		}
		if clause.Guard == nil || !g.statementTerminates(clause.Guard) {
			types, results = append(types, typ), append(results, resultExpression(clause.Body))
			if handles, err = g.appendFutureHandle(handles, clause.Body); err != nil {
				return err
			}
		}
		g.overlay = previous
	}
	g.handling = savedOn
	g.handler = saved
	if state.handles = len(handles) == len(types) && slices.ContainsFunc(handles, func(typ valType) bool { return typ.kind == kindFuture }); state.handles {
		types = handles
	}
	g.adoptLiteralSiblings(results, types)
	state.result, err = g.joinFlowTypes(types)
	g.rescues[expr] = state
	return err
}

// appendFutureHandle adds expr's type if it is a Future or never a value.
func (g *gen) appendFutureHandle(handles []valType, expr ast.Expression) ([]valType, error) {
	typ, err := g.inferHandleType(expr)
	if err == nil && (typ.kind == kindFuture || typ.kind == kindNever) {
		handles = append(handles, typ)
	}
	return handles, err
}

// emitRescueResult emits the monitored expression or a clause's body.
func (g *gen) emitRescueResult(expr ast.Expression, state rescueState) (valType, error) {
	raw := g.rawFuture
	g.rawFuture = state.handles
	typ, err := g.emitTransferExpr(expr)
	g.rawFuture = raw
	return typ, err
}

func (g *gen) emitRescue(expr *ast.RescueExpression) (valType, error) {
	if err := g.scanRescue(expr); err != nil {
		return valType{}, err
	}
	state := g.rescues[expr]
	base := append([]vinfo(nil), g.a.stack...)
	g.saveRescuePrefix(state.prefix, base)
	start := g.fresh("rtry")
	handler := g.fresh("rcatch")
	done := g.fresh("rok")
	// Emitter-only temporaries created by the monitored expression are not
	// initialized on every exceptional edge. Named/scanned locals already
	// exist here; keep late temporaries out of handler and join frames.
	localCount := len(g.a.locals)
	g.a.label(start)
	monitored, err := g.emitRescueResult(expr.MonitoredExpression, state)
	if err != nil {
		return valType{}, err
	}
	if monitored.kind != kindNever {
		if err := g.coerce(monitored, state.result, expr.MonitoredExpression); err != nil {
			return valType{}, err
		}
		g.a.gotoLabel(done)
	}
	arithmetic := g.fresh("arithmetic_overflow")
	g.a.setStack([]vinfo{{kind: vtObject, class: "java/lang/ArithmeticException"}})
	g.a.locals = g.a.locals[:localCount]
	g.a.label(arithmetic)
	g.a.catchRange(start, arithmetic, arithmetic, "java/lang/ArithmeticException")
	g.a.invoke(0xb8, "able/prog/Numerics", "overflowOperation", "(Ljava/lang/ArithmeticException;)Ljava/lang/String;", false)
	overflow := g.newArithmeticError("OverflowError")
	g.a.dupX1() // operation obj -> obj operation obj
	g.a.swap()
	g.a.putfield(overflow.className, "operation", "Ljava/lang/String;")
	g.a.newObject(raisedClass)
	g.a.dupX1()
	g.a.swap()
	g.a.invoke(0xb7, raisedClass, "<init>", "(Ljava/lang/Object;)V", true)
	g.a.gotoLabel(handler)
	g.a.setStack([]vinfo{{kind: vtObject, class: raisedClass}})
	g.a.label(handler)
	g.a.catchRange(start, arithmetic, handler, raisedClass)
	g.a.astore(state.raised.slot, raisedClass)
	g.a.aload(state.raised.slot)
	g.a.getfield(raisedClass, "value", "Ljava/lang/Object;")
	g.a.checkcast(errorClass)
	g.store(state.payload.slot, state.payload.typ)
	g.restoreRescuePrefix(state.prefix, base)
	savedHandler := g.handler
	savedOn := g.handling
	g.handler = state.raised
	g.handling = true
	for _, clause := range expr.Clauses {
		next := g.fresh("rnext")
		if err := g.emitPattern(clause.Pattern, state.payload, next); err != nil {
			return valType{}, err
		}
		overlay, err := g.overlayOf(clause.Pattern)
		if err != nil {
			return valType{}, err
		}
		if clause.Guard != nil {
			saved := g.overlay
			g.overlay = overlay
			err := g.emitCondition(clause.Guard)
			g.overlay = saved
			if err == transferredOperand {
				g.a.setStack(base)
				g.a.locals = g.a.locals[:localCount]
				g.a.label(next)
				continue
			}
			if err != nil {
				return valType{}, err
			}
			g.a.ifBranch(0x99, next)
		}
		saved := g.overlay
		g.overlay = overlay
		body, err := g.emitRescueResult(clause.Body, state)
		g.overlay = saved
		if err != nil {
			return valType{}, err
		}
		if body.kind != kindNever {
			if err := g.coerce(body, state.result, clause.Body); err != nil {
				return valType{}, err
			}
			g.a.gotoLabel(done)
		}
		g.a.setStack(base)
		g.a.locals = g.a.locals[:localCount]
		g.a.label(next)
	}
	g.handling = savedOn
	g.handler = savedHandler
	g.a.aload(state.raised.slot)
	g.a.athrow()
	if state.result.kind != kindNever {
		g.a.setStack(append(append([]vinfo(nil), base...), state.result.vinfo()))
		g.a.locals = g.a.locals[:localCount]
		g.a.label(done)
	}
	return state.result, nil
}

func (g *gen) scanEnsure(expr *ast.EnsureExpression) error {
	if expr == nil {
		return nil
	}
	if _, ok := g.ensures[expr]; ok {
		return nil
	}
	if err := g.scanExpr(expr.TryExpression); err != nil {
		return err
	}
	// The value passes through unchanged: a Future is joined, if at all, by what
	// uses the whole expression.
	typ, err := g.inferHandleType(expr.TryExpression)
	if err != nil {
		return err
	}
	state := ensureState{result: binding{typ: typ}, thrown: g.allocSlot(valType{kind: kindStruct, class: "java/lang/Throwable"})}
	if typ.kind != kindNever {
		state.result = g.allocSlot(typ)
	}
	g.ensures[expr] = state
	if expr.EnsureBlock != nil {
		return g.scanStmts(expr.EnsureBlock.Body)
	}
	return nil
}

func (g *gen) emitEnsure(expr *ast.EnsureExpression) (valType, error) {
	if err := g.scanEnsure(expr); err != nil {
		return valType{}, err
	}
	state := g.ensures[expr]
	base := append([]vinfo(nil), g.a.stack...)
	start, handler, done := g.fresh("ensure_try"), g.fresh("ensure_catch"), g.fresh("ensure_done")
	localCount := len(g.a.locals)
	scope := &ensureScope{body: expr.EnsureBlock}
	g.ensureStack = append(g.ensureStack, scope)
	g.a.label(start)
	raw := g.rawFuture
	g.rawFuture = true
	typ, err := g.emitTransferExpr(expr.TryExpression)
	g.rawFuture = raw
	g.ensureStack = g.ensureStack[:len(g.ensureStack)-1]
	if err != nil {
		return valType{}, err
	}
	if !typ.same(state.result.typ) {
		return valType{}, g.fail(expr.TryExpression, "ensure expression type changed")
	}
	if typ.kind != kindNever {
		g.store(state.result.slot, typ)
		g.a.gotoLabel(done)
	}
	g.a.setStack([]vinfo{{kind: vtObject, class: "java/lang/Throwable"}})
	g.a.locals = g.a.locals[:localCount]
	g.a.label(handler)
	g.a.catchRange(start, handler, handler, "")
	g.a.astore(state.thrown.slot, "java/lang/Throwable")
	terminated, err := g.emitEnsureCleanup(scope.body)
	if err != nil {
		return valType{}, err
	}
	if !terminated {
		g.a.aload(state.thrown.slot)
		g.a.athrow()
	}
	for _, exit := range scope.exits {
		g.a.setStack(exit.next.prefix)
		g.a.locals = g.a.locals[:localCount]
		g.a.label(exit.entry)
		terminated, err := g.emitEnsureCleanup(scope.body)
		if err != nil {
			return valType{}, err
		}
		if !terminated {
			g.routeEnsureTransfer(exit.next)
		}
	}
	if typ.kind == kindNever {
		return typ, nil
	}
	g.a.setStack(base)
	g.a.locals = g.a.locals[:localCount]
	g.a.label(done)
	terminated, err = g.emitEnsureCleanup(scope.body)
	if err != nil {
		return valType{}, err
	}
	if terminated {
		return valType{kind: kindNever}, nil
	}
	g.load(state.result.slot, typ)
	return typ, nil
}
