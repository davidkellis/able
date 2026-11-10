package main

type methodMaker[T any] struct{ value T }
type methodPacket[T any] struct{ value T }

func methodTransform[T, U any](maker methodMaker[T], apply func(T) U) *methodPacket[U] {
	return &methodPacket[U]{value: apply(maker.value)}
}

func methodResultContext(n int64) int64 {
	packet := methodTransform(methodMaker[int64]{value: n}, func(value int64) int64 { return value + 1 })
	alias := packet
	alias.value++
	return packet.value + n
}
