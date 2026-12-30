package ast

import (
	"math/bits"
	"sync"
	"unsafe"
)

// nodeSet is a set of nodes that live as long as it does. A walk asks it
// about every node of a tree, which a map of interfaces makes the largest
// part of the walk.
type nodeSet struct {
	slots []nodeIdentity // open addressing; its length is a power of two
	count int
	small [16]nodeIdentity
}

// nodeIdentity is the type and the address of a node. A node and its first
// field can share an address. The set does not keep a node alive.
type nodeIdentity [2]uintptr

func (s *nodeSet) add(node Node) bool {
	identity := *(*nodeIdentity)(unsafe.Pointer(&node))
	if s.slots == nil {
		for i := range s.count {
			if s.small[i] == identity {
				return false
			}
		}
		if s.count < len(s.small) {
			s.small[s.count] = identity
			s.count++
			return true
		}
		s.grow(64)
		for _, known := range s.small {
			s.slots[s.slot(known)] = known
		}
	} else if s.count*2 >= len(s.slots) {
		old := s.slots
		s.grow(len(old) * 4)
		for _, known := range old {
			if known[1] != 0 {
				s.slots[s.slot(known)] = known
			}
		}
		nodeSlots.put(old)
	}
	at := s.slot(identity)
	if s.slots[at] == identity {
		return false
	}
	s.slots[at] = identity
	s.count++
	return true
}

func (s *nodeSet) grow(size int) { s.slots = nodeSlots.take(size) }

// release leaves the set's memory to later ones.
func (s *nodeSet) release() {
	nodeSlots.put(s.slots)
	s.slots, s.count = nil, 0
}

// nodeSlots has cleared slots by the logarithm of their number. A compiler
// walks each module some thirty times and very many small trees.
var nodeSlots slotPool

type slotPool struct {
	lock sync.Mutex
	free [21][][]nodeIdentity
}

func (p *slotPool) take(size int) []nodeIdentity {
	class := bits.Len(uint(size)) - 1
	if class < len(p.free) {
		p.lock.Lock()
		defer p.lock.Unlock()
		if last := len(p.free[class]) - 1; last >= 0 {
			slots := p.free[class][last]
			p.free[class] = p.free[class][:last]
			return slots
		}
	}
	return make([]nodeIdentity, size)
}

func (p *slotPool) put(slots []nodeIdentity) {
	class := bits.Len(uint(len(slots))) - 1
	if class < 0 || class >= len(p.free) {
		return
	}
	clear(slots)
	p.lock.Lock()
	defer p.lock.Unlock()
	if len(p.free[class]) < 8 {
		p.free[class] = append(p.free[class], slots)
	}
}

// slot is where identity is or belongs.
func (s *nodeSet) slot(identity nodeIdentity) int {
	const spread = 0x9e3779b97f4a7c15
	mask := uint64(len(s.slots) - 1)
	hash := (uint64(identity[1])>>3 ^ uint64(identity[0])<<20) * spread
	at := (hash >> 32) & mask
	for s.slots[at] != identity && s.slots[at][1] != 0 {
		at = (at + 1) & mask
	}
	return int(at)
}
