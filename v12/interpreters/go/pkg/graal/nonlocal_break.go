package graal

import (
	"strconv"

	"able/interpreter-go/pkg/ast"
)

// `break 'label` inside a nested function leaves the breakpoint by unwinding
// the call stack (spec 8.3.3). Each execution of such a breakpoint creates a
// BreakTarget, which the nested function captures like any other local and
// throws. Breakpoints left only from their own frame keep direct jumps.
const breakTargetClass = "able/prog/BreakTarget"

type lexicalBreakpoint struct {
	expr  *ast.BreakpointExpression
	depth int // the function nesting depth it belongs to; -1 beyond a task
}

func (r *bindingResolver) enterFunction() func() {
	r.functionDepth++
	return func() { r.functionDepth-- }
}

// enterTask hides the enclosing breakpoints: `break` cannot cross `spawn`.
func (r *bindingResolver) enterTask() func() {
	saved := r.breakpoints
	r.breakpoints = nil
	return func() { r.breakpoints = saved }
}

func (r *bindingResolver) breakpoint(expr *ast.BreakpointExpression) error {
	r.breakpoints = append(r.breakpoints, lexicalBreakpoint{expr: expr, depth: r.functionDepth})
	defer func() { r.breakpoints = r.breakpoints[:len(r.breakpoints)-1] }()
	return r.block(expr.Body)
}

func (r *bindingResolver) breakTarget(stmt *ast.BreakStatement) {
	if stmt.Label == nil {
		return
	}
	for i := len(r.breakpoints) - 1; i >= 0; i-- {
		target := r.breakpoints[i]
		if target.expr.Label == nil || target.expr.Label.Name != stmt.Label.Name {
			continue
		}
		if target.depth == r.functionDepth {
			return
		}
		if target.expr.Target == nil {
			r.next++
			target.expr.Target = ast.ID("break$" + strconv.Itoa(r.next))
		}
		stmt.Target = ast.ID(target.expr.Target.Name)
		return
	}
}

// liftedPlaceholderForm reports a form whose handler or clauses run inside a
// placeholder lambda.
func liftedPlaceholderForm(expr ast.Expression) bool {
	operands, _ := placeholderOperands(expr)
	for _, operand := range operands {
		if ast.HasVisiblePlaceholder(operand) {
			return true
		}
	}
	return false
}

// breakResults holds each breakpoint's result type per type environment.
// Closures over the target may be typed before the result is known, so they
// share this storage instead of a copy.
var breakResults map[string]*valType

func (g *gen) declareBreakTarget(expr *ast.BreakpointExpression) *valType {
	if expr.Target == nil {
		return nil
	}
	key := expr.Target.Name + "|" + g.file + "|" + genericLambdaContext(g.subst, g.fn.self, nil)
	result := breakResults[key]
	if result == nil {
		result = &valType{}
		breakResults[key] = result
	}
	if result.kind == 0 && g.hinted && g.hint.kind != kindVoid {
		*result = g.hint // until scanBreakpoint knows the type
	}
	g.bindings[expr.Target.Name] = binding{slot: g.nextSlot, typ: valType{kind: kindStruct, class: breakTargetClass, elem: result}}
	g.nextSlot++
	g.leavesBreakpoints = true
	return result
}

// breakPrefixSlot keeps operands evaluated before a breakpoint expression,
// which an exception clears from the JVM stack.
func (g *gen) breakPrefixSlot(expr *ast.BreakpointExpression) binding {
	if expr.Target == nil {
		return binding{}
	}
	return g.allocSlot(valType{kind: kindInterface, class: "[Ljava/lang/Object;"})
}

