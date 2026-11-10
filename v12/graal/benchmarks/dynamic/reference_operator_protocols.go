package main

type operatorCounter struct{ value int64 }

func operatorAdd(value *operatorCounter, rhs int64) *operatorCounter {
	return &operatorCounter{value: value.value + rhs}
}
func operatorMultiply(value *operatorCounter, rhs int64) *operatorCounter {
	return &operatorCounter{value: value.value * rhs}
}
func operatorRemainder(value *operatorCounter, rhs int64) int64 { return value.value % rhs }
func operatorCompare(value *operatorCounter, rhs int64) int {
	if value.value < rhs {
		return -1
	}
	if value.value > rhs {
		return 1
	}
	return 0
}

// Implementations are statically selected and fully inlinable. Preserve the
// original alias while compound updates replace the binding with new values.
func operatorProtocols(n int64) int64 {
	value := &operatorCounter{value: n}
	alias := value
	value = operatorAdd(value, 3)
	value = operatorMultiply(value, 2)
	alias.value++
	bonus := int64(7)
	if operatorCompare(value, n) > 0 {
		bonus = 3
	}
	return value.value + alias.value + operatorRemainder(value, 17) + bonus
}
