package main

type qualifiedCell struct{ value int64 }

func qualifiedRead(value *qualifiedCell) int64          { return value.value }
func qualifiedCopy(value *qualifiedCell) *qualifiedCell { return value }
func qualifiedScale(value *qualifiedCell) int64         { return value.value * 2 }

// All constituent implementations and the default are statically known. Keep
// the shared mutation but allow Go to inline every concrete call.
func qualifiedComposites(n int64) int64 {
	cell := &qualifiedCell{value: n}
	copy := qualifiedCopy(cell)
	cell.value++
	return qualifiedRead(cell) + qualifiedRead(copy) + qualifiedScale(cell)
}
