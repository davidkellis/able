// Vector benchmark, Go side: the same work as main.able on (1) a plain Go
// persistent vector with the stdlib's layout (a 32-way trie whose lowest
// branch level keeps its 32-element leaves in a slice of leaves, higher
// levels child nodes, plus a tail of up to 32 elements, and an owner edit for
// the builder) that copies the tail on push and the nodes and leaf on the
// changed path on set, and (2) for reference a Go slice.
// Usage: go run main.go [n] [rounds]
package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// edit says who may change a node in place: the builder holding it while
// live. The frozen edit is never live.
type edit struct{ live bool }

var frozen = &edit{live: false}

type node struct {
	nodes  []*node
	leaves [][]int64
	owner  *edit
}

// Vector is a persistent vector: every update returns a new vector.
type Vector struct {
	count int
	shift int
	root  *node
	tail  []int64
}

func newNode(e *edit) *node { return &node{owner: e} }

func NewVector() Vector { return Vector{shift: 5, root: newNode(frozen)} }

func tailOffset(count int) int {
	if count < 32 {
		return 0
	}
	return ((count - 1) >> 5) << 5
}

func leafAt(root *node, shift, index int) []int64 {
	n := root
	for level := shift; level > 5; level -= 5 {
		n = n.nodes[(index>>level)&31]
	}
	return n.leaves[(index>>5)&31]
}

// copyWith is a copy of items with room for extra more.
func copyWith[T any](items []T, extra int) []T {
	out := make([]T, len(items), len(items)+extra)
	copy(out, items)
	return out
}

func editable(n *node, e *edit) *node {
	if e.live && n.owner == e {
		return n
	}
	return &node{nodes: copyWith(n.nodes, 1), leaves: copyWith(n.leaves, 1), owner: e}
}

func newPath(level int, leaf []int64, e *edit) *node {
	n := newNode(e)
	if level == 5 {
		n.leaves = append(n.leaves, leaf)
	} else {
		n.nodes = append(n.nodes, newPath(level-5, leaf, e))
	}
	return n
}

func pushLeaf(level int, parent *node, last int, leaf []int64, e *edit) *node {
	n := editable(parent, e)
	if level == 5 {
		n.leaves = append(n.leaves, leaf)
		return n
	}
	slot := (last >> level) & 31
	if slot < len(n.nodes) {
		n.nodes[slot] = pushLeaf(level-5, n.nodes[slot], last, leaf, e)
	} else {
		n.nodes = append(n.nodes, newPath(level-5, leaf, e))
	}
	return n
}

func assoc(level int, n *node, index int, value int64, e *edit) *node {
	c := editable(n, e)
	if level == 5 {
		slot := (index >> 5) & 31
		// Leaves carry no owner, so even a builder copies the one it changes.
		updated := copyWith(c.leaves[slot], 0)
		updated[index&31] = value
		c.leaves[slot] = updated
	} else {
		slot := (index >> level) & 31
		c.nodes[slot] = assoc(level-5, c.nodes[slot], index, value, e)
	}
	return c
}

func grow(root *node, shift, count int, leaf []int64, e *edit) *node {
	if (count-32)>>5 >= 1<<shift {
		grown := newNode(e)
		grown.nodes = append(grown.nodes, root, newPath(shift, leaf, e))
		return grown
	}
	return pushLeaf(shift, root, count-1, leaf, e)
}

func (v Vector) Len() int { return v.count }

func (v Vector) Get(index int) (int64, bool) {
	if index < 0 || index >= v.count {
		return 0, false
	}
	offset := tailOffset(v.count)
	if index >= offset {
		return v.tail[index-offset], true
	}
	return leafAt(v.root, v.shift, index)[index&31], true
}

func (v Vector) Set(index int, value int64) Vector {
	if index < 0 || index >= v.count {
		return v
	}
	offset := tailOffset(v.count)
	if index >= offset {
		tail := copyWith(v.tail, 0)
		tail[index-offset] = value
		return Vector{count: v.count, shift: v.shift, root: v.root, tail: tail}
	}
	return Vector{count: v.count, shift: v.shift, root: assoc(v.shift, v.root, index, value, frozen), tail: v.tail}
}

func (v Vector) Push(value int64) Vector {
	if len(v.tail) < 32 {
		tail := copyWith(v.tail, 1)
		tail = append(tail, value)
		return Vector{count: v.count + 1, shift: v.shift, root: v.root, tail: tail}
	}
	root := grow(v.root, v.shift, v.count, v.tail, frozen)
	shift := v.shift
	if (v.count-32)>>5 >= 1<<v.shift {
		shift += 5
	}
	return Vector{count: v.count + 1, shift: shift, root: root, tail: []int64{value}}
}

