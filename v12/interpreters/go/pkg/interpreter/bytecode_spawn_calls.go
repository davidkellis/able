package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
	"fmt"
)

func emitBytecodeSpawnCall(ctx *bytecodeLoweringContext, i *Interpreter, call *ast.FunctionCall) error {
	if plan, found, err := placeholderPlanForExpression(call); found || err != nil {
		if err != nil {
			return err
		}
		ctx.emit(bytecodeInstruction{op: bytecodeOpPlaceholderLambda, node: call, argCount: plan.paramCount})
		ctx.emit(bytecodeInstruction{op: bytecodeOpSpawnValue, node: call})
		return nil
	}
	safeNil := -1
	if member, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		static := false
		if name, ok := member.Member.(*ast.Identifier); ok {
			if instruction, found := bytecodeStaticReceiverInstruction(ctx, member, name.Name, len(call.Arguments)); found {
				ctx.emit(instruction)
				static = true
			}
		}
		if !static {
			if err := emitExpression(ctx, i, member.Object); err != nil {
				return err
			}
		}
		if member.Safe {
			ctx.emit(bytecodeInstruction{op: bytecodeOpDup})
			safeNil = ctx.emit(bytecodeInstruction{op: bytecodeOpJumpIfNil, target: -1})
		}
	} else if err := emitExpression(ctx, i, call.Callee); err != nil {
		return err
	}
	ctx.emit(bytecodeInstruction{op: bytecodeOpPrepareSpawnCall, node: call})
	for _, argument := range call.Arguments {
		if err := emitSpawnArgument(ctx, i, argument); err != nil {
			return err
		}
	}
	ctx.emit(bytecodeInstruction{op: bytecodeOpSpawnPreparedCall, node: call, argCount: len(call.Arguments)})
	if safeNil >= 0 {
		end := ctx.emit(bytecodeInstruction{op: bytecodeOpJump, target: -1})
		ctx.patchJump(safeNil, len(ctx.instructions))
		ctx.emit(bytecodeInstruction{op: bytecodeOpPop})
		ctx.emit(bytecodeInstruction{op: bytecodeOpConst, value: runtime.NilValue{}})
		ctx.emit(bytecodeInstruction{op: bytecodeOpSpawnValue, node: call})
		ctx.patchJump(end, len(ctx.instructions))
	}
	return nil
}

func (vm *bytecodeVM) execPrepareSpawnCall(instruction bytecodeInstruction) error {
	call, ok := instruction.node.(*ast.FunctionCall)
	if !ok || call == nil || vm.stackDepth() == 0 {
		return fmt.Errorf("bytecode spawn preparation requires a call operand")
	}
	target, err := vm.interp.prepareSpawnTarget(call, vm.stackValue(vm.stackDepth()-1), vm.env)
	if err != nil {
		return vm.spawnCallPreparationError(err, call)
	}
	vm.replaceTop1Unchecked(target)
	vm.ip++
	return nil
}

func (vm *bytecodeVM) execSpawnPreparedCall(instruction bytecodeInstruction) error {
	base := vm.stackDepth() - instruction.argCount - 1
	if base < 0 {
		return fmt.Errorf("bytecode spawn argument stack underflow")
	}
	target, ok := vm.stackValue(base).(*preparedSpawnTarget)
	if !ok || target == nil {
		return fmt.Errorf("bytecode spawn target was not prepared")
	}
	if target.invocation == nil {
		args := make([]runtime.Value, instruction.argCount)
		for index := range args {
			args[index] = capturedSpawnValue(vm.stackValue(base + index + 1))
		}
		var err error
		target.invocation, err = vm.interp.normalizeSpawnInvocation(target.callee, args, vm.env, target.call)
		if err != nil {
			return vm.spawnCallPreparationError(err, target.call)
		}
	}
	if err := vm.interp.finishSpawnPreparation(target.invocation, vm.env); err != nil {
		return vm.spawnCallPreparationError(err, target.call)
	}
	vm.markAllBytecodeArrayOwnershipEscaped(bytecodeArrayOwnershipEscapeFuture)
	future := vm.interp.runPreparedSpawn(target, vm.env)
	vm.truncateStack(base)
	vm.appendStackValue(future)
	vm.ip++
	return nil
}

func (vm *bytecodeVM) spawnCallPreparationError(err error, call *ast.FunctionCall) error {
	err = vm.interp.wrapStandardRuntimeError(err)
	return vm.interp.attachRuntimeContext(err, call, vm.interp.stateFromEnv(vm.env))
}

func (vm *bytecodeVM) execSpawnValue(instruction bytecodeInstruction) error {
	value, err := vm.pop()
	if err != nil {
		return err
	}
	vm.markAllBytecodeArrayOwnershipEscaped(bytecodeArrayOwnershipEscapeFuture)
	future := vm.interp.runPreparedSpawn(&preparedSpawnTarget{immediate: capturedSpawnValue(value)}, vm.env)
	vm.appendStackValue(future)
	vm.ip++
	return nil
}
