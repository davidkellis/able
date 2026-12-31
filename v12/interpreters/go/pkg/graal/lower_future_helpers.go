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
	default:
		prefix := append([]vinfo(nil), g.a.stack...)
		bad, done := g.fresh("future_context_missing"), g.fresh("future_context_checked")
		g.a.invoke(0xb8, futuresClass, "cancelled", "()I", false)
		g.a.istore(g.scratchInt)
		g.a.iload(g.scratchInt)
		g.a.ifBranch(0x9b, bad)
		if id.Name == "future_cancelled" {
			g.a.iload(g.scratchInt)
		} else {
			g.a.invoke(0xb8, futuresClass, "yield", "()V", false)
		}
		result := append([]vinfo(nil), g.a.stack...)
		g.a.gotoLabel(done)
		g.a.setStack(prefix)
		g.a.label(bad)
		g.a.newObject(futureErrorClass)
		g.a.dup()
		g.a.invoke(0xb7, futureErrorClass, "<init>", "()V", true)
		g.a.dup()
		g.a.ldcString(id.Name + "() called outside a spawned task")
		g.a.putfield(futureErrorClass, "details", "Ljava/lang/String;")
		g.wrapRaised()
		g.a.setStack(result)
		g.a.label(done)
	}
	return typ, true, nil
}
