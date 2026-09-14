package semanticruntime

import "able/interpreter-go/internal/semanticabi"

// executionValue is private to the semantic bytecode executor. Canonical
// cells remain the only representation stored in the heap, globals, roots,
// and host boundaries. Wide integers may instead carry an arena handle while
// they remain in registers or move between semantic frames.
type executionValue struct {
	cell       semanticabi.Cell
	wideHandle uint64
	wideAux    uint32
}

func executionCell(cell semanticabi.Cell) executionValue {
	return executionValue{cell: cell}
}

func executionCells(cells []semanticabi.Cell) []executionValue {
	values := make([]executionValue, len(cells))
	for index, cell := range cells {
		values[index] = executionCell(cell)
	}
	return values
}

func executionWide(handle uint64, aux uint32) executionValue {
	return executionValue{wideHandle: handle, wideAux: aux}
}

func executionImmediate(tag, aux uint32, payload uint64) (executionValue, error) {
	cell, err := semanticabi.ImmediateCell(tag, aux, payload)
	if err != nil {
		return executionValue{}, err
	}
	return executionCell(cell), nil
}

func (value executionValue) isWide() bool {
	return value.wideHandle != 0
}

func (value executionValue) tag() uint32 {
	if value.isWide() {
		return semanticabi.TagKindInteger
	}
	return value.cell.Tag
}

func (value executionValue) aux() uint32 {
	if value.isWide() {
		return value.wideAux
	}
	return value.cell.Aux
}

func (value executionValue) payload() uint64 {
	if value.isWide() {
		return value.wideHandle
	}
	return value.cell.Payload
}
