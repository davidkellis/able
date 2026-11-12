package interpreter

import (
	"errors"
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (vm *bytecodeVM) runResumable(program *bytecodeProgram, resume bool) (result runtime.Value, err error) {
	if vm == nil || vm.interp == nil {
		return nil, fmt.Errorf("bytecode vm missing interpreter")
	}
	if program == nil {
		return nil, fmt.Errorf("bytecode program is nil")
	}
	if vm.env == nil {
		return nil, fmt.Errorf("bytecode vm missing environment")
	}
	var serialSync *SerialExecutor
	if serial, ok := vm.interp.executor.(*SerialExecutor); ok {
		var payload *asyncContextPayload
		if vm.env != nil {
			payload = payloadFromState(vm.runtimeData())
		}
		if payload == nil && serial.beginSynchronousSectionIfNeeded() {
			serialSync = serial
		}
	}
	if serialSync != nil {
		defer serialSync.endSynchronousSection()
	}
	program = vm.prepareRunProgram(program, resume)
	defer vm.finishRunResumable(&err)
	defer vm.finishBytecodeInstructionDiagnostics()
	instructions := program.instructions
	validatedIntConsts := vm.validatedIntegerConstSlots(program)
	slotConstIntImmTable := vm.slotConstImmediateTable(program)
	statsEnabled := vm.interp != nil && vm.interp.bytecodeStatsEnabled
	for vm.ip < len(instructions) {
		if !resume && !statsEnabled && vm.ip == 0 && program.i32RecurrenceKernel != nil {
			if handled, result, err := vm.tryExecI32RecurrenceProgram(&program, &instructions, &validatedIntConsts, &slotConstIntImmTable, resume); handled {
				if result != nil || err != nil {
					return result, err
				}
				continue
			}
		}
		instr := &instructions[vm.ip]
		if statsEnabled {
			vm.beginBytecodeInstructionDiagnostics(instr.op, vm.ip, instr)
			vm.interp.recordBytecodeOp(instr.op)
			vm.interp.recordBytecodeProgramInstruction(program, vm.ip, instr)
			vm.recordProvenIntegerLoadShape(program, vm.ip, instr)
		}
		switch instr.op {
		case bytecodeOpConst:
			value := instr.value
			if intVal, ok := value.(runtime.IntegerValue); ok {
				needsValidation := vm.ip < 0 || vm.ip >= len(validatedIntConsts) || !validatedIntConsts[vm.ip]
				if needsValidation {
					info, err := getIntegerInfo(intVal.TypeSuffix)
					if err != nil {
						if instr.node != nil {
							err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
						}
						return nil, err
					}
					if err := ensureFitsInteger(info, intVal.BigInt()); err != nil {
						err = vm.interp.wrapStandardRuntimeError(err)
						if instr.node != nil {
							err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
						}
						return nil, err
					}
					if vm.ip >= 0 && vm.ip < len(validatedIntConsts) {
						validatedIntConsts[vm.ip] = true
					}
				}
			}
			vm.appendStackValue(value)
			vm.ip++
		case bytecodeOpConstI32:
			if err := vm.execConstI32(instr); err != nil {
				return nil, err
			}
		case bytecodeOpLoadName:
			if statsEnabled {
				vm.interp.recordBytecodeLoadNameLookupForName(instr.name)
			}
			var (
				val runtime.Value
				err error
			)
			if instr.nameSimple {
				val, err = vm.resolveCachedIdentifierName(program, vm.ip, instr.name)
			} else {
				val, err = vm.resolveCachedName(program, vm.ip, instr.name)
			}
			if err != nil {
				if instr.node != nil {
					err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
				}
				return nil, err
			}
			vm.appendStackValue(val)
			vm.ip++
		case bytecodeOpLoadStaticReceiver:
			if err := vm.execLoadStaticReceiver(*instr, program); err != nil {
				return nil, err
			}
		case bytecodeOpDeclareName:
			{
				val, err := vm.pop()
				if err != nil {
					return nil, err
				}
				if vm.env.HasInCurrentScope(instr.name) {
					err := fmt.Errorf(":= requires at least one new binding")
					if instr.node != nil {
						err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
					}
					return nil, err
				}
				stored := vm.environmentValue(val)
				vm.markBytecodeArrayOwnershipValueEscaped(stored, bytecodeArrayOwnershipEscapeEnvironment)
				vm.env.Define(instr.name, stored)
				if vm.interp.currentPackage != "" && vm.env.Parent() == vm.interp.global {
					vm.interp.registerSymbol(instr.name, stored)
				}
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpAssignName:
			{
				val, err := vm.pop()
				if err != nil {
					return nil, err
				}
				val, err = vm.interp.convertBindingAssignment(instr.name, val, vm.env)
				if err != nil {
					if message, mismatch := asPatternMismatch(err); mismatch {
						vm.appendStackValue(runtime.ErrorValue{Message: message})
						vm.ip++
						continue
					}
					return nil, vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
				}
				stored := vm.environmentValue(val)
				vm.markBytecodeArrayOwnershipValueEscaped(stored, bytecodeArrayOwnershipEscapeEnvironment)
				if !vm.env.AssignExisting(instr.name, stored) {
					vm.env.Define(instr.name, stored)
					if vm.interp.currentPackage != "" && vm.env.Parent() == vm.interp.global {
						vm.interp.registerSymbol(instr.name, stored)
					}
				}
				vm.interp.publishDynamicAssignment(vm.env, instr.name, stored)
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpAssignPattern:
			if err := vm.execAssignPattern(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpAssignNameCompound:
			if err := vm.execAssignNameCompound(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpDup:
			if err := vm.execDup(); err != nil {
				return nil, err
			}
		case bytecodeOpValueForTruth:
			if err := vm.execValueForTruth(instr); err != nil {
				return nil, err
			}
		case bytecodeOpPop:
			if err := vm.execPop(); err != nil {
				return nil, err
			}
		case bytecodeOpBinary,
			bytecodeOpBinaryIntAdd,
			bytecodeOpBinaryIntSub,
			bytecodeOpBinaryIntLessEqual,
			bytecodeOpBinaryIntDivCast,
			bytecodeOpBinaryCastSlotFloatConstDiv,
			bytecodeOpBinaryFloatMulSlotConst,
			bytecodeOpBinaryIntAddSlotConst,
			bytecodeOpBinaryIntSubSlotConst,
			bytecodeOpBinaryIntMulSlotConst,
			bytecodeOpBinaryIntModSlotConst,
			bytecodeOpBinaryIntLessEqualSlotConst,
			bytecodeOpBinaryIntCompareSlotConst:
			{
				handled, err := vm.execBinary(instr, slotConstIntImmTable)
				if err != nil {
					return nil, err
				}
				if handled {
					continue
				}
			}
		case bytecodeOpBinaryI32Add, bytecodeOpBinaryI32Sub:
			handled, err := vm.execBinaryI32Opcode(instr)
			if err != nil {
				return nil, err
			}
			if handled {
				continue
			}
		case bytecodeOpUnboxI32:
			if err := vm.execUnboxI32(instr); err != nil {
				if vm.interp != nil {
					err = vm.interp.wrapStandardRuntimeError(err)
				}
				if instr != nil && instr.node != nil && vm.interp != nil {
					err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
				}
				return nil, err
			}
		case bytecodeOpBoxI32:
			if err := vm.execBoxI32(); err != nil {
				return nil, err
			}
		case bytecodeOpUnary:
			{
				operand, err := vm.pop()
				if err != nil {
					return nil, err
				}
				if instr.operator == "" {
					return nil, fmt.Errorf("bytecode unary missing operator")
				}
				if instr.operator == "!" {
					operand, err = vm.interp.valueForTruth(operand, vm.env)
				}
				var result runtime.Value
				if err == nil {
					result, err = vm.interp.applyUnaryOperator(instr.operator, operand)
				}
				if err != nil {
					err = vm.interp.wrapStandardRuntimeError(err)
					if instr.node != nil {
						err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
						if vm.handleLoopSignal(err) {
							continue
						}
					}
					return nil, err
				}
				if result == nil {
					result = runtime.NilValue{}
				}
				vm.appendStackValue(result)
				vm.ip++
			}
		case bytecodeOpRange:
			{
				endVal, err := vm.pop()
				if err != nil {
					return nil, err
				}
				startVal, err := vm.pop()
				if err != nil {
					return nil, err
				}
				rangeExpr, ok := instr.node.(*ast.RangeExpression)
				if !ok || rangeExpr == nil {
					return nil, fmt.Errorf("bytecode range expects node")
				}
				result, err := vm.interp.evaluateRangeValues(startVal, endVal, rangeExpr.Inclusive, vm.env)
				if err != nil {
					err = vm.interp.wrapStandardRuntimeError(err)
					err = vm.interp.attachRuntimeContext(err, rangeExpr, vm.interp.stateFromEnv(vm.env))
					if vm.handleLoopSignal(err) {
						continue
					}
					return nil, err
				}
				if result == nil {
					result = runtime.NilValue{}
				}
				vm.appendStackValue(result)
				vm.ip++
			}
		case bytecodeOpConvertAssignment:
			if err := vm.execConvertAssignment(instr); err != nil {
				return nil, err
			}
		case bytecodeOpCast:
			if err := vm.execCastOpcode(instr); err != nil {
				return nil, err
			}
		case bytecodeOpStringInterpolation:
			{
				if err := vm.execStringInterpolation(instr); err != nil {
					if instr.node != nil {
						err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
						if vm.handleLoopSignal(err) {
							continue
						}
					}
					return nil, err
				}
			}
		case bytecodeOpGenericLiteral:
			value, err := vm.interp.genericLiteralInstructionValue(instr.node, vm.env)
			if err != nil {
				if instr.node != nil {
					err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
				}
				return nil, err
			}
			vm.appendStackValue(value)
			vm.ip++
		case bytecodeOpUnwrap:
			val, err := vm.pop()
			if err != nil {
				return nil, err
			}
			val, err = vm.interp.unwrapOrRaise(val, vm.env)
			if err != nil {
				return nil, vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
			}
			vm.appendStackValue(val)
			vm.ip++
		case bytecodeOpPropagation:
			handled, err := vm.execPropagation(&program, &instructions, &validatedIntConsts, &slotConstIntImmTable, instr)
			if err != nil {
				return nil, err
			}
			if handled {
				continue
			}
		case bytecodeOpOrElse, bytecodeOpRescue, bytecodeOpEnsureEnd, bytecodeOpMatch, bytecodeOpBreakpoint:
			{
				handled, err := vm.execScopedOutcome(&program, &instructions, &validatedIntConsts, &slotConstIntImmTable, instr)
				if err != nil {
					return nil, err
				}
				if handled {
					continue
				}
			}
		case bytecodeOpSpawn:
			if err := vm.execSpawn(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpPrepareSpawnCall:
			if err := vm.execPrepareSpawnCall(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpSpawnPreparedCall:
			if err := vm.execSpawnPreparedCall(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpSpawnValue:
			if err := vm.execSpawnValue(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpAwait:
			{
				awaitExpr, ok := instr.node.(*ast.AwaitExpression)
				if !ok || awaitExpr == nil {
					return nil, fmt.Errorf("bytecode await expects node")
				}
				iterable, err := vm.pop()
				if err != nil {
					return nil, err
				}
				val, err := vm.runAwaitExpression(awaitExpr, iterable)
				if err != nil {
					if errors.Is(err, errSerialYield) {
						vm.appendStackValue(iterable)
						return nil, err
					}
					if vm.handleLoopSignal(err) {
						continue
					}
					return nil, err
				}
				if val == nil {
					val = runtime.NilValue{}
				}
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpImplicitMember:
			{
				implicitExpr, ok := instr.node.(*ast.ImplicitMemberExpression)
				if !ok || implicitExpr == nil {
					return nil, fmt.Errorf("bytecode implicit member expects node")
				}
				if implicitExpr.Member == nil {
					return nil, fmt.Errorf("Implicit member requires identifier")
				}
				state := vm.interp.stateFromEnv(vm.env)
				receiver, ok := state.currentImplicitReceiver()
				if !ok {
					return nil, fmt.Errorf("Implicit member '#%s' requires enclosing function with a first parameter", implicitExpr.Member.Name)
				}
				val, err := vm.interp.memberAccessOnValue(receiver, implicitExpr.Member, vm.env)
				if err != nil {
					return nil, err
				}
				if val == nil {
					val = runtime.NilValue{}
				}
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpImplicitMemberSet:
			if err := vm.execImplicitMemberSet(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpIteratorLiteral:
			{
				iterExpr, ok := instr.node.(*ast.IteratorLiteral)
				if !ok || iterExpr == nil {
					return nil, fmt.Errorf("bytecode iterator literal expects node")
				}
				val, err := vm.runIteratorLiteral(iterExpr, instr.program)
				if err != nil {
					return nil, err
				}
				if val == nil {
					val = runtime.NilValue{}
				}
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpPlaceholderLambda:
			if err := vm.execPlaceholderLambda(instr); err != nil {
				return nil, err
			}
		case bytecodeOpPlaceholderValue:
			if err := vm.execPlaceholderValue(instr); err != nil {
				return nil, err
			}
		case bytecodeOpMakeFunction:
			{
				vm.markAllBytecodeArrayOwnershipEscaped(bytecodeArrayOwnershipEscapeClosure)
				fn := &runtime.FunctionValue{Declaration: instr.node, Closure: vm.env}
				if lambda, ok := instr.node.(*ast.LambdaExpression); ok && lambda != nil && lambda.Body != nil {
					program, err := vm.interp.lowerLambdaExpressionBytecodeWithEnv(lambda, vm.env)
					if err != nil {
						return nil, err
					}
					setFunctionBytecodeProgram(fn, program)
				}
				vm.appendStackValue(fn)
				vm.ip++
			}
		case bytecodeOpDefineFunction:
			{
				def, ok := instr.node.(*ast.FunctionDefinition)
				if !ok || def == nil {
					return nil, fmt.Errorf("bytecode define expects function definition")
				}
				val, err := vm.interp.evaluateFunctionDefinition(def, vm.env)
				if err != nil {
					err = vm.interp.attachRuntimeContext(err, def, vm.interp.stateFromEnv(vm.env))
					return nil, err
				}
				if val == nil {
					val = runtime.NilValue{}
				}
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpDefineStruct:
			{
				def, ok := instr.node.(*ast.StructDefinition)
				if !ok || def == nil {
					return nil, fmt.Errorf("bytecode define expects struct definition")
				}
				val, err := vm.interp.evaluateStructDefinition(def, vm.env)
				if err != nil {
					err = vm.interp.attachRuntimeContext(err, def, vm.interp.stateFromEnv(vm.env))
					return nil, err
				}
				if val == nil {
					val = runtime.NilValue{}
				}
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpDefineUnion:
			if err := vm.execDefineUnion(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpDefineTypeAlias:
			if err := vm.execDefineTypeAlias(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpDefineMethods:
			if err := vm.execDefineMethods(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpDefineInterface:
			if err := vm.execDefineInterface(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpDefineImplementation:
			if err := vm.execDefineImplementation(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpDefineExtern:
			if err := vm.execDefineExtern(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpImport:
			if err := vm.execImport(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpDynImport:
			if err := vm.execDynImport(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpStructLiteral:
			if err := vm.execStructLiteral(instr); err != nil {
				return nil, err
			}
		case bytecodeOpStructLiteralNamedFast:
			if err := vm.execStructLiteralNamedFast(instr, program); err != nil {
				return nil, err
			}
		case bytecodeOpMapLiteral:
			{
				lit, ok := instr.node.(*ast.MapLiteral)
				if !ok || lit == nil {
					return nil, fmt.Errorf("bytecode map literal expects node")
				}
				val, err := vm.interp.evaluateMapLiteral(lit, vm.env)
				if err != nil {
					return nil, err
				}
				if val == nil {
					val = runtime.NilValue{}
				}
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpArrayLiteral:
			{
				if err := vm.execArrayLiteral(instr); err != nil {
					if instr.node != nil {
						err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
						if vm.handleLoopSignal(err) {
							continue
						}
					}
					return nil, err
				}
			}
		case bytecodeOpIterInit:
			{
				iterable, err := vm.pop()
				if err != nil {
					return nil, err
				}
				if err := vm.pushForIterator(iterable); err != nil {
					return nil, err
				}
				vm.ip++
			}
		case bytecodeOpIterNext:
			{
				val, done, err := vm.nextForIterator()
				if err != nil {
					return nil, err
				}
				vm.appendStackPair(val, runtime.BoolValue{Val: done})
				vm.ip++
			}
		case bytecodeOpIterClose:
			{
				if err := vm.closeForIterator(); err != nil {
					return nil, err
				}
				vm.ip++
			}
		case bytecodeOpBindPattern:
			if handled, err := vm.execBindPattern(*instr); err != nil {
				return nil, err
			} else if handled {
				continue
			}
		case bytecodeOpYield:
			{
				val, err := vm.pop()
				if err != nil {
					return nil, err
				}
				if val == nil {
					val = runtime.NilValue{}
				}
				gen := vm.interp.currentGenerator()
				if gen == nil {
					return nil, fmt.Errorf("yield may only appear inside iterator literal")
				}
				if err := gen.emit(val); err != nil {
					return nil, err
				}
				vm.appendStackValue(runtime.VoidValue{})
				vm.ip++
			}
		case bytecodeOpIndexGet:
			if err := vm.execIndexGet(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpArrayIndexGetSlot:
			if err := vm.execArrayIndexGetSlot(instr); err != nil {
				return nil, err
			}
		case bytecodeOpArrayIndexSetSlot, bytecodeOpArrayIndexSwapSlot:
			if err := vm.execArrayIndexSlotMutation(instr); err != nil {
				return nil, err
			}
		case bytecodeOpIndexSet:
			if err := vm.execIndexSet(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpArrayReadSlot:
			newProg, err := vm.execArrayReadSlot(instr, program)
			if err != nil {
				return nil, err
			}
			if newProg != nil {
				vm.switchRunProgram(&program, &instructions, &validatedIntConsts, &slotConstIntImmTable, newProg)
				continue
			}
		case bytecodeOpArrayReadSlotI32:
			if err := vm.execArrayReadSlotI32(instr, program); err != nil {
				if vm.interp != nil {
					err = vm.interp.wrapStandardRuntimeError(err)
				}
				if instr != nil && instr.node != nil && vm.interp != nil {
					err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
				}
				return nil, err
			}
		case bytecodeOpArraySlotSwapSlot:
			if err := vm.execArraySlotSwapSlot(instr, program); err != nil {
				return nil, err
			}
		case bytecodeOpForLoop:
			{
				loop, ok := instr.node.(*ast.ForLoop)
				if !ok || loop == nil {
					return nil, fmt.Errorf("bytecode for loop expects node")
				}
				val, err := vm.interp.evaluateForLoop(loop, vm.env)
				if err != nil {
					return nil, err
				}
				if val == nil {
					val = runtime.NilValue{}
				}
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpCall, bytecodeOpCallName, bytecodeOpCallMember, bytecodeOpCallGenericUnionMember, bytecodeOpCallStaticMember, bytecodeOpCallMemberArrayGet, bytecodeOpCallMemberNext, bytecodeOpCallMemberArrayNew, bytecodeOpCallMemberArraySlot, bytecodeOpCallSelf, bytecodeOpCallSelfIntSubSlotConst:
			newProg, err := vm.execCallOpcode(instr, slotConstIntImmTable, program)
			if statsEnabled {
				vm.finishBytecodeCallOperandRegion(newProg, err)
			}
			if err != nil {
				return nil, err
			}
			if newProg != nil {
				vm.switchRunProgram(&program, &instructions, &validatedIntConsts, &slotConstIntImmTable, newProg)
				continue
			}
		case bytecodeOpTryArrayPushF64AffineProduct:
			if err := vm.execTryArrayPushF64AffineProduct(program, instr); err != nil {
				return nil, err
			}
		case bytecodeOpTryArrayPushF64NestedGet:
			if err := vm.execTryArrayPushF64NestedGet(program, instr); err != nil {
				return nil, err
			}
		case bytecodeOpTryFloatUpdatePair:
			if err := vm.execTryFloatUpdatePair(program, instr); err != nil {
				return nil, err
			}
		case bytecodeOpPrepareFieldCall:
			if err := vm.execPrepareFieldCall(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpMemberAccess:
			if err := vm.execMemberAccess(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpMemberSet:
			if err := vm.execMemberSet(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpRaise:
			if err := vm.execRaise(instr); err != nil {
				if vm.handleLoopSignal(err) {
					continue
				}
				return nil, err
			}
		case bytecodeOpEnsure:
			if err := vm.execEnsureStart(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpRethrow:
			{
				rethrowStmt, ok := instr.node.(*ast.RethrowStatement)
				if !ok || rethrowStmt == nil {
					return nil, fmt.Errorf("bytecode rethrow expects node")
				}
				val, err := vm.interp.evaluateRethrowStatement(rethrowStmt, vm.env)
				if err != nil {
					err = vm.interp.attachRuntimeContext(err, rethrowStmt, vm.interp.stateFromEnv(vm.env))
					if vm.handleLoopSignal(err) {
						continue
					}
					return nil, err
				}
				if val == nil {
					val = runtime.NilValue{}
				}
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpPipe:
			{
				rhs, ok := instr.node.(ast.Expression)
				if !ok || rhs == nil {
					return nil, fmt.Errorf("bytecode pipe expects expression node")
				}
				subject, err := vm.pop()
				if err != nil {
					return nil, err
				}
				val, err := vm.interp.evaluatePipeExpression(subject, rhs, vm.env)
				if err != nil {
					if vm.handleLoopSignal(err) {
						continue
					}
					return nil, err
				}
				if val == nil {
					val = runtime.NilValue{}
				}
				vm.appendStackValue(val)
				vm.ip++
			}
		case bytecodeOpBreakLabel:
			{
				if instr.name == "" {
					return nil, fmt.Errorf("bytecode break label missing")
				}
				val, err := vm.pop()
				if err != nil {
					return nil, err
				}
				state := vm.interp.stateFromEnv(vm.env)
				if !state.hasBreakpoint(instr.name) {
					err := fmt.Errorf("Unknown break label '%s'", instr.name)
					if instr.node != nil {
						err = vm.interp.attachRuntimeContext(err, instr.node, state)
					}
					return nil, err
				}
				return nil, breakSignal{label: instr.name, value: val}
			}
		case bytecodeOpBreakSignal:
			{
				val, err := vm.pop()
				if err != nil {
					return nil, err
				}
				return nil, breakSignal{value: val}
			}
		case bytecodeOpContinueSignal:
			return nil, continueSignal{}
		case bytecodeOpJump:
			vm.ip = instr.target
		case bytecodeOpJumpIfFalse:
			if err := vm.execJumpIfFalse(instr); err != nil {
				return nil, err
			}
		case bytecodeOpJumpIfBinaryCompareFalse:
			if handled, err := vm.execJumpIfBinaryCompareFalseOpcode(instr, slotConstIntImmTable); err != nil {
				return nil, err
			} else if handled {
				continue
			}
		case bytecodeOpJumpIfBoolSlotFalse:
			if err := vm.execJumpIfBoolSlotFalse(instr); err != nil {
				return nil, err
			}
		case bytecodeOpJumpIfIntLessEqualSlotConstFalse, bytecodeOpJumpIfIntCompareSlotConstFalse, bytecodeOpJumpIfArrayReadSlotCompareSlotFalse, bytecodeOpJumpIfArrayIndexSlotCompareSlotFalse, bytecodeOpJumpIfFloatMulAddMulCompareConstFalse, bytecodeOpJumpIfFloatAddCompareConstFalse, bytecodeOpJumpIfIntCompareSlotFalse:
			if err := vm.execJumpOpcode(instr, slotConstIntImmTable, program); err != nil {
				if handled, err := vm.handleBytecodeJumpRuntimeError(err, instr.node); handled {
					continue
				} else if err != nil {
					return nil, err
				}
			}
		case bytecodeOpReturnIfIntLessEqualSlotConst, bytecodeOpReturnConstIfIntLessEqualSlotConst:
			{
				var val runtime.Value
				var returned bool
				var err error
				if instr.op == bytecodeOpReturnConstIfIntLessEqualSlotConst {
					val, returned, err = vm.execReturnConstIfIntLessEqualSlotConst(instr, slotConstIntImmTable)
				} else {
					val, returned, err = vm.execReturnIfIntLessEqualSlotConst(instr, slotConstIntImmTable)
				}
				if err != nil {
					err = vm.interp.wrapStandardRuntimeError(err)
					if instr.node != nil {
						err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
						if vm.handleLoopSignal(err) {
							continue
						}
					}
					return nil, err
				}
				if !returned {
					continue
				}
				if vm.tryFinishMinimalSelfFastReturnNoCoerce(program, instr, val, bytecodeSimpleTypeCheckUnknown) {
					continue
				}
				if vm.hasCallFrames() {
					if err := vm.finishInlineReturn(&program, &instructions, &validatedIntConsts, &slotConstIntImmTable, instr, val, bytecodeSimpleTypeCheckUnknown); err != nil {
						return nil, err
					}
					continue
				}
				val, err = vm.coerceProgramReturnValue(program, instr, val, bytecodeSimpleTypeCheckUnknown, program.returnGenericNames)
				if err != nil {
					return nil, err
				}
				if instr.node != nil {
					return nil, returnSignal{value: val, node: instr.node}
				}
				return val, nil
			}
		case bytecodeOpJumpIfNil:
			{
				cond, err := vm.pop()
				if err != nil {
					return nil, err
				}
				if isNilRuntimeValue(cond) {
					vm.ip = instr.target
					break
				}
				vm.ip++
			}
		case bytecodeOpJumpIfNotNil:
			if err := vm.execJumpIfNotNil(instr); err != nil {
				return nil, err
			}
		case bytecodeOpJumpIfNotTypedPattern:
			if err := vm.execJumpIfNotTypedPattern(instr); err != nil {
				if instr.node != nil {
					err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
					if vm.handleLoopSignal(err) {
						continue
					}
				}
				return nil, err
			}
		case bytecodeOpMatchNoClause:
			err := fmt.Errorf("Non-exhaustive match")
			if instr.node != nil {
				err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
				if vm.handleLoopSignal(err) {
					continue
				}
			}
			return nil, err
		case bytecodeOpLoopEnter:
			if handled, err := vm.execLoopEnterOpcode(&program, &instructions, &validatedIntConsts, &slotConstIntImmTable, instr); err != nil {
				return nil, err
			} else if handled {
				continue
			}
		case bytecodeOpLoopExit:
			{
				if err := vm.popLoopFrame(); err != nil {
					return nil, err
				}
				vm.ip++
			}
		case bytecodeOpEnterScope:
			if instr.argCount > 0 && (program.frameLayout == nil || program.frameLayout.needsEnvScopes) {
				if err := vm.enterRuntimeScope(instr.transientScope); err != nil {
					return nil, err
				}
			}
			vm.ip++
		case bytecodeOpExitScope:
			if instr.argCount > 0 && (program.frameLayout == nil || program.frameLayout.needsEnvScopes) {
				if err := vm.exitRuntimeScopes(instr.argCount); err != nil {
					return nil, err
				}
			}
			vm.ip++
		case bytecodeOpReturnBinary, bytecodeOpReturnBinaryIntAdd, bytecodeOpReturnBinaryIntAddI32:
			{
				var val runtime.Value
				var knownReturnSimple bytecodeSimpleTypeCheck
				var err error
				if instr.op == bytecodeOpReturnBinary {
					val, knownReturnSimple, err = vm.execReturnBinary(instr)
				} else {
					val, knownReturnSimple, err = vm.execReturnBinaryIntAdd(instr)
				}
				if err != nil {
					err = vm.interp.wrapStandardRuntimeError(err)
					if instr.node != nil {
						err = vm.interp.attachRuntimeContext(err, instr.node, vm.interp.stateFromEnv(vm.env))
						if vm.handleLoopSignal(err) {
							continue
						}
					}
					return nil, err
				}
				if vm.tryFinishMinimalSelfFastReturnNoCoerce(program, instr, val, knownReturnSimple) {
					continue
				}
				if vm.hasCallFrames() {
					if err := vm.finishInlineReturn(&program, &instructions, &validatedIntConsts, &slotConstIntImmTable, instr, val, knownReturnSimple); err != nil {
						return nil, err
					}
					continue
				}
				val, err = vm.coerceProgramReturnValue(program, instr, val, knownReturnSimple, program.returnGenericNames)
				if err != nil {
					return nil, err
				}
				return val, nil
			}
		case bytecodeOpLoadSlot, bytecodeOpLoadImplicitSlot, bytecodeOpLoadSlotI32, bytecodeOpLoadSlotStructField:
			if err := vm.execLoadSlotOpcode(instr); err != nil {
				return nil, err
			}
		case bytecodeOpStoreSlot, bytecodeOpStoreSlotNew, bytecodeOpStoreImplicitSlot, bytecodeOpStoreSlotI32, bytecodeOpStoreSlotCastSlotFloatConstDiv, bytecodeOpStoreSlotFloatAffine, bytecodeOpStoreSlotFloatRegion, bytecodeOpStoreSlotFloatBinary, bytecodeOpStoreSlotFloatAddSub, bytecodeOpStoreSlotFloatAddMul, bytecodeOpStoreSlotFloatAddMulSlot, bytecodeOpStoreSlotFloatAddMulArrayGet:
			if handled, err := vm.execStoreSlotOpcode(instr, &program, &instructions, &validatedIntConsts, &slotConstIntImmTable); err != nil {
				return nil, err
			} else if handled {
				continue
			}
		case bytecodeOpCompoundAssignSlotI32:
			if err := vm.execCompoundAssignSlotI32(instr); err != nil {
				return nil, err
			}
		case bytecodeOpStoreSlotBinaryIntSlotConst:
			if err := vm.execStoreSlotBinaryIntSlotConst(instr, slotConstIntImmTable); err != nil {
				return nil, err
			}
		case bytecodeOpStoreSlotIntMulConstAdd, bytecodeOpStoreSlotIntMulConstAddFromSlot:
			if err := vm.execStoreSlotIntMulConstAdd(instr); err != nil {
				return nil, err
			}
		case bytecodeOpStoreSlotIntMulConstModConst:
			if err := vm.execStoreSlotIntMulConstModConst(instr); err != nil {
				return nil, err
			}
		case bytecodeOpCompoundAssignSlot:
			if err := vm.execCompoundAssignSlot(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpCompoundAssignImplicitSlot:
			if err := vm.execCompoundAssignImplicitSlot(*instr); err != nil {
				return nil, err
			}
		case bytecodeOpReturn:
			if vm.stackDepth() == 0 {
				return nil, fmt.Errorf("bytecode stack underflow")
			}
			valIdx := vm.stackDepth() - 1
			val := vm.stackValue(valIdx)
			vm.truncateStack(valIdx)
			if vm.hasCallFrames() {
				if err := vm.finishInlineReturn(&program, &instructions, &validatedIntConsts, &slotConstIntImmTable, instr, val, bytecodeSimpleTypeCheckUnknown); err != nil {
					return nil, err
				}
				continue
			}
			val, err := vm.coerceProgramReturnValue(program, instr, val, bytecodeSimpleTypeCheckUnknown, program.returnGenericNames)
			if err != nil {
				return nil, err
			}
			if instr.node != nil {
				return nil, returnSignal{value: val, node: instr.node}
			}
			return val, nil
		default:
			return nil, fmt.Errorf("bytecode opcode %d not implemented", instr.op)
		}
	}
	return runtime.NilValue{}, err
}
