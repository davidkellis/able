package semanticruntime

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) makeClosure(
	callableID uint32,
	frame *executionFrame,
	registers []uint32,
) (executionValue, error) {
	if int(callableID) >= len(executor.callables) {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: callable %d is outside executor",
			callableID,
		)
	}
	callable := executor.callables[callableID]
	if len(registers) != len(callable.captureNames) {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: callable %d requires %d captures, got %d",
			callableID, len(callable.captureNames), len(registers),
		)
	}

	// None of the intermediate BindingCell or Environment layouts has a
	// runtime tag suitable for a Cell root. Keep collection outside this
	// short construction interval; the returned Function cell becomes part
	// of the active frame before another allocation can collect.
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

	environmentFields, err := NewFields(semanticabi.LayoutEnvironment)
	if err != nil {
		return executionValue{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutEnvironment,
		environmentFields,
		"parent",
		0,
	); err != nil {
		return executionValue{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutEnvironment,
		environmentFields,
		"bindings",
		bindings...,
	); err != nil {
		return executionValue{}, err
	}
	environment, err := executor.allocateLayout(
		semanticabi.LayoutEnvironment,
		environmentFields,
	)
	if err != nil {
		return executionValue{}, err
	}

	functionFields, err := NewFields(semanticabi.LayoutFunction)
	if err != nil {
		return executionValue{}, err
	}
	if err := SetScalar(
		semanticabi.LayoutFunction,
		functionFields,
		"declaration",
		uint64(callableID)+1,
	); err != nil {
		return executionValue{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutFunction,
		functionFields,
		"environment",
		environment,
	); err != nil {
		return executionValue{}, err
	}
	if err := SetObjects(
		semanticabi.LayoutFunction,
		functionFields,
		"method_set",
		0,
	); err != nil {
		return executionValue{}, err
	}
	function, err := executor.allocateLayout(
		semanticabi.LayoutFunction,
		functionFields,
	)
	if err != nil {
		return executionValue{}, err
	}
	cell, err := executor.instance.Heap().Cell(
		semanticabi.TagKindFunction,
		function,
	)
	return executionCell(cell), err
}

func (executor *Executor) newBinding(
	name string,
	value executionValue,
) (semanticabi.ObjectID, error) {
	cell, err := executor.materializeValue(value)
	if err != nil {
		return 0, err
	}
	fields, err := NewFields(semanticabi.LayoutBindingCell)
	if err != nil {
		return 0, err
	}
	if err := SetBytes(
		semanticabi.LayoutBindingCell,
		fields,
		"name",
		[]byte(name),
	); err != nil {
		return 0, err
	}
	if err := SetCells(
		semanticabi.LayoutBindingCell,
		fields,
		"value",
		cell,
	); err != nil {
		return 0, err
	}
	return executor.allocateLayout(semanticabi.LayoutBindingCell, fields)
}

func (executor *Executor) loadBinding(
	binding semanticabi.ObjectID,
) (executionValue, error) {
	object, err := executor.instance.Heap().Resolve(binding)
	if err != nil {
		return executionValue{}, err
	}
	if object.LayoutID != semanticabi.LayoutBindingCell ||
		len(object.Fields) < 2 ||
		len(object.Fields[1].Cells) != 1 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: object %d:%d is not a BindingCell",
			binding.Index(), binding.Generation(),
		)
	}
	return executionCell(object.Fields[1].Cells[0]), nil
}

func (executor *Executor) storeBinding(
	binding semanticabi.ObjectID,
	value executionValue,
) error {
	object, err := executor.instance.Heap().Resolve(binding)
	if err != nil {
		return err
	}
	if object.LayoutID != semanticabi.LayoutBindingCell {
		return fmt.Errorf(
			"semanticruntime: object %d:%d is not a BindingCell",
			binding.Index(), binding.Generation(),
		)
	}
	cell, err := executor.materializeValue(value)
	if err != nil {
		return err
	}
	if err := SetCells(
		semanticabi.LayoutBindingCell,
		object.Fields,
		"value",
		cell,
	); err != nil {
		return err
	}
	return executor.instance.Heap().Mutate(binding, object.Fields)
}

func (executor *Executor) loadCapture(
	frame *executionFrame,
	index uint32,
) (executionValue, semanticabi.ObjectID, error) {
	if int(index) >= len(frame.captures) {
		return executionValue{}, 0, fmt.Errorf(
			"semanticruntime: capture %d is outside frame",
			index,
		)
	}
	binding := frame.captures[index]
	if binding == 0 {
		return executionValue{}, 0, fmt.Errorf(
			"semanticruntime: capture %d has no BindingCell",
			index,
		)
	}
	value, err := executor.loadBinding(binding)
	return value, binding, err
}

func (executor *Executor) storeCapture(
	frame *executionFrame,
	index uint32,
	value executionValue,
) error {
	if int(index) >= len(frame.captures) || frame.captures[index] == 0 {
		return fmt.Errorf("semanticruntime: capture %d is outside frame", index)
	}
	if err := executor.storeBinding(frame.captures[index], value); err != nil {
		return err
	}
	for register, binding := range frame.bindings {
		if binding == frame.captures[index] {
			frame.registers[register] = value
		}
	}
	return nil
}

func (executor *Executor) invokeValue(
	value executionValue,
	arguments []executionValue,
) (executionValue, error) {
	if value.tag() != semanticabi.TagKindFunction {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: value tag %d is not callable",
			value.tag(),
		)
	}
	function, _, err := executor.instance.Heap().resolveImmutableLayout(
		semanticabi.ObjectID(value.payload()),
		semanticabi.LayoutFunction,
	)
	if err != nil {
		return executionValue{}, err
	}
	if function == nil ||
		len(function.Fields) < 2 ||
		function.Fields[0].Scalar == 0 ||
		len(function.Fields[1].Objects) != 1 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: Function cell has malformed declaration",
		)
	}
	callableID := uint32(function.Fields[0].Scalar - 1)
	if int(callableID) >= len(executor.callables) {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: callable declaration %d is outside executor",
			callableID,
		)
	}
	callable := executor.callables[callableID]
	expected := int(callable.code.image.Functions[0].ParameterCount)
	if len(arguments) != expected {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: callable %d expects %d arguments, got %d",
			callableID, expected, len(arguments),
		)
	}
	environmentID := function.Fields[1].Objects[0]
	environment, err := executor.instance.Heap().Resolve(environmentID)
	if err != nil {
		return executionValue{}, err
	}
	if environment.LayoutID != semanticabi.LayoutEnvironment ||
		len(environment.Fields) < 2 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: callable %d has malformed Environment",
			callableID,
		)
	}
	bindings := environment.Fields[1].Objects
	if len(bindings) != len(callable.captureNames) {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: callable %d capture count is %d, want %d",
			callableID, len(bindings), len(callable.captureNames),
		)
	}
	executor.stats.FunctionCalls++
	result, err := executor.runCode(callable.code, arguments, bindings)
	if err != nil {
		return executionValue{}, fmt.Errorf("callable %d: %w", callableID, err)
	}
	return result, nil
}
