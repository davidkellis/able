package graal

import (
	"fmt"
	"slices"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

type pipePlan struct {
	name    string
	subject binding
	call    *ast.FunctionCall
	scanned bool
}

func isPipe(operator string) bool { return operator == "|>" || operator == "|>>" }

func pipeExpression(expr ast.Expression) (*ast.BinaryExpression, bool) {
	pipe, ok := expr.(*ast.BinaryExpression)
	return pipe, ok && isPipe(pipe.Operator)
}

func (g *gen) planPipe(pipe *ast.BinaryExpression) (*pipePlan, error) {
	if plan := g.pipes[pipe]; plan != nil {
		return plan, nil
	}
	// The result context must not constrain evaluation of the subject itself.
	saved, hinted := g.hint, g.hinted
	g.hinted = false
	typ, err := g.inferHandleType(pipe.Left)
	g.hint, g.hinted = saved, hinted
	if err != nil {
		return nil, err
	}
	if g.pipes == nil {
		g.pipes = map[*ast.BinaryExpression]*pipePlan{}
	}
	plan := &pipePlan{name: fmt.Sprintf("$pipe_subject_%d", len(g.pipes)), subject: binding{typ: typ}}
	callee := pipe.Right
	var args []ast.Expression
	var explicit []ast.TypeExpression
	var using []*ast.Identifier
	trailing := false
	if g.ownsPlaceholder(pipe.Right) {
		callee, err = g.pipePlaceholder(pipe.Right, typ, plan.name+"_ph")
		if err != nil {
			return nil, err
		}
	} else if call, ok := pipe.Right.(*ast.FunctionCall); ok && !g.completeCallOfCallable(call) {
		callee, args, explicit, trailing = call.Callee, call.Arguments, call.TypeArguments, call.IsTrailingLambda
		using = call.Using
	}
	plan.call = ast.NewFunctionCall(callee, append([]ast.Expression{ast.ID(plan.name)}, args...), explicit, trailing)
	plan.call.Using = using
	ast.SetSpan(plan.call, pipe.Span())
	g.pipes[pipe] = plan
	return plan, nil
}

// completeCallOfCallable reports a call that gets all its arguments and yields
// a callable (`5 |> adder(3)`): the pipe calls its result (spec 6.3.2). A call
// short of arguments is a partial application, which the subject completes.
func (g *gen) completeCallOfCallable(call *ast.FunctionCall) bool {
	saved, hinted := g.hint, g.hinted
	g.hinted = false
	defer func() { g.hint, g.hinted = saved, hinted }()
	if partial, err := g.partialValue(call); partial != nil || err != nil {
		return false
	}
	typ, err := g.inferHandleType(call)
	if err != nil {
		return false
	}
	if typ.kind == kindFunc || typ.kind == kindPolyFunc {
		return true
	}
	if templates, err := genericMethodsNamed(typ, "apply", g.structs, g.ifaces); err == nil && len(applyMethodTemplates(templates)) != 0 {
		return true
	}
	methods, err := methodsNamed(typ, "apply", g.structs, g.ifaces)
	return err == nil && slices.ContainsFunc(methods, func(method boundMethod) bool { return applicableApplyMethod(typ, method) })
}

// noteCalledLambda types the unannotated parameters of a lambda literal called
// where it stands (`{ x => x + 1 }(5)`) from the arguments.
func (g *gen) noteCalledLambda(call *ast.FunctionCall) {
	lambda, ok := call.Callee.(*ast.LambdaExpression)
	if !ok || !hasUntypedParameters(lambda.Params) || len(lambda.Params) != len(call.Arguments) || g.contextualLambdas[lambda] != nil {
		return
	}
	typed := *lambda
	typed.Params = append([]*ast.FunctionParameter(nil), lambda.Params...)
	saved, hinted := g.hint, g.hinted
	g.hinted = false
	defer func() { g.hint, g.hinted = saved, hinted }()
	for i, param := range typed.Params {
		if param == nil || paramTypeExpr(param) != nil {
			continue
		}
		typ, err := g.inferType(call.Arguments[i])
		if err != nil {
			return
		}
		written, ok := typeExprOf(typ)
		if !ok {
			return
		}
		copied := *param
		copied.ParamType = written
		typed.Params[i] = &copied
	}
	if g.contextualLambdas == nil {
		g.contextualLambdas = map[*ast.LambdaExpression]*ast.LambdaExpression{}
	}
	g.contextualLambdas[lambda] = &typed
}

func (g *gen) pipeScope(plan *pipePlan) func() {
	previous := g.overlay
	g.overlay = g.withOverlay(plan.name, plan.subject)
	return func() { g.overlay = previous }
}

func (g *gen) pipeType(pipe *ast.BinaryExpression) (valType, error) {
	plan, err := g.planPipe(pipe)
	if err != nil {
		return valType{}, err
	}
	g.typePipeSubject(pipe, plan)
	defer g.pipeScope(plan)()
	return g.inferHandleType(plan.call)
}

// typePipeSubject gives an open subject the number type with which the call has
// the expected type: `b: Box u8 := 1 |> box` calls box with a u8.
func (g *gen) typePipeSubject(pipe *ast.BinaryExpression, plan *pipePlan) {
	if !g.hinted || plan.scanned || !typechecker.OpenLiteral(pipe.Left) && !typechecker.OpenCallExpression(pipe.Left) {
		return
	}
	fits := func() bool {
		defer g.pipeScope(plan)()
		typ, err := g.inferHandleType(plan.call)
		return err == nil && g.assignable(typ, g.hint)
	}
	if fits() {
		return
	}
	own := plan.subject.typ
	for _, number := range g.numberTypesIn(g.hint, nil) {
		want, ok := g.withDefaultNumbersAs(own, number)
		if !ok || want.same(own) {
			continue
		}
		if typ, err := g.inferReceiverExpected(pipe.Left, want); err != nil || !typ.same(want) {
			continue
		}
		if plan.subject.typ = want; fits() {
			g.wantType(pipe.Left, want)
			return
		}
	}
	plan.subject.typ = own
}

func (g *gen) scanPipe(pipe *ast.BinaryExpression) error {
	plan, err := g.planPipe(pipe)
	if err != nil || plan.scanned {
		return err
	}
	g.typePipeSubject(pipe, plan)
	saved, hinted := g.hint, g.hinted
	g.hinted = false
	err = g.scanExpr(pipe.Left)
	g.hint, g.hinted = saved, hinted
	if err != nil {
		return err
	}
	plan.subject = g.allocSlot(plan.subject.typ)
	plan.scanned = true
	defer g.pipeScope(plan)()
	return g.scanExpr(plan.call)
}

func (g *gen) emitPipe(pipe *ast.BinaryExpression) (valType, error) {
	plan := g.pipes[pipe]
	if plan == nil || !plan.scanned {
		return valType{}, g.fail(pipe, "pipe was not scanned")
	}
	saved, hinted := g.hint, g.hinted
	g.hinted = false
	typ, err := g.emitHandle(pipe.Left)
	g.hint, g.hinted = saved, hinted
	if err != nil {
		return valType{}, err
	}
	if err := g.coerce(typ, plan.subject.typ, pipe.Left); err != nil {
		return valType{}, err
	}
	g.store(plan.subject.slot, plan.subject.typ)
	defer g.pipeScope(plan)()
	if g.lastCall == pipe {
		defer g.offerJump(plan.call)()
	}
	return g.emitHandle(plan.call)
}

func (g *gen) pipePlaceholder(expr ast.Expression, subject valType, prefix string) (*ast.LambdaExpression, error) {
	arity, err := placeholderArity(expr)
	if err != nil {
		return nil, g.fail(expr, "%v", err)
	}
	types := make([]valType, arity)
	types[0] = subject
	if arity > 1 {
		if g.hinted && g.hint.kind == kindFunc && len(functionShape(g.hint).params) == arity-1 {
			copy(types[1:], functionShape(g.hint).params)
		} else {
			lambda, _, err := g.placeholderLambda(expr)
			if err != nil {
				return nil, err
			}
			for i := 1; i < arity; i++ {
				types[i], err = g.typeOf(paramTypeExpr(lambda.Params[i]))
				if err != nil {
					return nil, err
				}
			}
		}
	}
	params := make([]*ast.FunctionParameter, arity)
	for i, typ := range types {
		typeExpr, ok := typeExprOf(typ)
		if !ok {
			return nil, g.fail(expr, "pipe placeholder parameter type is not lowered yet")
		}
		params[i] = ast.NewFunctionParameter(ast.ID(fmt.Sprintf("%s%d", prefix, i+1)), typeExpr)
	}
	return ast.NewLambdaExpression(params, rewriteNamedPlaceholder(expr, prefix), nil, nil, nil, true), nil
}
