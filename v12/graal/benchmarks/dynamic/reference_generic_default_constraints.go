package main

type genericDefaultProduct struct{ value int64 }

func genericDefaultBuild(n int64) genericDefaultProduct {
	return genericDefaultProduct{value: n}
}

func genericDefaultInto[P any](n int64, build func(int64) P) P {
	return build(n)
}

func genericDefaultConstraints(n int64) int64 {
	var selected int64
	if n%2 == 0 {
		selected = n
	}
	return genericDefaultInto(selected, genericDefaultBuild).value + n
}
