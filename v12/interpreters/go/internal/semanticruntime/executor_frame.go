package semanticruntime

import (
	"errors"
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) callFunction(function uint32, arguments []executionValue) (executionValue, error) {
	if int(function) >= len(executor.functions) || executor.functions[function] == nil {
		return executionValue{}, fmt.Errorf("semanticruntime: function %d is not executable", function)
	}
	code := executor.functions[function]
	expected := int(code.image.Functions[0].ParameterCount)
	if len(arguments) != expected {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: function %s expects %d arguments, got %d",
			executor.symbol(executor.program.Functions[function].QualifiedName),
			expected, len(arguments),
		)
	}
	executor.stats.FunctionCalls++
	result, err := executor.runCode(code, arguments, nil)
	if err != nil {
		return executionValue{}, fmt.Errorf(
			"%s: %w",
			executor.symbol(executor.program.Functions[function].QualifiedName),
			err,
		)
	}
	if result.tag() == 0 {
		return executionValue{}, fmt.Errorf(
			"%s returned an uninitialized semantic value",
			executor.symbol(executor.program.Functions[function].QualifiedName),
		)
	}
	return result, nil
}

func (executor *Executor) runCode(
	code *executableCode,
	arguments []executionValue,
	captures []semanticabi.ObjectID,
) (result executionValue, err error) {
	frame := executor.acquireFrame(code)
	copy(frame.registers, arguments)
	copy(frame.captures, captures)
	executor.frames = append(executor.frames, frame)
	defer func() {
		executor.frames = executor.frames[:len(executor.frames)-1]
		executor.releaseFrame(frame)
	}()
	return executor.runFrame(frame, 0, -1)
}

