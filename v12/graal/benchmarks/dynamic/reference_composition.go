package main

type composedRead interface{ read() int64 }
type composedView interface {
	item() int64
	same() composedView
}
type composedCell struct{ value int64 }
type composedAdapter struct{ source composedRead }

func (value *composedCell) read() int64              { return value.value }
func (value composedAdapter) item() int64            { return value.source.read() }
func (value composedAdapter) same() composedView     { return value }
func composeSource(value *composedCell) composedRead { return value }
func composeView(value composedRead) composedView    { return composedAdapter{source: value} }
func interfaceComposition(n int64) int64 {
	cell := &composedCell{value: n}
	view := composeView(composeSource(cell))
	copy := view.same()
	cell.value++
	return view.item() + copy.item()
}
