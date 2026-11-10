package main

type contextualPacket[T any] struct{ value T }

func contextualTransform[T, U any](value T, apply func(T) U) *contextualPacket[U] {
	return &contextualPacket[U]{value: apply(value)}
}
