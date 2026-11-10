package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

func arithmetic(n int64) int64 { return (n*3 + 7) % 65521 }

type advanceValue interface{ next(int64) int64 }
type counterValue struct{ value int64 }

func (value *counterValue) next(delta int64) int64 {
	value.value += delta
	return value.value
}
func advance(value advanceValue, delta int64) int64 { return value.next(delta) }
func interfaceValues(n int64) int64 {
	counter := &counterValue{value: n}
	var view advanceValue = counter
	advance(view, 1)
	advance(view, 2)
	return advance(view, 3) + counter.value
}

func spawnRoundtrip(n int64) int64 {
	done := make(chan int64, 1)
	go func() { done <- n + 1 }()
	return <-done
}

func spawnYield(n int64) int64 {
	done := make(chan int64, 1)
	go func() { runtime.Gosched(); done <- n + 1 }()
	return <-done
}

func spawnHandoff(n int64) int64 {
	gate := make(chan string)
	done := make(chan int64, 1)
	go func() { gate <- "ready"; done <- n + 1 }()
	<-gate
	return <-done
}

func floatArithmetic(n int64) int64 {
	x := float64(n)
	a := x*0.125 + 0.5
	b := x*0.0625 - 0.25
	return int64(a*a + b*b)
}

func array(n int64) int64 {
	xs := []int64{n, n + 1, n + 2, n + 3}
	xs[1] = xs[0] + xs[3]
	return xs[n%4]
}

func boolArray(n int64) int64 {
	flags := []bool{true, false, true, false, true, false, true}
	flags[n%7] = flags[(n+1)%7]
	if flags[n%7] {
		return n + 3
	}
	return n + 1
}

func wideBoolArray(n int64) int64 {
	flags := []bool{true, false, false, true, false, false, true, false, false, true, false, false, true, false, false, true, false, false, true, false, false, true, false, false, true, false, false, true, false, false, true}
	flags[n%31] = flags[(n+1)%31]
	if flags[n%31] {
		return n + 3
	}
	return n + 1
}

func wideTextArray(n int64) int64 {
	words := []string{"a", "bb", "ccc", "dddd", "eeeee", "ffffff", "ggggggg", "hhhhhhhh", "iiiiiiiii", "jjjjjjjjjj", "kkkkkkkkkkk", "llllllllllll", "mmmmmmmmmmmmm", "nnnnnnnnnnnnnn", "ooooooooooooooo", "pppppppppppppppp", "qqqqqqqqqqqqqqqqq"}
	return int64(len(words[n%17])) + n
}

func textArray(n int64) int64 {
	words := []string{"red", "blue", "é", "green", ""}
	words[1] = words[2]
	return int64(len(words[n%5])) + n
}

func wideArray(n int64) int64 {
	xs := []int64{n, n + 1, n + 2, n + 3, n + 4, n + 5, n + 6, n + 7,
		n + 8, n + 9, n + 10, n + 11, n + 12, n + 13, n + 14, n + 15, n + 16}
	xs[n%17] = xs[(n+3)%17] + xs[(n+7)%17]
	return xs[(n+5)%17] + xs[n%17]
}

func text(n int64) int64 {
	const source = "north/south/café/west"
	start := 0
	for i := int64(0); i < n%13; i++ {
		_, width := utf8.DecodeRuneInString(source[start:])
		start += width
	}
	end := start
	for i := 0; i < 5; i++ {
		_, width := utf8.DecodeRuneInString(source[end:])
		end += width
	}
	part := source[start:end]
	if strings.Contains(part, "o") {
		return int64(len(part)) + 1
	}
	return int64(utf8.RuneCountInString(part))
}

