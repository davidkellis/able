package main

import (
	"fmt"
	"math"
	"os"
)

const (
	sensorCount   int32 = 512
	defaultRounds int32 = 16_500_000
	shortRounds   int32 = 160_000
	checksumMod   int64 = 1_000_000_007
)

type controlKind uint8

const (
	controlOverflow controlKind = iota + 1
	controlIndex
	controlTelemetry
)

type control struct {
	kind    controlKind
	message string
}

type array[T any] struct {
	elements []T
}

type sample struct {
	sensor                      int32
	raw, calibrated, generation int64
}

type calibrationPolicy interface {
	Apply(raw int64, sensor int32, generation int64) (int64, *control)
}

type linearPolicy struct {
	offset int64
	scale  int64
}

type adaptivePolicy struct {
	bias int64
}

type telemetryWindow[T any] struct {
	slots   *array[T]
	updates int64
}

type readableWindow[T any] interface {
	Len() int32
	Read(index int32) (T, bool)
}

type sampleIterator interface {
	Next() (*sample, bool, *control)
	Close()
}

type telemetryWindowIterator struct {
	window *telemetryWindow[*sample]
	index  int32
	length int32
}

func overflowControl() *control {
	return &control{kind: controlOverflow, message: "integer overflow"}
}

func checkedAddI32(left, right int32) (int32, *control) {
	result := int64(left) + int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, overflowControl()
	}
	return int32(result), nil
}

func checkedMulI32(left, right int32) (int32, *control) {
	result := int64(left) * int64(right)
	if result < math.MinInt32 || result > math.MaxInt32 {
		return 0, overflowControl()
	}
	return int32(result), nil
}

func checkedAddI64(left, right int64) (int64, *control) {
	if right > 0 && left > math.MaxInt64-right ||
		right < 0 && left < math.MinInt64-right {
		return 0, overflowControl()
	}
	return left + right, nil
}

func checkedSubI64(left, right int64) (int64, *control) {
	if right > 0 && left < math.MinInt64+right ||
		right < 0 && left > math.MaxInt64+right {
		return 0, overflowControl()
	}
	return left - right, nil
}

func checkedMulI64(left, right int64) (int64, *control) {
	if left == 0 || right == 0 {
		return 0, nil
	}
	if left == -1 && right == math.MinInt64 || right == -1 && left == math.MinInt64 {
		return 0, overflowControl()
	}
	result := left * right
	if result/right != left {
		return 0, overflowControl()
	}
	return result, nil
}

func withCapacity[T any](capacity int32) (*array[T], *control) {
	if capacity < 0 {
		return nil, &control{kind: controlIndex, message: "capacity must be a non-negative integer"}
	}
	return &array[T]{elements: make([]T, 0, int(capacity))}, nil
}

func (values *array[T]) push(value T) {
	values.elements = append(values.elements, value)
}

func (values *array[T]) get(index int32) (T, bool) {
	if index >= 0 && int(index) < len(values.elements) {
		return values.elements[index], true
	}
	var zero T
	return zero, false
}

func (values *array[T]) readSlot(index int32) T {
	value, _ := values.get(index)
	return value
}

func (values *array[T]) writeSlot(index int32, value T) {
	if index >= 0 && int(index) < len(values.elements) {
		values.elements[index] = value
	}
}

func (policy *linearPolicy) Apply(raw int64, sensor int32, generation int64) (int64, *control) {
	value, failure := checkedAddI64(raw, policy.offset)
	if failure != nil {
		return 0, failure
	}
	value, failure = checkedAddI64(value, int64(sensor))
	if failure != nil {
		return 0, failure
	}
	value, failure = checkedMulI64(value, policy.scale)
	if failure != nil {
		return 0, failure
	}
	return checkedAddI64(value, generation)
}

func (policy *adaptivePolicy) Apply(raw int64, sensor int32, generation int64) (int64, *control) {
	factor, failure := checkedAddI64(3, int64(sensor%5))
	if failure != nil {
		return 0, failure
	}
	value, failure := checkedMulI64(raw, factor)
	if failure != nil {
		return 0, failure
	}
	value, failure = checkedAddI64(value, policy.bias)
	if failure != nil {
		return 0, failure
	}
	twiceGeneration, failure := checkedMulI64(generation, 2)
	if failure != nil {
		return 0, failure
	}
	return checkedSubI64(value, twiceGeneration)
}

func newTelemetryWindow[T any](capacity int32) (*telemetryWindow[T], *control) {
	slots, failure := withCapacity[T](capacity)
	if failure != nil {
		return nil, failure
	}
	return &telemetryWindow[T]{slots: slots}, nil
}

func (window *telemetryWindow[T]) Len() int32 {
	return int32(len(window.slots.elements))
}

func (window *telemetryWindow[T]) Push(value T) {
	window.slots.push(value)
}

func (window *telemetryWindow[T]) Read(index int32) (T, bool) {
	return window.slots.get(index)
}

