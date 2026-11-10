package main

type namedCounter struct{ value int64 }

func namedFirstRead(value namedCounter) int64  { return value.value }
func namedSecondRead(value namedCounter) int64 { return value.value * 2 }
func namedNext(value namedCounter) namedCounter {
	return namedCounter{value: value.value + 3}
}
func namedFirstMeasure(value namedCounter) int64 {
	return namedFirstRead(value) + namedFirstRead(namedNext(value))
}
func namedSecondMeasure(value namedCounter) int64 {
	return namedSecondRead(value) + namedSecondRead(namedNext(value))
}

// Both named choices are explicit in Able; native Go may inline each concrete
// implementation and its default without an imposed function/interface call.
func namedImplementations(n int64) int64 {
	value := namedCounter{value: n}
	return namedFirstMeasure(value) + namedSecondMeasure(value)
}
