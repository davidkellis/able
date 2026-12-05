package semanticruntime

import (
	"errors"
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

type iteratorExecutionStatus uint32

const (
	iteratorExecutionNew iteratorExecutionStatus = iota
	iteratorExecutionRunning
	iteratorExecutionSuspended
	iteratorExecutionDone
	iteratorExecutionFailed
	iteratorExecutionClosed
)

const (
	iteratorFailureRaised uint32 = iota + 1
	iteratorFailureRuntime
)

type executionGeneratorYield struct {
	value executionValue
	next  int
}

func (yield executionGeneratorYield) Error() string {
	return "semanticruntime: generator yielded"
}

type executionGeneratorStop struct{}

func (executionGeneratorStop) Error() string {
	return "semanticruntime: generator stopped"
}

func (executor *Executor) makeIterator(
	callableID uint32,
	frame *executionFrame,
	registers []uint32,
) (executionValue, error) {
	if int(callableID) >= len(executor.callables) ||
		!executor.callables[callableID].generator {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: generator callable %d is unavailable",
			callableID,
		)
	}
	callable := executor.callables[callableID]
	if len(registers) != len(callable.captureNames) {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: generator %d requires %d captures, got %d",
			callableID, len(callable.captureNames), len(registers),
		)
	}
	executor.collectionDeferrals++
	defer func() { executor.collectionDeferrals-- }()

	bindings := make([]semanticabi.ObjectID, len(registers))
	for index, register := range registers {
		binding := frame.bindings[register]
		if binding == 0 {
			var err error
			binding, err = executor.newBinding(
				callable.captureNames[index],
				frame.registers[register],
			)
			if err != nil {
				return executionValue{}, err
			}
			frame.setBinding(register, binding)
		}
		bindings[index] = binding
	}
	registerCount := callable.code.image.Functions[0].RegisterCount
	values := make([]semanticabi.Cell, registerCount+1)
	for index := range values {
		values[index], _ = semanticabi.ImmediateCell(
			semanticabi.TagKindNil,
			0,
			0,
		)
	}
	stateFields, err := NewFields(semanticabi.LayoutIteratorState)
	if err != nil {
		return executionValue{}, err
	}
	if err := SetCells(
		semanticabi.LayoutIteratorState,
		stateFields,
		"values",
		values...,
	); err != nil {
		return executionValue{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutIteratorState,
		stateFields,
		"references",
		bindings...,
	); err != nil {
		return executionValue{}, err
	}
	if err := SetScalar(
		semanticabi.LayoutIteratorState,
		stateFields,
		"position",
		iteratorExecutionPosition(iteratorExecutionNew, 0),
	); err != nil {
		return executionValue{}, err
	}
	state, err := executor.allocateLayout(
		semanticabi.LayoutIteratorState,
		stateFields,
	)
	if err != nil {
		return executionValue{}, err
	}
	driver, _ := semanticabi.ImmediateCell(
		semanticabi.TagKindInteger,
		0,
		uint64(callableID)+1,
	)
	iteratorFields, err := NewFields(semanticabi.LayoutIterator)
	if err != nil {
		return executionValue{}, err
	}
	if err := SetCells(
		semanticabi.LayoutIterator,
		iteratorFields,
		"driver",
		driver,
	); err != nil {
		return executionValue{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutIterator,
		iteratorFields,
		"state",
		state,
	); err != nil {
		return executionValue{}, err
	}
	iterator, err := executor.allocateLayout(
		semanticabi.LayoutIterator,
		iteratorFields,
	)
	if err != nil {
		return executionValue{}, err
	}
	cell, err := executor.instance.Heap().Cell(
		semanticabi.TagKindIterator,
		iterator,
	)
	return executionCell(cell), err
}

func (executor *Executor) resumeIterator(
	value executionValue,
) (executionValue, bool, error) {
	_, _, stateID, state, callable, err :=
		executor.iteratorExecutionState(value)
	if err != nil {
		return executionValue{}, true, err
	}
	status, position := iteratorExecutionDecode(state.Fields[2].Scalar)
	switch status {
	case iteratorExecutionRunning:
		return executionValue{}, true, fmt.Errorf(
			"iterator.next re-entered while suspended at yield",
		)
	case iteratorExecutionDone, iteratorExecutionClosed:
		return iteratorEndValue(), true, nil
	case iteratorExecutionFailed:
		return executionValue{}, true, executor.iteratorStickyFailure(
			callable,
			state,
			position,
		)
	}
	state.Fields[2].Scalar = iteratorExecutionPosition(
		iteratorExecutionRunning,
		position,
	)
	if err := executor.instance.Heap().Mutate(stateID, state.Fields); err != nil {
		return executionValue{}, true, err
	}
	frame := executor.acquireFrame(callable.code)
	registerCount := int(callable.code.image.Functions[0].RegisterCount)
	for index := 0; index < registerCount; index++ {
		frame.registers[index] = executionCell(state.Fields[0].Cells[index])
	}
	copy(frame.captures, state.Fields[1].Objects)
	executor.frames = append(executor.frames, frame)
	defer func() {
		executor.frames = executor.frames[:len(executor.frames)-1]
		executor.releaseFrame(frame)
	}()
	pc := int(position)
	if pc < 0 || pc >= len(callable.code.instructions) {
		return executionValue{}, true, fmt.Errorf(
			"semanticruntime: iterator continuation %d is outside generator",
			pc,
		)
	}
	block := callable.code.image.Instructions[pc].Block
	_, runErr := executor.runFrame(frame, block, pc)
	var yielded executionGeneratorYield
	if errors.As(runErr, &yielded) {
		if err := executor.saveIteratorFrame(
			stateID,
			state,
			frame,
			iteratorExecutionSuspended,
			uint32(yielded.next),
			executionValue{},
		); err != nil {
			return executionValue{}, true, err
		}
		return yielded.value, false, nil
	}
	var stopped executionGeneratorStop
	if runErr == nil || errors.As(runErr, &stopped) {
		if err := executor.saveIteratorFrame(
			stateID,
			state,
			frame,
			iteratorExecutionDone,
			uint32(len(callable.code.instructions)),
			executionValue{},
		); err != nil {
			return executionValue{}, true, err
		}
		return iteratorEndValue(), true, nil
	}
	failureCode := iteratorFailureRuntime
	var raised executionRaised
	var failure executionValue
	if errors.As(runErr, &raised) {
		failureCode = iteratorFailureRaised
		failure = raised.value
	}
	if err := executor.saveIteratorFrame(
		stateID,
		state,
		frame,
		iteratorExecutionFailed,
		failureCode,
		failure,
	); err != nil {
		return executionValue{}, true, err
	}
	return executionValue{}, true, runErr
}

func (executor *Executor) saveIteratorFrame(
	stateID semanticabi.ObjectID,
	state Object,
	frame *executionFrame,
	status iteratorExecutionStatus,
	position uint32,
	failure executionValue,
) error {
	registerCount := len(frame.registers)
	values := state.Fields[0].Cells
	for index, value := range frame.registers {
		if value.tag() == 0 {
			value = nilValue()
		}
		cell, err := executor.materializeValue(value)
		if err != nil {
			return err
		}
		values[index] = cell
	}
	if failure.tag() != 0 {
		cell, err := executor.materializeValue(failure)
		if err != nil {
			return err
		}
		values[registerCount] = cell
	}
	state.Fields[0].Cells = values
	state.Fields[2].Scalar = iteratorExecutionPosition(status, position)
	return executor.instance.Heap().Mutate(stateID, state.Fields)
}

func (executor *Executor) closeIterator(value executionValue) error {
	iteratorID, iterator, stateID, state, _, err :=
		executor.iteratorExecutionState(value)
	if err != nil {
		return err
	}
	status, position := iteratorExecutionDecode(state.Fields[2].Scalar)
	if status == iteratorExecutionDone || status == iteratorExecutionClosed ||
		status == iteratorExecutionFailed {
		return nil
	}
	iterator.Fields[3].Scalar = 1
	if err := executor.instance.Heap().Mutate(
		iteratorID,
		iterator.Fields,
	); err != nil {
		return err
	}
	state.Fields[2].Scalar = iteratorExecutionPosition(
		iteratorExecutionClosed,
		position,
	)
	return executor.instance.Heap().Mutate(stateID, state.Fields)
}

func (executor *Executor) iteratorExecutionState(
	value executionValue,
) (semanticabi.ObjectID, Object, semanticabi.ObjectID, Object, executableCallable, error) {
	if value.tag() != semanticabi.TagKindIterator {
		return 0, Object{}, 0, Object{}, executableCallable{}, fmt.Errorf(
			"semanticruntime: value is not Iterator",
		)
	}
	iteratorID := semanticabi.ObjectID(value.payload())
	iterator, err := executor.instance.Heap().Resolve(iteratorID)
	if err != nil || iterator.LayoutID != semanticabi.LayoutIterator ||
		len(iterator.Fields[0].Cells) != 1 ||
		len(iterator.Fields[1].Objects) != 1 {
		return 0, Object{}, 0, Object{}, executableCallable{}, fmt.Errorf(
			"semanticruntime: malformed Iterator",
		)
	}
	declaration := iterator.Fields[0].Cells[0]
	if declaration.Tag != semanticabi.TagKindInteger || declaration.Payload == 0 {
		return 0, Object{}, 0, Object{}, executableCallable{}, fmt.Errorf(
			"semanticruntime: malformed Iterator driver",
		)
	}
	callableID := uint32(declaration.Payload - 1)
	if int(callableID) >= len(executor.callables) ||
		!executor.callables[callableID].generator {
		return 0, Object{}, 0, Object{}, executableCallable{}, fmt.Errorf(
			"semanticruntime: Iterator generator %d is unavailable",
			callableID,
		)
	}
	stateID := iterator.Fields[1].Objects[0]
	state, err := executor.instance.Heap().Resolve(stateID)
	callable := executor.callables[callableID]
	registerCount := int(callable.code.image.Functions[0].RegisterCount)
	if err != nil || state.LayoutID != semanticabi.LayoutIteratorState ||
		len(state.Fields[0].Cells) != registerCount+1 ||
		len(state.Fields[1].Objects) != len(callable.captureNames) {
		return 0, Object{}, 0, Object{}, executableCallable{}, fmt.Errorf(
			"semanticruntime: malformed IteratorState",
		)
	}
	return iteratorID, iterator, stateID, state, callable, nil
}

func (executor *Executor) iteratorStickyFailure(
	callable executableCallable,
	state Object,
	code uint32,
) error {
	if code == iteratorFailureRaised {
		registerCount := int(callable.code.image.Functions[0].RegisterCount)
		return executionRaised{
			value: executionCell(state.Fields[0].Cells[registerCount]),
		}
	}
	return fmt.Errorf("semanticruntime: iterator previously failed")
}

func iteratorExecutionPosition(
	status iteratorExecutionStatus,
	position uint32,
) uint64 {
	return uint64(status)<<32 | uint64(position)
}

func iteratorExecutionDecode(value uint64) (iteratorExecutionStatus, uint32) {
	return iteratorExecutionStatus(value >> 32), uint32(value)
}

func iteratorEndValue() executionValue {
	value, _ := executionImmediate(
		semanticabi.TagKindIteratorEnd,
		0,
		0,
	)
	return value
}
