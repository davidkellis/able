package main

import (
	"fmt"
	"math"
	"os"
)

const (
	opInc int32 = iota + 1
	opMove
	opInput
	opPrint
	opLoopStart
	opLoopEnd
)

type control struct {
	message string
}

type array[T any] struct {
	elements []T
}

type program struct {
	kinds  *array[int32]
	values *array[int32]
	jumps  *array[int32]
}

type tape struct {
	cells *array[int32]
	pos   int32
}

func overflowControl() *control {
	return &control{message: "integer overflow"}
}

func checkedAddI32(left, right int32) (int32, *control) {
	result := int64(left) + int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, overflowControl()
	}
	return int32(result), nil
}

func withCapacity[T any](capacity int32) (*array[T], *control) {
	if capacity < 0 {
		return nil, &control{message: "capacity must be a non-negative integer"}
	}
	return &array[T]{elements: make([]T, 0, int(capacity))}, nil
}

func (values *array[T]) push(value T) {
	values.elements = append(values.elements, value)
}

func (values *array[T]) readSlot(index int32) T {
	var zero T
	if index < 0 || int(index) >= len(values.elements) {
		return zero
	}
	return values.elements[index]
}

func (values *array[T]) writeSlot(index int32, value T) {
	if index >= 0 && int(index) < len(values.elements) {
		values.elements[index] = value
	}
}

func (values *array[T]) pop() (T, bool) {
	var zero T
	if len(values.elements) == 0 {
		return zero, false
	}
	last := len(values.elements) - 1
	value := values.elements[last]
	values.elements = values.elements[:last]
	return value, true
}

func newTape() (*tape, *control) {
	cells, failure := withCapacity[int32](2)
	if failure != nil {
		return nil, failure
	}
	cells.push(0)
	cells.push(0)
	return &tape{cells: cells, pos: 1}, nil
}

func (value *tape) ensure(target int32) {
	for target >= int32(len(value.cells.elements)) {
		value.cells.push(0)
	}
}

func (value *tape) get() int32 {
	return value.cells.readSlot(value.pos)
}

func (value *tape) set(cell int32) {
	value.cells.writeSlot(value.pos, cell)
}

func (value *tape) inc(delta int32) *control {
	next, failure := checkedAddI32(value.get(), delta)
	if failure != nil {
		return failure
	}
	value.set(next)
	return nil
}

func (value *tape) move(delta int32) *control {
	next, failure := checkedAddI32(value.pos, delta)
	if failure != nil {
		return failure
	}
	value.pos = next
	value.ensure(value.pos)
	return nil
}

func emit(result *program, kind, value, jump int32) {
	result.kinds.push(kind)
	result.values.push(value)
	result.jumps.push(jump)
}

func parse(code []byte) (*program, *control) {
	if len(code) > math.MaxInt32 {
		return nil, overflowControl()
	}
	capacity := int32(len(code))
	kinds, failure := withCapacity[int32](capacity)
	if failure != nil {
		return nil, failure
	}
	values, failure := withCapacity[int32](capacity)
	if failure != nil {
		return nil, failure
	}
	jumps, failure := withCapacity[int32](capacity)
	if failure != nil {
		return nil, failure
	}
	stack, failure := withCapacity[int32](32)
	if failure != nil {
		return nil, failure
	}
	result := &program{kinds: kinds, values: values, jumps: jumps}

	for index := int32(0); index < capacity; {
		switch code[index] {
		case '+':
			emit(result, opInc, 1, -1)
		case '-':
			emit(result, opInc, -1, -1)
		case '>':
			emit(result, opMove, 1, -1)
		case '<':
			emit(result, opMove, -1, -1)
		case 'i':
			emit(result, opInput, 0, -1)
		case 'o':
			emit(result, opPrint, 0, -1)
		case '[':
			start := int32(len(result.kinds.elements))
			emit(result, opLoopStart, 0, -1)
			stack.push(start)
		case ']':
			if start, ok := stack.pop(); ok {
				finish := int32(len(result.kinds.elements))
				emit(result, opLoopEnd, 0, start)
				result.jumps.writeSlot(start, finish)
			}
		}
		index, failure = checkedAddI32(index, 1)
		if failure != nil {
			return nil, failure
		}
	}
	return result, nil
}

func readInputByte() int32 {
	var buffer [1]byte
	count, _ := os.Stdin.Read(buffer[:])
	if count == 0 {
		return 0
	}
	return int32(buffer[0])
}

func execute(input *program) ([]byte, *control) {
	memory, failure := newTape()
	if failure != nil {
		return nil, failure
	}
	output, failure := withCapacity[byte](32)
	if failure != nil {
		return nil, failure
	}
	programLength := int32(len(input.kinds.elements))

	for ip := int32(0); ip < programLength; {
		switch input.kinds.readSlot(ip) {
		case opInc:
			if failure = memory.inc(input.values.readSlot(ip)); failure != nil {
				return nil, failure
			}
			ip, failure = checkedAddI32(ip, 1)
		case opMove:
			if failure = memory.move(input.values.readSlot(ip)); failure != nil {
				return nil, failure
			}
			ip, failure = checkedAddI32(ip, 1)
		case opInput:
			memory.set(readInputByte())
			ip, failure = checkedAddI32(ip, 1)
		case opPrint:
			output.push(byte(memory.get()))
			ip, failure = checkedAddI32(ip, 1)
		case opLoopStart:
			if memory.get() == 0 {
				ip, failure = checkedAddI32(input.jumps.readSlot(ip), 1)
			} else {
				ip, failure = checkedAddI32(ip, 1)
			}
		default:
			if memory.get() > 0 {
				ip = input.jumps.readSlot(ip)
			} else {
				ip, failure = checkedAddI32(ip, 1)
			}
		}
		if failure != nil {
			return nil, failure
		}
	}
	return output.elements, nil
}

func main() {
	path := "benchmark.tape"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	code, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	parsed, failure := parse(code)
	if failure == nil {
		var output []byte
		output, failure = execute(parsed)
		if failure == nil {
			if _, err = os.Stdout.Write(output); err == nil {
				return
			}
			failure = &control{message: err.Error()}
		}
	}
	fmt.Fprintln(os.Stderr, failure.message)
	os.Exit(1)
}
