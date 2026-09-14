package main

import "encoding/binary"

const (
	hashMapLinearSearchLimit = 16
	fnvOffset64              = 14695981039346656037
	fnvPrime64               = 1099511628211
)

type i64MapEntry struct {
	key   int64
	value int64
	hash  uint64
}

type i64Map struct {
	entries          []i64MapEntry
	hashIndex        map[uint64][]int
	hashIndexEntries int
}

func newI64Map(capacity int32) (*i64Map, *control) {
	if capacity < 0 {
		return nil, &control{
			kind:    controlIndex,
			message: "capacity must be a non-negative integer",
		}
	}
	return &i64Map{entries: make([]i64MapEntry, 0, int(capacity))}, nil
}

func hashI64(value int64) uint64 {
	var bytes [8]byte
	binary.BigEndian.PutUint64(bytes[:], uint64(value))
	hash := uint64(fnvOffset64)
	for _, current := range bytes {
		hash ^= uint64(current)
		hash *= fnvPrime64
	}
	return hash
}

func (values *i64Map) hashCandidates(hash uint64) ([]int, bool) {
	if len(values.entries) < hashMapLinearSearchLimit {
		return nil, false
	}
	if values.hashIndex == nil || values.hashIndexEntries != len(values.entries) {
		values.rebuildHashIndex()
	}
	return values.hashIndex[hash], true
}

func (values *i64Map) rebuildHashIndex() {
	index := make(map[uint64][]int, len(values.entries))
	for position, entry := range values.entries {
		index[entry.hash] = append(index[entry.hash], position)
	}
	values.hashIndex = index
	values.hashIndexEntries = len(values.entries)
}

func (values *i64Map) find(key int64, hash uint64) (int, bool) {
	if candidates, indexed := values.hashCandidates(hash); indexed {
		for _, position := range candidates {
			if values.entries[position].key == key {
				return position, true
			}
		}
		return -1, false
	}
	for position, entry := range values.entries {
		if entry.hash == hash && entry.key == key {
			return position, true
		}
	}
	return -1, false
}

func (values *i64Map) rawGet(key int64) (int64, bool) {
	position, found := values.find(key, hashI64(key))
	if !found {
		return 0, false
	}
	return values.entries[position].value, true
}

func (values *i64Map) rawSet(key, value int64) {
	hash := hashI64(key)
	if position, found := values.find(key, hash); found {
		values.entries[position] = i64MapEntry{key: key, value: value, hash: hash}
		return
	}
	position := len(values.entries)
	values.entries = append(values.entries, i64MapEntry{
		key:   key,
		value: value,
		hash:  hash,
	})
	if values.hashIndex != nil && values.hashIndexEntries == position {
		values.hashIndex[hash] = append(values.hashIndex[hash], position)
		values.hashIndexEntries++
		return
	}
	values.hashIndex = nil
	values.hashIndexEntries = 0
}

func mapCount(values *i64Map, key int64) int64 {
	value, found := values.rawGet(key)
	if !found {
		return 0
	}
	return value
}
