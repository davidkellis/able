package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Virtual threads unmount at blocking operations and explicit yields. A source
// loop must therefore yield periodically even when its body never blocks.
const schedulerQuantum = 1024

func (g *gen) planSchedulerBudget() {
	g.schedulerBudget = -1
	if netTarget {
		return // no polls: the scheduler for .NET starts another thread instead
	}
	if g.fn == nil || g.fn.fn == nil || g.fn.fn.Body == nil {
		return
	}
	loop := g.fn.nextRound != nil || hasTailCall(g.fn.fn.Body)
	ast.Walk(g.fn.fn.Body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.LambdaExpression, *ast.SpawnExpression, *ast.FunctionDefinition:
			return false // Each generated function owns its budget.
		case *ast.WhileLoop, *ast.ForLoop, *ast.LoopExpression:
			loop = true
		}
		return !loop
	})
	if loop {
		g.schedulerBudget = g.nextSlot
		g.nextSlot++
	}
}

func (g *gen) initializeSchedulerBudget() {
	if g.schedulerBudget < 0 {
		return
	}
	g.a.iconst(schedulerQuantum)
	g.a.istore(g.schedulerBudget)
	g.a.backedge = func() {
		skip := fmt.Sprintf("scheduler_poll_%d", g.labelN)
		g.labelN++
		g.a.pollingEnabled()
		g.a.ifBranch(0x99, skip) // ifeq: no task has ever been spawned
		g.a.iload(g.schedulerBudget)
		g.a.iconst(-1)
		g.a.iadd()
		g.a.istore(g.schedulerBudget)
		g.a.iload(g.schedulerBudget)
		if nativeImage {
			poll := skip + "_now"
			g.a.rarely(0x9e, poll) // ifle
			g.a.branch(0xa7, skip)
			g.a.label(poll)
		} else {
			g.a.ifBranch(0x9d, skip) // ifgt
		}
		g.a.invoke(0xb8, "able/prog/Futures", "poll", "()V", false)
		g.a.iconst(schedulerQuantum)
		g.a.istore(g.schedulerBudget)
		g.a.label(skip)
	}
}
