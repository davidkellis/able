package main

type factorySlot[T any] struct {
	value   T
	present bool
}

func factoryEmpty[T any]() *factorySlot[T] { return &factorySlot[T]{} }
func factoryPut[T any](slot *factorySlot[T], value T) *factorySlot[T] {
	slot.value, slot.present = value, true
	return slot
}
func factoryMap[T, U any](value T, apply func(T) U) *factorySlot[U] {
	return &factorySlot[U]{value: apply(value), present: true}
}
func factoryRead(slot *factorySlot[int64]) int64 {
	if slot.present {
		return slot.value
	}
	return -1
}