func (executor *Executor) runFrame(
	frame *executionFrame,
	block uint32,
	resumePC int,
) (result executionValue, err error) {
	code := frame.code
	for {
		if int(block) >= len(code.blockStart) {
			return result, fmt.Errorf("semanticruntime: block %d is outside function", block)
		}
		start, end := code.blockStart[block], code.blockEnd[block]
		if resumePC >= 0 {
			if resumePC < start || resumePC >= end {
				return result, fmt.Errorf(
					"semanticruntime: resume pc %d is outside block %d",
					resumePC, block,
				)
			}
			start = resumePC
			resumePC = -1
		}
		jumped := false
		for pc := start; pc < end; pc++ {
			// The instruction record is 256 bytes; copy-by-value is dispatch
			// fetch cost, not a register ABI. The compiled image is frozen.
			instruction := &code.instructions[pc]
			executor.stats.Instructions++
			operands := instruction.operands
			switch instruction.opcode {
			case semanticabi.OpLoadConst:
				constant := operands[1]
				value := executionValue{}
				if len(code.preparedConstants) != 0 {
					value = code.preparedConstants[constant]
				}
				if value.cell.Tag == 0 {
					var loadErr error
					value, loadErr = executor.loadConstant(code.image.Constants[constant])
					if loadErr != nil {
						return result, loadErr
					}
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpLoadGlobal:
				value, loadErr := executor.loadGlobal(
					instruction.name,
					instruction.packageName,
				)
				if loadErr != nil {
					return result, loadErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpMoveValue:
				if storeErr := frame.store(
					executor,
					operands[0],
					frame.registers[operands[1]],
				); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpInterfaceUpcast:
				value, upcastErr := executor.interfaceUpcast(
					frame.registers[operands[2]],
					instruction.upcast,
				)
				if upcastErr != nil {
					return result, upcastErr
				}
				if storeErr := frame.store(
					executor,
					operands[0],
					value,
				); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpUnaryValue:
				value, unaryErr := executor.unaryPredecoded(
					instruction.name,
					primitiveResultAux{
						aux: instruction.resultAux, known: instruction.resultKnown,
					},
					frame.registers[operands[3]],
				)
				if unaryErr != nil {
					return result, unaryErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpBinaryValue:
				var value executionValue
				var binaryErr error
				if instruction.dispatch.function != semanticabi.NoIndex {
					value, binaryErr = executor.invoke(
						&instruction.dispatch,
						[]executionValue{
							frame.registers[operands[3]],
							frame.registers[operands[4]],
						},
						instruction.typeName,
					)
				} else {
					value, binaryErr = executor.binaryPredecoded(
						instruction.name,
						primitiveResultAux{
							aux: instruction.resultAux, known: instruction.resultKnown,
						},
						frame.registers[operands[3]],
						frame.registers[operands[4]],
					)
				}
				if binaryErr != nil {
					return result, binaryErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpCastValue:
				value, castErr := executor.cast(
					frame.registers[operands[2]],
					instruction.typeName,
				)
				if castErr != nil {
					return result, castErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpGetMemberValue:
				value, memberErr := executor.getMember(
					frame.registers[operands[2]],
					instruction.name,
				)
				if memberErr != nil {
					return result, memberErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpInvoke:
				arguments := frame.loadArguments(operands[3:])
				value, callErr := executor.invoke(
					&instruction.dispatch, arguments,
					instruction.typeName,
				)
				if callErr != nil {
					return result, callErr
				}
				if refreshErr := frame.refreshBindings(executor); refreshErr != nil {
					return result, refreshErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpIndexValue:
				value, callErr := executor.invoke(
					&instruction.dispatch,
					[]executionValue{
						frame.registers[operands[3]],
						frame.registers[operands[4]],
					},
					instruction.typeName,
				)
				if callErr != nil {
					return result, callErr
				}
				if refreshErr := frame.refreshBindings(executor); refreshErr != nil {
					return result, refreshErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpIndexAssign:
				receiver := frame.registers[operands[5]]
				key := frame.registers[operands[6]]
				value := frame.registers[operands[7]]
				if instruction.name != "" {
					current, callErr := executor.invoke(
						&instruction.dispatch,
						[]executionValue{receiver, key},
						instruction.typeName,
					)
					if callErr != nil {
						return result, callErr
					}
					failed, failureErr := executor.isErrorResult(current)
					if failureErr != nil {
						return result, failureErr
					}
					if failed {
						if storeErr := frame.store(
							executor,
							operands[0],
							current,
						); storeErr != nil {
							return result, storeErr
						}
						break
					}
					value, callErr = executor.binary(
						instruction.name,
						instruction.typeName,
						current,
						value,
					)
					if callErr != nil {
						return result, callErr
					}
				}
				setResult, callErr := executor.invoke(
					&instruction.second,
					[]executionValue{receiver, key, value},
					"dynamic",
				)
				if callErr != nil {
					return result, callErr
				}
				if refreshErr := frame.refreshBindings(executor); refreshErr != nil {
					return result, refreshErr
				}
				failed, failureErr := executor.isErrorResult(setResult)
				if failureErr != nil {
					return result, failureErr
				}
				if failed {
					value = setResult
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpPropagateValue:
				value := frame.registers[operands[2]]
				if value.tag() == semanticabi.TagKindNil {
					return value, nil
				}
				failed, failureErr := executor.isErrorResult(value)
				if failureErr != nil {
					return result, failureErr
				}
				if failed {
					wrapped, wrapErr := executor.wrapPropagationError(value)
					if wrapErr != nil {
						return result, wrapErr
					}
					return result, executionRaised{value: wrapped}
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpMakeClosure:
				value, closureErr := executor.makeClosure(
					instruction.callable,
					frame,
					operands[3:],
				)
				if closureErr != nil {
					return result, closureErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpMakeIterator:
				value, iteratorErr := executor.makeIterator(
					instruction.callable,
					frame,
					operands[3:],
				)
				if iteratorErr != nil {
					return result, iteratorErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpLoadCapture:
				value, binding, captureErr := executor.loadCapture(
					frame,
					operands[2],
				)
				if captureErr != nil {
					return result, captureErr
				}
				frame.setBinding(operands[0], binding)
				frame.registers[operands[0]] = value
			case semanticabi.OpStoreCapture:
				if storeErr := executor.storeCapture(
					frame,
					operands[0],
					frame.registers[operands[1]],
				); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpInvokeValue:
				arguments := frame.loadArguments(operands[3:])
				value, callErr := executor.invokeValue(
					frame.registers[operands[1]],
					arguments,
				)
				if callErr != nil {
					return result, callErr
				}
				if refreshErr := frame.refreshBindings(executor); refreshErr != nil {
					return result, refreshErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpIteratorNext:
				value, done, state, nextErr := executor.iteratorNext(
					frame.registers[operands[3]],
					frame.registers[operands[4]],
				)
				if nextErr != nil {
					return result, nextErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
				if storeErr := frame.store(
					executor,
					operands[1],
					boolValue(done),
				); storeErr != nil {
					return result, storeErr
				}
				if storeErr := frame.store(executor, operands[4], state); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpInvokeEnsure:
				value, tryErr := executor.invokeValue(
					frame.registers[operands[2]],
					nil,
				)
				_, ensureErr := executor.invokeValue(
					frame.registers[operands[3]],
					nil,
				)
				if ensureErr != nil {
					return result, ensureErr
				}
				if tryErr != nil {
					return result, tryErr
				}
				if refreshErr := frame.refreshBindings(executor); refreshErr != nil {
					return result, refreshErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpInvokeRescue:
				value, tryErr := executor.invokeValue(
					frame.registers[operands[2]],
					nil,
				)
				if tryErr != nil {
					var raised executionRaised
					if !errors.As(tryErr, &raised) {
						return result, tryErr
					}
					value, tryErr = executor.invokeValue(
						frame.registers[operands[3]],
						[]executionValue{raised.value},
					)
					if tryErr != nil {
						return result, tryErr
					}
				}
				if refreshErr := frame.refreshBindings(executor); refreshErr != nil {
					return result, refreshErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpTypeTest:
				matched, testErr := executor.typeTest(
					frame.registers[operands[1]],
					instruction.typeName,
				)
				if testErr != nil {
					return result, testErr
				}
				if storeErr := frame.store(
					executor,
					operands[0],
					boolValue(matched),
				); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpPatternTest:
				frame.clearPatternState()
				values, matched, matchErr := executor.matchClausePattern(
					code,
					operands[2],
					operands[3],
					frame.registers[operands[1]],
					frame.patternValues,
				)
				frame.patternValues = values
				if matchErr != nil {
					return result, matchErr
				}
				if matched {
					frame.patternSite = operands[2]
					frame.patternClause = operands[3]
					frame.patternReady = true
				}
				if storeErr := frame.store(
					executor,
					operands[0],
					boolValue(matched),
				); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpPatternBind:
				if !frame.patternReady ||
					frame.patternSite != operands[2] ||
					frame.patternClause != operands[3] ||
					int(operands[4]) >= len(frame.patternValues) {
					return result, fmt.Errorf(
						"semanticruntime: unavailable pattern binding %d",
						operands[4],
					)
				}
				if storeErr := frame.store(
					executor,
					operands[0],
					frame.patternValues[operands[4]],
				); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpPatternMismatch:
				value, mismatchErr := executor.patternAssignmentMismatch()
				if mismatchErr != nil {
					return result, mismatchErr
				}
				if storeErr := frame.store(
					executor,
					operands[0],
					value,
				); storeErr != nil {
					return result, storeErr
				}
			case semanticabi.OpJump:
				block, jumped = operands[0], true
			case semanticabi.OpBranch:
				condition, conditionErr := executor.truthy(frame.registers[operands[0]])
				if conditionErr != nil {
					return result, conditionErr
				}
				block = operands[2]
				if condition {
					block = operands[1]
				}
				jumped = true
			case semanticabi.OpReturnValue:
				if frame.registers[operands[0]].tag() == 0 {
					return result, fmt.Errorf(
						"semanticruntime: flow function %s returns uninitialized register %d",
						code.image.Strings[code.image.Functions[0].Name],
						operands[0],
					)
				}
				return frame.registers[operands[0]], nil
			case semanticabi.OpGeneratorYield:
				return result, executionGeneratorYield{
					value: frame.registers[operands[0]],
					next:  pc + 1,
				}
			case semanticabi.OpGeneratorStop:
				return result, executionGeneratorStop{}
			case semanticabi.OpRaiseValue:
				raised, raiseErr := executor.wrapRaisedValue(
					frame.registers[operands[0]],
				)
				if raiseErr != nil {
					return result, raiseErr
				}
				return result, executionRaised{
					value: raised,
				}
			case semanticabi.OpMatchFail:
				return result, fmt.Errorf("match is not exhaustive")
			case semanticabi.OpHostEffectResume:
				arguments := frame.loadArguments(operands[4:])
				value, hostErr := executor.hostEffect(
					instruction.name,
					instruction.effectKind,
					instruction.source,
					arguments,
				)
				if hostErr != nil {
					return result, hostErr
				}
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
				block, jumped = operands[3], true
			case semanticabi.OpSpawnResume:
				arguments := frame.loadArguments(operands[5:])
				value, spawnErr := executor.effectScheduler().spawn(
					instruction.closure,
					arguments,
				)
				if spawnErr != nil {
					return result, spawnErr
				}
				executor.stats.HostCrossings++
				if storeErr := frame.store(executor, operands[0], value); storeErr != nil {
					return result, storeErr
				}
				block, jumped = operands[3], true
			default:
				return result, fmt.Errorf("semanticruntime: opcode %d escaped preflight", instruction.opcode)
			}
			if jumped {
				break
			}
		}
		if !jumped {
			return result, fmt.Errorf("semanticruntime: block %d has no terminator", block)
		}
	}
}

func (code *executableCode) typeName(index uint32) string {
	return code.image.Strings[code.image.Types[index].Name]
}

func (executor *Executor) acquireFrame(code *executableCode) *executionFrame {
	registerCount := code.image.Functions[0].RegisterCount
	pool := code.framePool
	var frame *executionFrame
	if len(pool) == 0 {
		frame = &executionFrame{
			registers: make([]executionValue, registerCount),
			bindings:  make([]semanticabi.ObjectID, registerCount),
		}
	} else {
		frame = pool[len(pool)-1]
		code.framePool = pool[:len(pool)-1]
	}
	frame.code = code
	frame.patternReady = false
	frame.patternSite = semanticabi.NoIndex
	frame.patternClause = semanticabi.NoIndex
	captureCount := code.image.Functions[0].CaptureCount
	if cap(frame.captures) < int(captureCount) {
		frame.captures = make([]semanticabi.ObjectID, captureCount)
	} else {
		frame.captures = frame.captures[:captureCount]
	}
	if cap(frame.arguments) < code.maxArgs {
		frame.arguments = make([]executionValue, code.maxArgs)
	}
	return frame
}

func (executor *Executor) releaseFrame(frame *executionFrame) {
	frame.clearPatternState()
	clear(frame.registers)
	clear(frame.bindings)
	clear(frame.captures)
	clear(frame.arguments)
	frame.liveBindings = 0
	code := frame.code
	frame.code = nil
	code.framePool = append(code.framePool, frame)
}

func (frame *executionFrame) clearPatternState() {
	clear(frame.patternValues)
	frame.patternValues = frame.patternValues[:0]
	frame.patternSite = semanticabi.NoIndex
	frame.patternClause = semanticabi.NoIndex
	frame.patternReady = false
}

func (frame *executionFrame) store(
	executor *Executor,
	register uint32,
	value executionValue,
) error {
	frame.registers[register] = value
	binding := frame.bindings[register]
	if binding == 0 {
		return nil
	}
	return executor.storeBinding(binding, value)
}

func (frame *executionFrame) setBinding(register uint32, binding semanticabi.ObjectID) {
	if frame.bindings[register] == 0 && binding != 0 {
		frame.liveBindings++
	}
	frame.bindings[register] = binding
}

func (frame *executionFrame) refreshBindings(executor *Executor) error {
	if frame.liveBindings == 0 {
		return nil
	}
	for register, binding := range frame.bindings {
		if binding == 0 {
			continue
		}
		value, err := executor.loadBinding(binding)
		if err != nil {
			return err
		}
		frame.registers[register] = value
	}
	return nil
}

func (frame *executionFrame) loadArguments(indexes []uint32) []executionValue {
	result := frame.arguments[:len(indexes)]
	for index, register := range indexes {
		result[index] = frame.registers[register]
	}
	return result
}

// invoke borrows a frozen instruction dispatch. Callers must not mutate it.
func (executor *Executor) invoke(dispatch *callDispatch, arguments []executionValue, returnType string) (executionValue, error) {
	if dispatch == nil {
		return executionValue{}, fmt.Errorf("semanticruntime: invalid call dispatch")
	}
	var (
		result executionValue
		err    error
		label  string
	)
	switch {
	case dispatch.builtin != "":
		label = dispatch.builtin
		result, err = executor.builtin(dispatch.builtin, arguments, returnType)
	case dispatch.function != semanticabi.NoIndex:
		label = executor.symbol(executor.program.Functions[dispatch.function].QualifiedName)
		if dispatch.dropReceiver && len(arguments) != 0 {
			arguments = arguments[1:]
		}
		result, err = executor.callFunction(dispatch.function, arguments)
	case dispatch.member != "" && len(arguments) != 0:
		label = dispatch.member
		if arguments[0].tag() == semanticabi.TagKindIterator {
			switch dispatch.member {
			case "next":
				if len(arguments) != 1 {
					return executionValue{}, fmt.Errorf(
						"iterator.next expects no arguments",
					)
				}
				value, _, nextErr := executor.resumeIterator(arguments[0])
				return value, nextErr
			case "close":
				if len(arguments) != 1 {
					return executionValue{}, fmt.Errorf(
						"iterator.close expects no arguments",
					)
				}
				if closeErr := executor.closeIterator(arguments[0]); closeErr != nil {
					return executionValue{}, closeErr
				}
				return voidValue(), nil
			}
		}
		if arguments[0].tag() == semanticabi.TagKindError &&
			dispatch.member == "message" {
			return executor.getMember(arguments[0], "message")
		}
		if dispatch.interfaceDispatch &&
			arguments[0].tag() != semanticabi.TagKindInterfaceValue {
			upcast, selectErr := executor.selectInterfaceUpcast(
				arguments[0],
				dispatch.member,
				dispatch.interfaceUpcasts,
			)
			if selectErr != nil {
				return executionValue{}, fmt.Errorf(
					"invoke %s: %w",
					label,
					selectErr,
				)
			}
			receiver, upcastErr := executor.interfaceUpcast(
				arguments[0],
				upcast,
			)
			if upcastErr != nil {
				return executionValue{}, fmt.Errorf(
					"invoke %s: %w",
					label,
					upcastErr,
				)
			}
			callArguments := append(
				[]executionValue(nil),
				arguments...,
			)
			callArguments[0] = receiver
			result, invokeErr := executor.invokeInterfaceMember(
				receiver,
				dispatch.member,
				callArguments,
			)
			if invokeErr != nil || result.tag() != semanticabi.TagKindInterfaceValue {
				return result, invokeErr
			}
			_, _, underlying, _, _, unwrapErr :=
				executor.interfaceValueRecord(result)
			if unwrapErr != nil {
				return executionValue{}, unwrapErr
			}
			return executionCell(underlying), nil
		}
		if arguments[0].tag() == semanticabi.TagKindInterfaceValue {
			memberResult, memberErr := executor.invokeInterfaceMember(
				arguments[0],
				dispatch.member,
				arguments,
			)
			if memberErr != nil {
				return executionValue{}, fmt.Errorf(
					"invoke %s: %w",
					label,
					memberErr,
				)
			}
			return memberResult, nil
		}
		if arguments[0].tag() == semanticabi.TagKindHostHandle {
			memberResult, memberErr := executor.invokeHostHandleMember(
				dispatch.member,
				arguments,
			)
			if memberErr != nil {
				return executionValue{}, fmt.Errorf(
					"invoke %s: %w",
					label,
					memberErr,
				)
			}
			return memberResult, nil
		}
		function, err := executor.resolveMember(arguments[0], dispatch.member)
		if err != nil {
			return executionValue{}, fmt.Errorf("invoke %s: %w", label, err)
		}
		if code := executor.functions[function]; code != nil &&
			int(code.image.Functions[0].ParameterCount) == len(arguments)-1 &&
			arguments[0].tag() == semanticabi.TagKindTypeRef {
			arguments = arguments[1:]
		}
		label = executor.symbol(
			executor.program.Functions[function].QualifiedName,
		)
		memberResult, memberErr := executor.callFunction(function, arguments)
		if memberErr != nil {
			return executionValue{}, fmt.Errorf(
				"invoke %s: %w",
				label,
				memberErr,
			)
		}
		return memberResult, nil
	default:
		return executionValue{}, fmt.Errorf("semanticruntime: invalid call dispatch")
	}
	if err != nil {
		return executionValue{}, fmt.Errorf("invoke %s: %w", label, err)
	}
	if result.tag() == 0 {
		return executionValue{}, fmt.Errorf(
			"invoke %s returned an uninitialized semantic value (function=%d member=%q)",
			label,
			dispatch.function,
			dispatch.member,
		)
	}
	return result, nil
}

func (executor *Executor) invokeHostHandleMember(
	name string,
	arguments []executionValue,
) (executionValue, error) {
	switch name {
	case "send", "receive", "try_send", "try_receive", "close", "is_closed":
		return executor.hostEffect(
			"able.host.channel."+name,
			EffectChannel,
			0,
			arguments,
		)
	case "lock", "unlock":
		return executor.hostEffect(
			"able.host.mutex."+name,
			EffectMutex,
			0,
			arguments,
		)
	default:
		return executionValue{}, fmt.Errorf(
			"semanticruntime: HostHandle has no member %s",
			name,
		)
	}
}
