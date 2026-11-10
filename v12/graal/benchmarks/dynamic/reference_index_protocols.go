package main

type indexedBox struct{ value int64 }
type missingIndex struct{}

func (missingIndex) Error() string { return "missing" }

func indexedGet(value *indexedBox, key uint8) (int64, error) {
	if key == 255 {
		return 0, missingIndex{}
	}
	return value.value + int64(key), nil
}

func indexedSet(value *indexedBox, key uint8, rhs int64) error {
	if key == 255 {
		return missingIndex{}
	}
	value.value = rhs + int64(key)
	return nil
}
