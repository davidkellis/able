package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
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
	} else if call, ok := pipe.Right.(*ast.FunctionCall); ok {
		callee, args, explicit, trailing = call.Callee, call.Arguments, call.TypeArguments, call.IsTrailingLambda
		using = call.Using
	}
	plan.call = ast.NewFunctionCall(callee, append([]ast.Expression{ast.ID(plan.name)}, args...), explicit, trailing)
	plan.call.Using = using
	ast.SetSpan(plan.call, pipe.Span())
	g.pipes[pipe] = plan
	return plan, nil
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
	defer g.pipeScope(plan)()
	return g.inferHandleType(plan.call)
}

func (g *gen) scanPipe(pipe *ast.BinaryExpression) error {
	plan, err := g.planPipe(pipe)
	if err != nil || plan.scanned {
		return err
	}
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
