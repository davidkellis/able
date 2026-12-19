package graal

import (
	"encoding/binary"
	"testing"
)

func scratchTestFrame(first int) *gen {
	g := &gen{a: newAssembler(newConstPool()), tempBase: first}
	g.scratchInt = first + tempCount*2
	g.scratchRef, g.scratchObj = g.scratchInt+1, g.scratchInt+2
	g.totalSlots = g.scratchObj + 1
	g.planArithmeticScratch()
	g.planScratchInitializers()
	return g
}

func TestUnusedFunctionScratchHasNoBytecode(t *testing.T) {
	g := scratchTestFrame(0)
	a := g.a
	a.label("entry")
	a.retV()
	if _, err := a.finish(0x0009, "empty", "()V"); err != nil {
		t.Fatal(err)
	}
	if len(a.code) != 1 || a.code[0] != 0xb1 {
		t.Fatalf("empty method contains scratch code: %x", a.code)
	}
	for slot, typ := range a.frames[0].locals {
		if typ.kind != vtTop {
			t.Fatalf("unused slot %d has verification type %v", slot, typ)
		}
	}
}

// The prefix must precede every path, even if the first scratch store
// occurs in one arm. Check all bytecode-relative records after relocation.
func TestScratchPrefixPreservesSwitchAndBranchTargets(t *testing.T) {
	g := scratchTestFrame(256)
	a := g.a
	a.setSource(7)
	a.iconst(0)
	a.tableSwitch([]string{"store", "skip", "skip"}, "skip")
	a.label("store")
	a.lconst(1)
	a.lstore(g.tempBase)
	a.gotoLabel("read")
	a.label("skip")
	a.gotoWide("read")
	a.label("read")
	a.lload(g.tempBase)
	a.lreturn()
	before := len(a.code)
	if _, err := a.finish(0x0009, "choose", "()J"); err != nil {
		t.Fatal(err)
	}
	delta := len(a.code) - before
	// lconst_0, wide lstore 256, padding to a four-byte boundary.
	if delta != 8 || a.code[delta+1] != 0xaa || a.sourcePositions[0].pc != delta {
		t.Fatalf("bad scratch prefix: %x, source %v", a.code, a.sourcePositions)
	}
	for _, frame := range a.frames {
		locals := frame.locals[g.tempBase:]
		if locals[0].kind != vtLong || locals[1].kind != vtPad || locals[2].kind != vtTop {
			t.Fatalf("incorrect scratch types at %d: %v", frame.pc, locals)
		}
	}
	for _, p := range a.widePatches {
		if got := p.base + int(int32(binary.BigEndian.Uint32(a.code[p.operand:]))); got != a.labels[p.label] {
			t.Fatalf("wide target %d, want %d", got, a.labels[p.label])
		}
	}
	for _, p := range a.patches {
		if got := p.opPos + int(int16(binary.BigEndian.Uint16(a.code[p.opPos+1:]))); got != a.labels[p.label] {
			t.Fatalf("branch target %d, want %d", got, a.labels[p.label])
		}
	}
}

func TestScratchAcrossIteratorCleanup(t *testing.T) {
	source := `struct IteratorEnd {}
interface Iterator T { fn next(self: Self) -> T | IteratorEnd; fn close(self: Self) -> void }
struct Item { number: i32 }
struct Counter { current: i32 }
impl Iterator Item for Counter {
  fn next(self: Self) -> Item | IteratorEnd {
    if self.current >= 5 { return IteratorEnd {} }
    self.current += 1
    Item { number: self.current }
  }
  fn close(self: Self) -> void { print(self.current + 10) }
}
fn main() -> void {
  total := 0
  for item in Counter { current: 0 } {
    if item.number == 2 { continue }
    if item.number == 4 { break }
    total += item.number
  }
  print(total)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "iterator_scratch.able", source)); got != "14\n4\n" {
		t.Fatalf("iterator cleanup and sum: %q", got)
	}
}
