package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func emitBytecodeFunctionCall(ctx *bytecodeLoweringContext, i *Interpreter, n *ast.FunctionCall) error {
	if len(n.Using) != 0 || ctx.callDesignated(n) {
		return emitBytecodeCallWithCalleeOnStack(ctx, i, n)
	}
	if member, ok := n.Callee.(*ast.MemberAccessExpression); ok && member != nil {
		memberName := bytecodeIdentifierMemberName(member.Member)
		if ctx.lexicalMemberNames[memberName] {
			return emitLexicalMemberCall(ctx, i, n, member)
		}
		if instr, ok := bytecodeArrayReadSlotInstruction(ctx, n, member, memberName); ok {
			ctx.emit(instr)
			return nil
		}
		staticReceiver := false
		if instr, ok := bytecodeStaticReceiverInstruction(ctx, member, memberName, len(n.Arguments)); ok {
			ctx.emit(instr)
			staticReceiver = true
		} else if err := emitExpression(ctx, i, member.Object); err != nil {
			return err
		}
		if member.Safe {
			ctx.emit(bytecodeInstruction{op: bytecodeOpDup})
			jumpToNil := ctx.emit(bytecodeInstruction{op: bytecodeOpJumpIfNil, target: -1})
			if memberName != "" {
				ctx.emit(bytecodeInstruction{op: bytecodeOpPrepareFieldCall, name: memberName, node: member})
			}
			for _, arg := range n.Arguments {
				if err := emitExpression(ctx, i, arg); err != nil {
					return err
				}
			}
			if memberName != "" {
				op := bytecodeOpCallMember
				if i.bytecodeGenericUnionMethodCallProven(n) {
					op = bytecodeOpCallGenericUnionMember
				}
				ctx.emit(bytecodeInstruction{op: op, name: memberName, argCount: len(n.Arguments), node: n, safe: true})
			} else {
				ctx.emit(bytecodeInstruction{
					op:            bytecodeOpMemberAccess,
					name:          memberName,
					node:          member,
					preferMethods: true,
				})
				ctx.emit(bytecodeInstruction{op: bytecodeOpCall, argCount: len(n.Arguments), node: n})
			}
			jumpToEnd := ctx.emit(bytecodeInstruction{op: bytecodeOpJump, target: -1})
			ctx.patchJump(jumpToNil, len(ctx.instructions))
			ctx.emit(bytecodeInstruction{op: bytecodeOpPop})
			ctx.emit(bytecodeInstruction{op: bytecodeOpConst, value: runtime.NilValue{}})
			ctx.patchJump(jumpToEnd, len(ctx.instructions))
			return nil
		}
		if memberName != "" {
			ctx.emit(bytecodeInstruction{op: bytecodeOpPrepareFieldCall, name: memberName, node: member})
		}
		for _, arg := range n.Arguments {
			if err := emitExpression(ctx, i, arg); err != nil {
				return err
			}
		}
		if memberName != "" {
			if staticReceiver {
				ctx.emit(bytecodeStaticMemberCallInstruction(memberName, len(n.Arguments), n))
			} else if i.bytecodeGenericUnionMethodCallProven(n) {
				ctx.emit(bytecodeInstruction{op: bytecodeOpCallGenericUnionMember, name: memberName, argCount: len(n.Arguments), node: n})
			} else {
				ctx.emit(bytecodeCallMemberInstructionForName(memberName, len(n.Arguments), n))
			}
		} else {
			ctx.emit(bytecodeInstruction{
				op:            bytecodeOpMemberAccess,
				name:          memberName,
				node:          member,
				preferMethods: true,
			})
			ctx.emit(bytecodeInstruction{op: bytecodeOpCall, argCount: len(n.Arguments), node: n})
		}
		return nil
	}
	if ident, ok := n.Callee.(*ast.Identifier); ok && ident != nil {
		if slot, memberName, ok := bytecodeDottedSlotMemberCall(ctx, ident); ok {
			ctx.emit(bytecodeInstruction{op: bytecodeOpLoadSlot, target: slot, name: ident.Name, node: ident})
			ctx.emit(bytecodeInstruction{op: bytecodeOpPrepareFieldCall, name: memberName, node: n})
			for _, arg := range n.Arguments {
				if err := emitExpression(ctx, i, arg); err != nil {
					return err
				}
			}
			ctx.emit(bytecodeCallMemberInstructionForName(memberName, len(n.Arguments), n))
			return nil
		}
		if slot, implicit, found := ctx.lookupAnySlot(ident.Name); found {
			op := bytecodeOpLoadSlot
			if implicit {
				op = bytecodeOpLoadImplicitSlot
			}
			ctx.emit(bytecodeInstruction{op: op, target: slot, name: ident.Name, nameSimple: bytecodeSimpleLookupName(ident.Name), node: ident})
			for _, arg := range n.Arguments {
				if err := emitExpression(ctx, i, arg); err != nil {
					return err
				}
			}
			ctx.emit(bytecodeInstruction{op: bytecodeOpCall, argCount: len(n.Arguments), node: n})
			return nil
		}
		if ctx.selfCallSlot >= 0 && ctx.selfCallName != "" && ident.Name == ctx.selfCallName {
			if instr, ok := bytecodeSelfCallSlotConstInstruction(ctx, n); ok {
				ctx.emit(instr)
				return nil
			}
			for _, arg := range n.Arguments {
				if err := emitExpression(ctx, i, arg); err != nil {
					return err
				}
			}
			ctx.emit(bytecodeInstruction{op: bytecodeOpCallSelf, target: ctx.selfCallSlot, argCount: len(n.Arguments), node: n})
			return nil
		}
		if bytecodeCallNeedsCalleeSnapshot(n) {
			if err := emitExpression(ctx, i, ident); err != nil {
				return err
			}
			for _, arg := range n.Arguments {
				if err := emitExpression(ctx, i, arg); err != nil {
					return err
				}
			}
			ctx.emit(bytecodeInstruction{op: bytecodeOpCall, argCount: len(n.Arguments), node: n})
			return nil
		}
		if instr, ok := bytecodeCallNameSlotArgsInstruction(ctx, ident.Name, n); ok {
			ctx.emit(instr)
			return nil
		}
		for _, arg := range n.Arguments {
			if err := emitExpression(ctx, i, arg); err != nil {
				return err
			}
		}
		ctx.emit(bytecodeInstruction{
			op:         bytecodeOpCallName,
			name:       ident.Name,
			nameSimple: bytecodeSimpleLookupName(ident.Name),
			argCount:   len(n.Arguments),
			node:       n,
		})
		return nil
	}
	return emitBytecodeCallWithCalleeOnStack(ctx, i, n)
}

func emitBytecodeCallWithCalleeOnStack(ctx *bytecodeLoweringContext, i *Interpreter, n *ast.FunctionCall) error {
	if err := emitExpression(ctx, i, n.Callee); err != nil {
		return err
	}
	jumpToNil := -1
	if member, ok := n.Callee.(*ast.MemberAccessExpression); ok && member.Safe {
		ctx.emit(bytecodeInstruction{op: bytecodeOpDup})
		jumpToNil = ctx.emit(bytecodeInstruction{op: bytecodeOpJumpIfNil, target: -1})
	}
	for _, arg := range n.Arguments {
		if err := emitExpression(ctx, i, arg); err != nil {
			return err
		}
	}
	ctx.emit(bytecodeInstruction{op: bytecodeOpCall, argCount: len(n.Arguments), node: n})
	if jumpToNil >= 0 {
		ctx.patchJump(jumpToNil, len(ctx.instructions))
	}
	return nil
}