// Iterator walks the vector a leaf at a time.
type Iterator struct {
	vector  Vector
	index   int
	leaf    []int64
	leafEnd int
}

func (v Vector) Iterator() *Iterator { return &Iterator{vector: v, leaf: v.tail} }

func (it *Iterator) Next() (int64, bool) {
	index := it.index
	if index >= it.leafEnd {
		if index >= it.vector.count {
			return 0, false
		}
		offset := tailOffset(it.vector.count)
		if index >= offset {
			it.leaf = it.vector.tail
			it.leafEnd = it.vector.count
		} else {
			it.leaf = leafAt(it.vector.root, it.vector.shift, index)
			it.leafEnd = index + 32
		}
	}
	it.index = index + 1
	return it.leaf[index&31], true
}

// Builder changes the nodes it owns in place.
type Builder struct {
	count int
	shift int
	root  *node
	tail  []int64
	edit  *edit
}

func NewBuilder() *Builder {
	return &Builder{shift: 5, root: newNode(frozen), tail: make([]int64, 0, 32), edit: &edit{live: true}}
}

func (b *Builder) Push(value int64) {
	if len(b.tail) == 32 {
		grows := (b.count-32)>>5 >= 1<<b.shift
		b.root = grow(b.root, b.shift, b.count, b.tail, b.edit)
		if grows {
			b.shift += 5
		}
		b.tail = make([]int64, 0, 32)
	}
	b.tail = append(b.tail, value)
	b.count++
}

func (b *Builder) Finish() Vector {
	b.edit.live = false
	b.edit = &edit{live: true}
	tail := b.tail
	b.tail = copyWith(tail, 32-len(tail))
	return Vector{count: b.count, shift: b.shift, root: b.root, tail: tail}
}

func randomIndexes(count, bound int, seed int64) []int {
	state := seed
	result := make([]int, 0, count)
	for i := 0; i < count; i++ {
		state = (state*1103515245 + 12345) % 2147483648
		result = append(result, int(state%int64(bound)))
	}
	return result
}

func ms(d time.Duration) int64 { return d.Milliseconds() }

func runPersistent(round, count int, probes []int) {
	vec := NewVector()
	t0 := time.Now()
	for i := 0; i < count; i++ {
		vec = vec.Push(int64(i))
	}
	t1 := time.Now()
	var found int64
	for _, p := range probes {
		if v, ok := vec.Get(p); ok {
			found += v
		}
	}
	t2 := time.Now()
	changed := vec
	for _, p := range probes {
		changed = changed.Set(p, 1)
	}
	t3 := time.Now()
	var walked int64
	it := changed.Iterator()
	for v, ok := it.Next(); ok; v, ok = it.Next() {
		walked += v
	}
	t4 := time.Now()
	builder := NewBuilder()
	for i := 0; i < count; i++ {
		builder.Push(int64(i))
	}
	built := builder.Finish()
	t5 := time.Now()
	fmt.Printf("round %d vector push %d get %d set %d iterate %d build %d ms; check %d %d %d %d\n",
		round, ms(t1.Sub(t0)), ms(t2.Sub(t1)), ms(t3.Sub(t2)), ms(t4.Sub(t3)), ms(t5.Sub(t4)),
		found, walked, vec.Len(), built.Len())
}

func runMutable(round, count int, probes []int) {
	var items []int64
	t0 := time.Now()
	for i := 0; i < count; i++ {
		items = append(items, int64(i))
	}
	t1 := time.Now()
	var found int64
	for _, p := range probes {
		found += items[p]
	}
	t2 := time.Now()
	for _, p := range probes {
		items[p] = 1
	}
	t3 := time.Now()
	var walked int64
	for _, v := range items {
		walked += v
	}
	t4 := time.Now()
	fmt.Printf("round %d array push %d get %d set %d iterate %d ms; check %d %d %d\n",
		round, ms(t1.Sub(t0)), ms(t2.Sub(t1)), ms(t3.Sub(t2)), ms(t4.Sub(t3)), found, walked, len(items))
}

func arg(index int, fallback int) int {
	if len(os.Args) > index {
		if v, err := strconv.Atoi(os.Args[index]); err == nil {
			return v
		}
	}
	return fallback
}

func main() {
	count := arg(1, 1000000)
	rounds := arg(2, 7)
	probes := randomIndexes(count, count, 42)
	for r := 0; r < rounds; r++ {
		runPersistent(r, count, probes)
	}
	for r := 0; r < rounds; r++ {
		runMutable(r, count, probes)
	}
}