func run(name string, count int64) int64 {
	var sum int64
	// Keep direct calls so the native Go compiler can inline its reference.
	switch name {
	case "map_literal":
		for i := int64(0); i < count; i++ {
			base := map[string]int64{"a": i, "b": i + 1}
			merged := make(map[string]int64, len(base))
			for key, value := range base {
				merged[key] = value
			}
			merged["a"] = i + 2
			var total int64
			for _, value := range merged {
				total += value
			}
			sum += total + merged["a"]
		}
	case "hash_kernel":
		for i := int64(0); i < count; i++ {
			alias := hashKernelState
			alias["a"] = i
			alias["b"] = i + 1
			delete(hashKernelState, "c")
			if i%5 == 0 {
				hashKernelState["c"] = i + 2
			}
			var total int64
			for _, value := range hashKernelState {
				total += value
			}
			if i%97 == 0 {
				copy := make(map[string]int64, len(hashKernelState))
				for key, value := range hashKernelState {
					copy[key] = value
				}
				copy["a"] = i + 3
				total += copy["a"]
			}
			sum += total
		}
	case "generic_static_factories":
		for i := int64(0); i < count; i++ {
			empty := factoryPut(factoryEmpty[int64](), i)
			mapped := factoryMap(i, func(value int64) int64 { return value + 1 })
			alias := empty
			alias.value, alias.present = i+2, true
			sum += factoryRead(empty) + factoryRead(mapped)
		}
	case "generic_default_constraints":
		for i := int64(0); i < count; i++ {
			sum += genericDefaultConstraints(i)
		}
	case "primitive_string_source":
		for i := int64(0); i < count; i++ {
			sum += primitiveStringSource(i)
		}
	case "method_result_context":
		for i := int64(0); i < count; i++ {
			sum += methodResultContext(i)
		}
	case "outcome_unions":
		for i := int64(0); i < count; i++ {
			sum += outcomeUnions(i)
		}
	case "generic_result_context":
		for i := int64(0); i < count; i++ {
			packet := contextualTransform(i, func(value int64) int64 { return value + 1 })
			alias := packet
			alias.value++
			sum += packet.value + i
		}
	case "module_reexports":
		for i := int64(0); i < count; i++ {
			value := moduleIdentity(moduleMake(i))
			alias := value
			moduleAdjust(value, 1)
			sum += moduleRead(alias) + i
		}
	case "index_protocols":
		for i := int64(0); i < count; i++ {
			// Concrete selection lets Go inline the same setter/getter sequence,
			// including shared mutation, setter failure and returned read errors.
			value := &indexedBox{value: i}
			alias := value
			_ = indexedSet(value, 2, i+1)
			_ = indexedSet(value, 255, i+9)
			key := uint8(4)
			if i%5 == 0 {
				key = 255
			}
			result, err := indexedGet(value, key)
			if err != nil {
				result = i + 2
			}
			sum += result + alias.value
		}
	case "inherited_implementations":
		for i := int64(0); i < count; i++ {
			sum += inheritedImplementations(i)
		}
	case "operator_protocols":
		for i := int64(0); i < count; i++ {
			// Keep the concrete call sequence here so the driver's loop has
			// no extra function-call boundary imposed by Go's inline budget.
			value := &operatorCounter{value: i}
			alias := value
			value = operatorAdd(value, 3)
			value = operatorMultiply(value, 2)
			alias.value++
			bonus := int64(7)
			if operatorCompare(value, i) > 0 {
				bonus = 3
			}
			sum += value.value + alias.value + operatorRemainder(value, 17) + bonus
		}
	case "qualified_composites":
		for i := int64(0); i < count; i++ {
			sum += qualifiedComposites(i)
		}
	case "named_implementations":
		for i := int64(0); i < count; i++ {
			sum += namedImplementations(i)
		}
	case "union_interfaces":
		for i := int64(0); i < count; i++ {
			sum += unionInterfaces(i)
		}
	case "generator_linear":
		for i := int64(0); i < count; i++ {
			sum += generatorLinear(i)
		}
	case "generator_callback":
		for i := int64(0); i < count; i++ {
			sum += generatorCallback(i)
		}
	case "pipe_calls":
		for i := int64(0); i < count; i++ {
			partial := func(right int64) int64 { return i + right }
			adjusted := partial(3)
			double := func(value int64) int64 { return value * 2 }
			sum += double(adjusted)
		}
	case "partial_callables":
		for i := int64(0); i < count; i++ {
			add := func(right int64) int64 { return partialPlus(i, right) }
			accumulator := &partialAccumulator{bias: i}
			bound := accumulator.add
			partial := func(right int64) int64 { return accumulator.add(3, right) }
			sum += add(2) + bound(1, 2) + partial(4)
		}
	case "function_overloads":
		for i := int64(0); i < count; i++ {
			sum += functionOverloads(i)
		}
	case "union_payload":
		for i := int64(0); i < count; i++ {
			sum += unionPayload(i)
		}
	case "ufcs_pattern":
		for i := int64(0); i < count; i++ {
			sum += ufcsPattern(i)
		}
	case "array_method_fold":
		for i := int64(0); i < count; i++ {
			sum += arrayMethodFold(i)
		}
	case "interface_composition":
		for i := int64(0); i < count; i++ {
			sum += interfaceComposition(i)
		}
	case "wide_integer":
		for i := int64(0); i < count; i++ {
			sum += wideInteger(i)
		}
	case "wide_integer_division":
		for i := int64(0); i < count; i++ {
			sum += wideIntegerDivision(i)
		}
	case "interface_values":
		for i := int64(0); i < count; i++ {
			sum += interfaceValues(i)
		}
	case "spawn_handoff":
		for i := int64(0); i < count; i++ {
			sum += spawnHandoff(i)
		}
	case "spawn_yield":
		for i := int64(0); i < count; i++ {
			sum += spawnYield(i)
		}
	case "spawn_roundtrip":
		for i := int64(0); i < count; i++ {
			sum += spawnRoundtrip(i)
		}
	case "arithmetic":
		for i := int64(0); i < count; i++ {
			sum += arithmetic(i)
		}
	case "float_arithmetic":
		for i := int64(0); i < count; i++ {
			sum += floatArithmetic(i)
		}
	case "array":
		for i := int64(0); i < count; i++ {
			sum += array(i)
		}
	case "text":
		for i := int64(0); i < count; i++ {
			sum += text(i)
		}
	case "bool_array":
		for i := int64(0); i < count; i++ {
			sum += boolArray(i)
		}
	case "wide_bool_array":
		for i := int64(0); i < count; i++ {
			sum += wideBoolArray(i)
		}
	case "wide_text_array":
		for i := int64(0); i < count; i++ {
			sum += wideTextArray(i)
		}
	case "text_array":
		for i := int64(0); i < count; i++ {
			sum += textArray(i)
		}
	case "wide_array":
		for i := int64(0); i < count; i++ {
			sum += wideArray(i)
		}
	default:
		panic("unknown workload " + name)
	}
	return sum
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 {
		panic("usage: reference workload count expected warmups samples")
	}
	count, err := strconv.ParseInt(os.Args[2], 10, 64)
	if err != nil {
		panic(err)
	}
	expected, err := strconv.ParseInt(os.Args[3], 10, 64)
	if err != nil {
		panic(err)
	}
	warmups, err := strconv.Atoi(os.Args[4])
	if err != nil {
		panic(err)
	}
	samples, err := strconv.Atoi(os.Args[5])
	if err != nil {
		panic(err)
	}
	output := json.NewEncoder(os.Stdout)
	for i := -warmups; i < samples; i++ {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		checksum := run(os.Args[1], count)
		elapsed := time.Since(start).Nanoseconds()
		runtime.ReadMemStats(&after)
		if checksum != expected {
			panic(fmt.Sprintf("checksum %d, expected %d", checksum, expected))
		}
		phase := "sample"
		if i < 0 {
			phase = "warmup"
		}
		if err := output.Encode(map[string]any{
			"phase": phase, "ns": elapsed, "checksum": checksum,
			"allocated_bytes": after.TotalAlloc - before.TotalAlloc,
		}); err != nil {
			panic(err)
		}
	}
}