// nonlocalBreakTypes infers the values that nested functions in body supply to
// the target breakpoint, each in its own function's frame, and adds them to
// values.
func (g *gen) nonlocalBreakTypes(body *ast.BlockExpression, target string, values *transferredValues) error {
	lambdas := directLambdas(body)
	for _, literal := range directGenerators(body) {
		lambdas = append(lambdas, generatorLambda(literal, valType{kind: kindIter, class: generatorInferenceClass}))
	}
	eachPlaceholderLambda(body, g.rootsPlaceholder, g.expectsFunction, func(expr ast.Expression) {
		if leavesBreakTarget(expr, target) {
			// Its parameter types are not settled yet.
			lambdas = append(lambdas, ast.NewLambdaExpression([]*ast.FunctionParameter{ast.NewFunctionParameter(ast.ID("@"), nil)}, expr, nil, nil, nil, false))
		}
	})
	for _, lambda := range lambdas {
		if !leavesBreakTarget(lambda, target) {
			continue
		}
		if contextual := g.contextualLambdas[lambda]; contextual != nil {
			lambda = contextual
		}
		params := make([]valType, len(lambda.Params))
		concrete := true
		for i, param := range lambda.Params {
			_, typ, err := paramType(param, g.structs, g.fn.self, g.ifaces, g.subst)
			if err != nil {
				concrete = false
				break
			}
			params[i] = valueType(typ)
		}
		if !concrete {
			if err := g.genericBreakTypes(lambda, target, values); err != nil {
				return err
			}
			continue
		}
		sig := g.lambdaInferenceSig(lambda, params)
		sig.fn.ReturnType = lambda.ReturnType
		sig.ret = valType{kind: kindVoid}
		if lambda.ReturnType != nil {
			ret, err := resolveTypeEnv(lambda.ReturnType, g.structs, g.ifaces, g.subst)
			if err != nil {
				return err
			}
			sig.ret = valueType(ret)
		}
		probe := g.inferenceContext(sig)
		probe.localVersions = &localVersionState{}
		if err := probe.prescan(sig.fn); err != nil {
			return err
		}
		probe.walkFlowSyntax(sig.fn.Body, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression:
				return false
			case *ast.BreakStatement:
				if n.Target == nil || n.Target.Name != target {
					return true
				}
				typ, ok := nilType(), true
				if n.Value != nil {
					typ, ok = probe.breakTypes[n]
				}
				if ok {
					values.add(typ, nil)
				} else {
					values.open = append(values.open, resultExpression(n.Value))
				}
			}
			return true
		})
		if err := probe.nonlocalBreakTypes(sig.fn.Body, target, values); err != nil {
			return err
		}
	}
	return nil
}

// genericBreakTypes types the breaks of a function that has no single concrete
// signature. The breakpoint has one type, so their values may not depend on
// the function's own parameters.
func (g *gen) genericBreakTypes(lambda *ast.LambdaExpression, target string, values *transferredValues) error {
	var failed error
	ast.Walk(lambda, func(node ast.Node) bool {
		stmt, ok := node.(*ast.BreakStatement)
		if !ok || stmt.Target == nil || stmt.Target.Name != target || failed != nil {
			return failed == nil
		}
		typ := nilType()
		if stmt.Value != nil {
			if open := resultExpression(stmt.Value); g.untypedEmptyLiteral(open) {
				values.open = append(values.open, open)
				return true
			}
			var err error
			if typ, err = g.inferType(stmt.Value); err != nil {
				failed = g.fail(stmt, "cannot infer the value of this break in a function without concrete parameter types; annotate it")
			}
		}
		values.add(typ, nil)
		return true
	})
	return failed
}

func leavesBreakTarget(node ast.Node, target string) bool {
	found := false
	ast.Walk(node, func(child ast.Node) bool {
		if stmt, ok := child.(*ast.BreakStatement); ok && stmt.Target != nil && stmt.Target.Name == target {
			found = true
		}
		return !found
	})
	return found
}

