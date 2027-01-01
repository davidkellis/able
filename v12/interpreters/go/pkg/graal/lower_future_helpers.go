package graal

import "able/interpreter-go/pkg/ast"

const futuresClass = "able/prog/Futures"
const futureErrorClass = "able/prog/FutureError"

func (g *gen) futureHelperType(call *ast.FunctionCall) (valType, bool, error) {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok || g.fns[id.Name] != nil || g.generics[id.Name] != nil {
		return valType{}, false, nil
	}
	if _, local := g.lookupBinding(id.Name); local {
		return valType{}, false, nil
	}
	var typ valType
	switch id.Name {
	case "same":
		if len(call.Arguments) == 1 && kernelHashScope != nil {
			return valType{}, false, nil // a partial application (spec 7.5)
		}
		if len(call.Arguments) != 2 || len(call.TypeArguments) > 1 {
			return valType{}, true, g.fail(call, "same expects two arguments")
		}
		return boolType(), true, nil
	case replacementStart, replacementEnd:
		return valType{kind: kindVoid}, true, nil
	case "future_yield", "future_flush":
		typ = valType{kind: kindVoid}
	case "future_cancelled":
		typ = boolType()
	case "future_pending_tasks":
		typ = sizeType()
	default:
		return valType{}, false, nil
	}
	if len(call.Arguments) != 0 || len(call.TypeArguments) != 0 {
		return valType{}, true, g.fail(call, "%s expects no arguments", id.Name)
	}
	return typ, true, nil
}

func (g *gen) emitFutureHelper(call *ast.FunctionCall) (valType, bool, error) {
	typ, found, err := g.futureHelperType(call)
	if !found || err != nil {
		return typ, found, err
	}
	id := call.Callee.(*ast.Identifier)
	switch id.Name {
	case "same":
		return typ, true, g.emitIdentity(call)
	case "future_pending_tasks":
		// A preemptive runtime may expose zero when no runnable-queue metric is
		// available (spec 12.2.4). This does not promise task completion.
		g.a.lconst(0)
	case replacementStart:
		return typ, true, g.emitReplace(call)
	case replacementEnd:
		g.a.invoke(0xb8, replacementsClass, "end", "()V", false)
	case "future_flush":
		g.a.invoke(0xb8, futuresClass, "flush", "()V", false)
	case "future_yield":
		g.a.invoke(0xb8, futuresClass, "yield", "()V", false)
	case "future_cancelled":
		g.a.invoke(0xb8, futuresClass, "isCancelled", "()Z", false)
	}
	return typ, true, nil
}
