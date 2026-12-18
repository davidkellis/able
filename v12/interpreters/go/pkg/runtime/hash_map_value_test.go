package runtime

import (
	"reflect"
	"testing"
)

func TestHashMapValueHashCandidatesTrackAppendRemoveAndClear(t *testing.T) {
	state := &HashMapValue{}
	for idx := 0; idx < 32; idx++ {
		state.AppendEntry(HashMapEntry{Hash: uint64(idx % 4)})
	}

	candidates, indexed := state.HashCandidates(2)
	if !indexed {
		t.Fatal("expected a large map to use its hash index")
	}
	if want := []int{2, 6, 10, 14, 18, 22, 26, 30}; !reflect.DeepEqual(candidates, want) {
		t.Fatalf("unexpected initial candidates: got %v want %v", candidates, want)
	}

	state.AppendEntry(HashMapEntry{Hash: 2})
	candidates, indexed = state.HashCandidates(2)
	if !indexed || candidates[len(candidates)-1] != 32 {
		t.Fatalf("append did not update active index: indexed=%v candidates=%v", indexed, candidates)
	}

	removed, ok := state.RemoveEntry(2)
	if !ok || removed.Hash != 2 {
		t.Fatalf("unexpected removal result: ok=%v entry=%#v", ok, removed)
	}
	candidates, indexed = state.HashCandidates(2)
	if want := []int{6, 10, 14, 18, 22, 26, 30, 32}; !indexed || !reflect.DeepEqual(candidates, want) {
		t.Fatalf("remove did not drop the removed position: got %v want %v", candidates, want)
	}
	if state.Len() != 32 || len(state.Entries) != 33 || !state.Entries[2].Removed {
		t.Fatalf("remove should leave a hole: len=%d entries=%d", state.Len(), len(state.Entries))
	}

	state.ClearEntries()
	if len(state.Entries) != 0 {
		t.Fatalf("clear retained %d logical entries", len(state.Entries))
	}
	if candidates, indexed = state.HashCandidates(2); indexed || candidates != nil {
		t.Fatalf("small cleared map should use linear mode: indexed=%v candidates=%v", indexed, candidates)
	}
}

func TestHashMapValueSmallMapStaysLinear(t *testing.T) {
	state := &HashMapValue{}
	for idx := 0; idx < hashMapLinearSearchLimit-1; idx++ {
		state.AppendEntry(HashMapEntry{Hash: uint64(idx)})
	}
	if candidates, indexed := state.HashCandidates(3); indexed || candidates != nil {
		t.Fatalf("small map unexpectedly built an index: indexed=%v candidates=%v", indexed, candidates)
	}
}

// Removing in insertion order leaves holes and compacts once they outnumber
// the live entries, keeping insertion order and the index consistent.
func TestHashMapValueRemoveCompactsHoles(t *testing.T) {
	state := &HashMapValue{}
	for idx := 0; idx < 40; idx++ {
		state.AppendEntry(HashMapEntry{Key: IntegerValue{}, Hash: uint64(idx)})
	}
	for idx := 0; idx < 21; idx++ {
		if _, ok := state.RemoveEntry(idx); !ok { // holes keep later positions
			t.Fatalf("remove %d failed", idx)
		}
	}
	if state.Len() != 19 {
		t.Fatalf("len = %d, want 19", state.Len())
	}
	if state.removed != 0 || len(state.Entries) != 19 {
		t.Fatalf("expected compaction: removed=%d entries=%d", state.removed, len(state.Entries))
	}
	for pos, entry := range state.Entries {
		if entry.Removed || entry.Hash != uint64(21+pos) {
			t.Fatalf("entry %d = %#v, want hash %d", pos, entry, 21+pos)
		}
	}
	if candidates, indexed := state.HashCandidates(30); !indexed || !reflect.DeepEqual(candidates, []int{9}) {
		t.Fatalf("index after compaction: %v %v", indexed, candidates)
	}
	// Removing the last entry trims it rather than leaving a hole.
	state.RemoveEntry(len(state.Entries) - 1)
	if len(state.Entries) != 18 || state.removed != 0 {
		t.Fatalf("trailing removal left a hole: entries=%d removed=%d", len(state.Entries), state.removed)
	}
}
