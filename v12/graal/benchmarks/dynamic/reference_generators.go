package main

import "iter"

func generatorLinear(n int64) int64 {
	values := iter.Seq[int64](func(yield func(int64) bool) {
		if !yield(n) {
			return
		}
		if !yield(n + 1) {
			return
		}
		if !yield(n + 2) {
			return
		}
		yield(n + 3)
	})
	var total int64
	for value := range values {
		total += value
	}
	return total
}

func generatorVisit(n int64, yield func(int64) bool) {
	if !yield(n) {
		return
	}
	if !yield(n + 1) {
		return
	}
	if !yield(n + 2) {
		return
	}
	yield(n + 3)
}

func generatorCallback(n int64) int64 {
	values := iter.Seq[int64](func(yield func(int64) bool) { generatorVisit(n, yield) })
	var total int64
	for value := range values {
		total += value
	}
	return total
}
