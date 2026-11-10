package main

type moduleCounter struct{ value int64 }

func moduleMake(value int64) *moduleCounter          { return &moduleCounter{value: value} }
func moduleIdentity[T any](value T) T                { return value }
func moduleRead(value *moduleCounter) int64          { return value.value }
func moduleAdjust(value *moduleCounter, delta int64) { value.value += delta }