func (window *telemetryWindow[T]) Write(index int32, value T) (bool, *control) {
	if index < 0 || int(index) >= len(window.slots.elements) {
		return false, nil
	}
	window.slots.elements[index] = value
	updates, failure := checkedAddI64(window.updates, 1)
	if failure != nil {
		return false, failure
	}
	window.updates = updates
	return true, nil
}

func newSampleIterator(window *telemetryWindow[*sample]) sampleIterator {
	return &telemetryWindowIterator{
		window: window,
		length: window.Len(),
	}
}

func (iterator *telemetryWindowIterator) Next() (*sample, bool, *control) {
	if iterator.index >= iterator.length {
		return nil, false, nil
	}
	value, ok := iterator.window.Read(iterator.index)
	if !ok {
		return nil, false, &control{kind: controlIndex, message: "iterator index out of bounds"}
	}
	next, failure := checkedAddI32(iterator.index, 1)
	if failure != nil {
		return nil, false, failure
	}
	iterator.index = next
	return value, true, nil
}

func (iterator *telemetryWindowIterator) Close() {}

func calibrate(
	policy calibrationPolicy,
	raw int64,
	sensor int32,
	generation int64,
) (*sample, *control) {
	if raw > 20_000 {
		return nil, &control{kind: controlTelemetry, message: "invalid telemetry sample"}
	}
	value, failure := policy.Apply(raw, sensor, generation)
	if failure != nil {
		return nil, failure
	}
	return &sample{sensor: sensor, raw: raw, calibrated: value, generation: generation}, nil
}

func windowChecksum[W readableWindow[*sample]](window W, seed int64) (int64, *control) {
	checksum := seed
	for index := int32(0); index < window.Len(); {
		current, ok := window.Read(index)
		if !ok {
			return 0, &control{kind: controlIndex, message: "window index out of bounds"}
		}
		value, failure := checkedMulI64(checksum, 65_599)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedAddI64(value, current.calibrated)
		if failure != nil {
			return 0, failure
		}
		term, failure := checkedMulI64(current.generation, 17)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return 0, failure
		}
		term, failure = checkedMulI64(int64(index), 31)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return 0, failure
		}
		checksum = value % checksumMod
		index, failure = checkedAddI32(index, 1)
		if failure != nil {
			return 0, failure
		}
	}
	return checksum, nil
}

func addProduct(total, left, right int64) (int64, *control) {
	product, failure := checkedMulI64(left, right)
	if failure != nil {
		return 0, failure
	}
	return checkedAddI64(total, product)
}

