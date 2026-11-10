package main

type inheritedCounter struct {
	value int64
}

func inheritedRead(value *inheritedCounter) int64                { return value.value }
func inheritedCopy(value *inheritedCounter) *inheritedCounter    { return value }
func inheritedEcho[T any](value *inheritedCounter, argument T) T { return argument }
func inheritedScore(value *inheritedCounter) int64               { return inheritedRead(value) + 1 }

// Concrete parent and child selections permit native inlining. The copied
// value preserves the alias across mutation, just as the captured Able view.
func inheritedImplementations(n int64) int64 {
	counter := &inheritedCounter{value: n}
	copied := inheritedCopy(counter)
	counter.value++
	return inheritedRead(copied) + inheritedScore(counter) + inheritedEcho(counter, n)
}