func (g *gen) emitNonlocalBreak(stmt *ast.BreakStatement) error {
	target, ok := g.lookupBinding(stmt.Target.Name)
	if !ok || target.typ.elem == nil || target.typ.elem.kind == 0 {
		return g.fail(stmt, "break '%s cannot reach its breakpoint", stmt.Label.Name)
	}
	result := *target.typ.elem
	typ := nilType()
	if stmt.Value == nil {
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
	} else {
		if open := resultExpression(stmt.Value); g.untypedEmptyLiteral(open) {
			if err := g.adoptSiblingType(open, siblingTypes{result}); err != nil {
				return err
			}
		}
		var err error
		leave := g.inBreakContext(stmt)
		typ, err = g.emitExpr(stmt.Value)
		leave()
		if err != nil {
			return err
		}
	}
	if err := g.coerce(typ, result, stmt); err != nil {
		return err
	}
	g.box(result)
	g.load(target.slot, target.typ)
	g.a.swap()
	if _, err := g.emitKernelOperation(func() (valType, error) {
		g.a.invoke(0xb6, breakTargetClass, "jump", "(Ljava/lang/Object;)L"+breakTargetClass+";", true)
		return target.typ, nil
	}); err != nil {
		return err
	}
	g.a.athrow()
	return nil
}

// breakFrame is the protected region of a breakpoint with a BreakTarget. Every
// way out of the region retires the target, as an ensure block would.
type breakFrame struct {
	target  binding
	scope   *ensureScope
	base    []vinfo
	start   string
	locals  int
	outside int
}

func (f *breakFrame) outerDepth(g *gen) int {
	if f == nil {
		return len(g.ensureStack)
	}
	return f.outside
}

func (g *gen) enterBreakTarget(expr *ast.BreakpointExpression) *breakFrame {
	target, _ := g.lookupBinding(expr.Target.Name)
	frame := &breakFrame{target: target, scope: &ensureScope{}, base: append([]vinfo(nil), g.a.stack...),
		start: g.fresh("break_try"), outside: len(g.ensureStack)}
	g.saveRescuePrefix(g.bps[expr].prefix, frame.base)
	g.freshHandlerCell(target)
	g.a.newObject(breakTargetClass)
	g.a.dup()
	g.a.ldcString(expr.Label.Name)
	g.a.invoke(0xb7, breakTargetClass, "<init>", "(Ljava/lang/String;)V", true)
	g.store(target.slot, target.typ)
	frame.locals = len(g.a.locals)
	g.ensureStack = append(g.ensureStack, frame.scope)
	g.a.label(frame.start)
	return frame
}

func (g *gen) leaveBreakTarget(frame *breakFrame, info bpInfo, asValue, terminated bool, end string) {
	g.ensureStack = g.ensureStack[:len(g.ensureStack)-1]
	retire := func() {
		g.load(frame.target.slot, frame.target.typ)
		g.a.invoke(0xb6, breakTargetClass, "exit", "()V", true)
	}
	handler, rethrow, done := g.fresh("break_catch"), g.fresh("break_rethrow"), g.fresh("break_done")
	if !terminated {
		g.a.gotoLabel(done)
	}
	thrown := vinfo{kind: vtObject, class: "java/lang/Throwable"}
	g.a.setStack([]vinfo{thrown})
	g.a.locals = g.a.locals[:frame.locals]
	g.a.label(handler)
	g.a.catchRange(frame.start, handler, handler, "")
	retire()
	g.a.dup()
	g.load(frame.target.slot, frame.target.typ)
	g.a.ifAcmpne(rethrow)
	g.a.popCat1()
	g.restoreRescuePrefix(info.prefix, frame.base)
	if asValue {
		g.load(frame.target.slot, frame.target.typ)
		g.a.getfield(breakTargetClass, "value", "Ljava/lang/Object;")
		g.unbox(info.result.typ)
		g.store(info.result.slot, info.result.typ)
	}
	g.a.gotoLabel(end)
	g.a.setStack([]vinfo{thrown})
	g.a.locals = g.a.locals[:frame.locals]
	g.a.label(rethrow)
	g.a.athrow()
	for _, exit := range frame.scope.exits {
		g.a.setStack(exit.next.prefix)
		g.a.locals = g.a.locals[:frame.locals]
		g.a.label(exit.entry)
		retire()
		g.routeEnsureTransfer(exit.next)
	}
	if !terminated {
		g.a.setStack(frame.base)
		g.a.locals = g.a.locals[:frame.locals]
		g.a.label(done)
		retire()
	}
}
