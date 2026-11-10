package interpreter

import "able/interpreter-go/pkg/ast"

// A visible argument write must not replace the function selected for this
// call. Other name calls retain their existing cache and unwind behavior.
func bytecodeCallNeedsCalleeSnapshot(call *ast.FunctionCall) bool {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return false
	}
	written := false
	for _, arg := range call.Arguments {
		ast.Walk(arg, func(node ast.Node) bool {
			if write, ok := node.(*ast.AssignmentExpression); ok && write.Operator != ast.AssignmentDeclare {
				if target, ok := write.Left.(*ast.Identifier); ok && target.Name == id.Name {
					written = true
				}
			}
			return !written
		})
	}
	return written
}

func bytecodeCallNameSlotArgsInstruction(ctx *bytecodeLoweringContext, name string, call *ast.FunctionCall) (bytecodeInstruction, bool) {
	if ctx == nil || ctx.frameLayout == nil || call == nil || name == "" {
		return bytecodeInstruction{}, false
	}
	if len(call.Arguments) == 0 || len(call.Arguments) > 3 {
		return bytecodeInstruction{}, false
	}
	slots := [3]int{-1, -1, -1}
	for idx, arg := range call.Arguments {
		ident, ok := arg.(*ast.Identifier)
		if !ok || ident == nil {
			return bytecodeInstruction{}, false
		}
		slot, found := ctx.lookupSlot(ident.Name)
		if !found {
			return bytecodeInstruction{}, false
		}
		slots[idx] = slot
	}
	return bytecodeInstruction{
		op:           bytecodeOpCallName,
		name:         name,
		nameSimple:   bytecodeSimpleLookupName(name),
		argCount:     len(call.Arguments),
		target:       slots[0],
		loopBreak:    slots[1],
		loopContinue: slots[2],
		node:         call,
		slotArgs:     true,
	}, true
}
