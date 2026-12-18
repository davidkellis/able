package runtime

const hashMapLinearSearchLimit = 16

// Entries keeps insertion order. A removal leaves a hole (an entry marked
// Removed) instead of shifting the later entries, so it costs O(1) plus the
// key's hash bucket; the holes are compacted into a fresh array once they
// outnumber the live entries. A loop already ranging over the old array keeps
// it. Readers of Entries skip removed entries; Len counts the live ones.

// Len is the number of live entries.
func (v *HashMapValue) Len() int {
	if v == nil {
		return 0
	}
	return len(v.Entries) - v.removed
}

// HashCandidates returns entry positions with the requested hash once a map is
// large enough that maintaining an index is cheaper than scanning every entry.
// Key equality remains the caller's responsibility so hash collisions preserve
// Able's Eq semantics.
func (v *HashMapValue) HashCandidates(hash uint64) ([]int, bool) {
	if v == nil || len(v.Entries) < hashMapLinearSearchLimit {
		return nil, false
	}
	if v.hashIndex == nil || v.hashIndexEntries != len(v.Entries) {
		v.rebuildHashIndex()
	}
	return v.hashIndex[hash], true
}

func (v *HashMapValue) AppendEntry(entry HashMapEntry) {
	idx := len(v.Entries)
	v.Entries = append(v.Entries, entry)
	if v.hashIndex != nil && v.hashIndexEntries == idx {
		v.hashIndex[entry.Hash] = append(v.hashIndex[entry.Hash], idx)
		v.hashIndexEntries++
		return
	}
	v.hashIndex = nil
	v.hashIndexEntries = 0
}

func (v *HashMapValue) RemoveEntry(idx int) (HashMapEntry, bool) {
	if v == nil || idx < 0 || idx >= len(v.Entries) || v.Entries[idx].Removed {
		return HashMapEntry{}, false
	}
	removed := v.Entries[idx]
	v.Entries[idx] = HashMapEntry{Removed: true}
	v.removed++
	indexed := v.hashIndex != nil && v.hashIndexEntries == len(v.Entries)
	if indexed {
		v.unindex(removed.Hash, idx)
	} else {
		v.hashIndex = nil
		v.hashIndexEntries = 0
	}
	// Trailing holes are dropped at once; the index never lists them.
	for len(v.Entries) > 0 && v.Entries[len(v.Entries)-1].Removed {
		v.Entries = v.Entries[:len(v.Entries)-1]
		v.removed--
		if indexed {
			v.hashIndexEntries--
		}
	}
	if v.removed > len(v.Entries)-v.removed {
		v.compact()
	}
	return removed, true
}

func (v *HashMapValue) unindex(hash uint64, idx int) {
	bucket := v.hashIndex[hash]
	for pos, candidate := range bucket {
		if candidate == idx {
			bucket = append(bucket[:pos], bucket[pos+1:]...)
			break
		}
	}
	if len(bucket) == 0 {
		delete(v.hashIndex, hash)
		return
	}
	v.hashIndex[hash] = bucket
}

// compact copies the live entries into a fresh array.
func (v *HashMapValue) compact() {
	live := make([]HashMapEntry, 0, v.Len())
	for _, entry := range v.Entries {
		if !entry.Removed {
			live = append(live, entry)
		}
	}
	v.Entries = live
	v.removed = 0
	v.hashIndex = nil
	v.hashIndexEntries = 0
}

func (v *HashMapValue) ClearEntries() {
	if v == nil {
		return
	}
	v.Entries = v.Entries[:0]
	v.removed = 0
	v.hashIndex = nil
	v.hashIndexEntries = 0
}

func (v *HashMapValue) rebuildHashIndex() {
	index := make(map[uint64][]int, v.Len())
	for idx, entry := range v.Entries {
		if entry.Removed {
			continue
		}
		index[entry.Hash] = append(index[entry.Hash], idx)
	}
	v.hashIndex = index
	v.hashIndexEntries = len(v.Entries)
}