func calculate(rounds int32) (string, *control) {
	window, failure := newTelemetryWindow[*sample](sensorCount)
	if failure != nil {
		return "", failure
	}
	for index := int32(0); index < sensorCount; {
		window.Push(&sample{sensor: index})
		index, failure = checkedAddI32(index, 1)
		if failure != nil {
			return "", failure
		}
	}

	policies, failure := withCapacity[calibrationPolicy](2)
	if failure != nil {
		return "", failure
	}
	policies.push(&linearPolicy{offset: 17, scale: 3})
	policies.push(&adaptivePolicy{bias: 100_001})
	tallies, failure := withCapacity[int64](4)
	if failure != nil {
		return "", failure
	}
	for index := 0; index < 4; index++ {
		tallies.push(0)
	}

	salt := int64(97)
	scorer := func(current, previous *sample) (int64, *control) {
		value, scoreFailure := checkedMulI64(current.calibrated, 7)
		if scoreFailure != nil {
			return 0, scoreFailure
		}
		value, scoreFailure = addProduct(value, previous.calibrated, 11)
		if scoreFailure != nil {
			return 0, scoreFailure
		}
		value, scoreFailure = addProduct(value, current.generation, 13)
		if scoreFailure != nil {
			return 0, scoreFailure
		}
		value, scoreFailure = checkedAddI64(value, salt)
		if scoreFailure != nil {
			return 0, scoreFailure
		}
		return value % checksumMod, nil
	}

	var accepted, rejected, total, checksum int64
	for round := int32(0); round < rounds; {
		sensor, arithmeticFailure := checkedMulI32(round, 73)
		if arithmeticFailure != nil {
			return "", arithmeticFailure
		}
		sensor, arithmeticFailure = checkedAddI32(sensor, 19)
		if arithmeticFailure != nil {
			return "", arithmeticFailure
		}
		sensor %= sensorCount
		previous, ok := window.Read(sensor)
		if !ok {
			return "", &control{kind: controlIndex, message: "window index out of bounds"}
		}
		generation, arithmeticFailure := checkedAddI64(previous.generation, 1)
		if arithmeticFailure != nil {
			return "", arithmeticFailure
		}
		raw, arithmeticFailure := checkedMulI64(int64(round), 48_271)
		if arithmeticFailure != nil {
			return "", arithmeticFailure
		}
		raw, arithmeticFailure = addProduct(raw, int64(sensor), 31)
		if arithmeticFailure != nil {
			return "", arithmeticFailure
		}
		raw, arithmeticFailure = addProduct(raw, generation, 17)
		if arithmeticFailure != nil {
			return "", arithmeticFailure
		}
		raw %= 25_003
		policy := policies.readSlot(sensor % 2)

		if raw <= 20_000 {
			calibrated, applyFailure := policy.Apply(raw, sensor, generation)
			if applyFailure != nil {
				return "", applyFailure
			}
			current := &sample{sensor: sensor, raw: raw, calibrated: calibrated, generation: generation}
			if _, writeFailure := window.Write(sensor, current); writeFailure != nil {
				return "", writeFailure
			}
			accepted, arithmeticFailure = checkedAddI64(accepted, 1)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			bucket := sensor % 4
			tally, arithmeticFailure := checkedAddI64(tallies.readSlot(bucket), 1)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			tallies.writeSlot(bucket, tally)
			value, scoreFailure := scorer(current, previous)
			if scoreFailure != nil {
				return "", scoreFailure
			}
			total, arithmeticFailure = checkedAddI64(total, value)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			total %= checksumMod
			checksum, arithmeticFailure = addProduct(checksum, value, 19)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			checksum, arithmeticFailure = addProduct(checksum, current.raw, 23)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			checksum, arithmeticFailure = addProduct(checksum, int64(sensor), 29)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			checksum, arithmeticFailure = addProduct(checksum, int64(round), 3)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			checksum %= checksumMod
		} else {
			rejected, arithmeticFailure = checkedAddI64(rejected, 1)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			fallback, arithmeticFailure := checkedAddI64(101, int64(round)%211)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			fallback, arithmeticFailure = checkedAddI64(fallback, int64(sensor))
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			total, arithmeticFailure = checkedAddI64(total, fallback)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			total %= checksumMod
			checksum, arithmeticFailure = addProduct(checksum, fallback, 37)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			checksum, arithmeticFailure = addProduct(checksum, int64(round), 5)
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			checksum %= checksumMod
		}

		if round%256 == 0 {
			checkpoint, checkpointFailure := calibrate(policy, raw, sensor, generation)
			if checkpointFailure == nil {
				checksum, arithmeticFailure = addProduct(checksum, checkpoint.calibrated, 43)
			} else if checkpointFailure.kind == controlTelemetry {
				checksum, arithmeticFailure = checkedAddI64(checksum, 47)
				if arithmeticFailure == nil {
					checksum, arithmeticFailure = checkedAddI64(checksum, int64(round))
				}
			} else {
				return "", checkpointFailure
			}
			if arithmeticFailure != nil {
				return "", arithmeticFailure
			}
			checksum %= checksumMod
		}
		round, arithmeticFailure = checkedAddI32(round, 1)
		if arithmeticFailure != nil {
			return "", arithmeticFailure
		}
	}

	interfaceTotal, failure := windowChecksum(readableWindow[*sample](window), checksum)
	if failure != nil {
		return "", failure
	}
	var iteratorTotal int64
	iterator := newSampleIterator(window)
	for {
		current, ok, nextFailure := iterator.Next()
		if nextFailure != nil {
			return "", nextFailure
		}
		if !ok {
			break
		}
		iteratorTotal, failure = checkedMulI64(iteratorTotal, 257)
		if failure != nil {
			return "", failure
		}
		iteratorTotal, failure = checkedAddI64(iteratorTotal, current.calibrated)
		if failure != nil {
			return "", failure
		}
		iteratorTotal, failure = checkedAddI64(iteratorTotal, current.generation)
		if failure != nil {
			return "", failure
		}
		iteratorTotal %= checksumMod
	}
	iterator.Close()

	return fmt.Sprintf(
		"%d:%d:%d:%d:%d,%d,%d,%d:%d:%d:%d",
		rounds,
		accepted,
		rejected,
		window.updates,
		tallies.readSlot(0),
		tallies.readSlot(1),
		tallies.readSlot(2),
		tallies.readSlot(3),
		total,
		interfaceTotal,
		iteratorTotal,
	), nil
}

func main() {
	rounds := defaultRounds
	if len(os.Args) > 1 && os.Args[1] == "--short" {
		rounds = shortRounds
	}
	stopProfile, profileFailure := startSemanticProfileFromEnv()
	if profileFailure != nil {
		fmt.Fprintln(os.Stderr, profileFailure)
		os.Exit(1)
	}
	output, failure := calculate(rounds)
	if profileFailure = stopProfile(); profileFailure != nil {
		fmt.Fprintln(os.Stderr, profileFailure)
		os.Exit(1)
	}
	if failure != nil {
		fmt.Fprintln(os.Stderr, failure.message)
		os.Exit(1)
	}
	fmt.Println(output)
}
