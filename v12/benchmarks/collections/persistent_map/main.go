// PersistentMap benchmark, Go side: the same work as main.able on (1) a
// plain Go CHAMP hash trie with the stdlib's layout (datamap/nodemap
// bitmaps, separate key, value and child slices, a size per node and an
// owner edit for the builder) and the same hash (FNV-1a 64 over the key's
// eight bytes, most significant first), copying the nodes on the changed
// path with exact-size slices and changing builder-owned nodes in place, and
// (2) for reference Go's built-in map.
// Usage: go run main.go [n] [rounds]
package main

import (
	"fmt"
	"math/bits"
	"os"
	"strconv"
	"time"
)

// edit says who may change a node in place: the builder holding it while
// live. The frozen edit is never live.
type edit struct{ live bool }

var frozen = &edit{live: false}

type node struct {
	datamap uint32
	nodemap uint32
	keys    []int64
	values  []int64
	nodes   []*node
	size    int
	owner   *edit
}

type status struct{ added, removed bool }

const lastShift = 60

func empty() *node { return &node{owner: frozen} }

func hash(key int64) uint64 {
	h := uint64(14695981039346656037)
	v := uint64(key)
	for s := 56; s >= 0; s -= 8 {
		h ^= (v >> uint(s)) & 0xff
		h *= 1099511628211
	}
	return h
}

func bit(h uint64, shift int) uint32 { return 1 << ((h >> uint(shift)) & 31) }

func index(m, b uint32) int { return bits.OnesCount32(m & (b - 1)) }

func owned(n *node, e *edit) bool { return e.live && n.owner == e }

func cloneSlice[T any](items []T) []T {
	out := make([]T, len(items))
	copy(out, items)
	return out
}

// editable is n itself when e owns it, else a copy with its own slices that
// e owns.
func editable(n *node, e *edit) *node {
	if owned(n, e) {
		return n
	}
	return &node{datamap: n.datamap, nodemap: n.nodemap, keys: cloneSlice(n.keys), values: cloneSlice(n.values), nodes: cloneSlice(n.nodes), size: n.size, owner: e}
}

func inserted[T any](items []T, i int, v T) []T {
	out := make([]T, len(items)+1)
	copy(out, items[:i])
	out[i] = v
	copy(out[i+1:], items[i:])
	return out
}

func removed[T any](items []T, i int) []T {
	out := make([]T, len(items)-1)
	copy(out, items[:i])
	copy(out[i:], items[i+1:])
	return out
}

func insertInPlace[T any](items []T, i int, v T) []T {
	var zero T
	items = append(items, zero)
	copy(items[i+1:], items[i:len(items)-1])
	items[i] = v
	return items
}

func removeInPlace[T any](items []T, i int) []T {
	copy(items[i:], items[i+1:])
	var zero T
	items[len(items)-1] = zero
	return items[:len(items)-1]
}

// pair is a node of two different entries at shift.
func pair(k1, v1 int64, h1 uint64, k2, v2 int64, h2 uint64, shift int, e *edit) *node {
	keys := make([]int64, 0, 2)
	values := make([]int64, 0, 2)
	if shift > lastShift {
		return &node{keys: append(keys, k1, k2), values: append(values, v1, v2), size: 2, owner: e}
	}
	b1, b2 := bit(h1, shift), bit(h2, shift)
	if b1 == b2 {
		nodes := make([]*node, 0, 1)
		nodes = append(nodes, pair(k1, v1, h1, k2, v2, h2, shift+5, e))
		return &node{nodemap: b1, keys: keys, values: values, nodes: nodes, size: 2, owner: e}
	}
	if b1 < b2 {
		keys = append(keys, k1, k2)
		values = append(values, v1, v2)
	} else {
		keys = append(keys, k2, k1)
		values = append(values, v2, v1)
	}
	return &node{datamap: b1 | b2, keys: keys, values: values, size: 2, owner: e}
}

// entryAt finds key in the subtree of n, a node at shift.
func entryAt(n *node, h uint64, key int64, shift int) (int64, bool) {
	for {
		if shift > lastShift {
			for i, k := range n.keys {
				if k == key {
					return n.values[i], true
				}
			}
			return 0, false
		}
		b := bit(h, shift)
		if n.datamap&b != 0 {
			i := index(n.datamap, b)
			if n.keys[i] == key {
				return n.values[i], true
			}
			return 0, false
		}
		if n.nodemap&b == 0 {
			return 0, false
		}
		n = n.nodes[index(n.nodemap, b)]
		shift += 5
	}
}

func insert(n *node, h uint64, key, value int64, shift int, e *edit, st *status) *node {
	if shift > lastShift {
		return bucketInsert(n, key, value, e, st)
	}
	b := bit(h, shift)
	if n.datamap&b != 0 {
		i := index(n.datamap, b)
		current := n.keys[i]
		if current == key {
			if e.live {
				t := editable(n, e)
				t.values[i] = value
				return t
			}
			values := cloneSlice(n.values)
			values[i] = value
			return &node{datamap: n.datamap, nodemap: n.nodemap, keys: n.keys, values: values, nodes: n.nodes, size: n.size, owner: e}
		}
		st.added = true
		child := pair(current, n.values[i], hash(current), key, value, h, shift+5, e)
		slot := index(n.nodemap, b)
		if e.live {
			t := editable(n, e)
			t.keys = removeInPlace(t.keys, i)
			t.values = removeInPlace(t.values, i)
			t.nodes = insertInPlace(t.nodes, slot, child)
			t.datamap ^= b
			t.nodemap |= b
			t.size++
			return t
		}
		return &node{datamap: n.datamap ^ b, nodemap: n.nodemap | b, keys: removed(n.keys, i), values: removed(n.values, i), nodes: inserted(n.nodes, slot, child), size: n.size + 1, owner: e}
	}
	if n.nodemap&b != 0 {
		slot := index(n.nodemap, b)
		updated := insert(n.nodes[slot], h, key, value, shift+5, e, st)
		grown := 0
		if st.added {
			grown = 1
		}
		if e.live {
			t := editable(n, e)
			t.nodes[slot] = updated
			t.size += grown
			return t
		}
		nodes := cloneSlice(n.nodes)
		nodes[slot] = updated
		return &node{datamap: n.datamap, nodemap: n.nodemap, keys: n.keys, values: n.values, nodes: nodes, size: n.size + grown, owner: e}
	}
	st.added = true
	i := index(n.datamap, b)
	if e.live {
		t := editable(n, e)
		t.keys = insertInPlace(t.keys, i, key)
		t.values = insertInPlace(t.values, i, value)
		t.datamap |= b
		t.size++
		return t
	}
	return &node{datamap: n.datamap | b, nodemap: n.nodemap, keys: inserted(n.keys, i, key), values: inserted(n.values, i, value), nodes: n.nodes, size: n.size + 1, owner: e}
}

func bucketInsert(n *node, key, value int64, e *edit, st *status) *node {
	for i, k := range n.keys {
		if k == key {
			t := editable(n, e)
			t.values[i] = value
			return t
		}
	}
	st.added = true
	t := editable(n, e)
	t.keys = append(t.keys, key)
	t.values = append(t.values, value)
	t.size++
	return t
}

func isSingle(n *node) bool { return n.nodemap == 0 && len(n.keys) == 1 }

func remove(n *node, h uint64, key int64, shift int, e *edit, st *status) *node {
	if shift > lastShift {
		for i, k := range n.keys {
			if k == key {
				st.removed = true
				t := editable(n, e)
				t.keys = removeInPlace(t.keys, i)
				t.values = removeInPlace(t.values, i)
				t.size--
				return t
			}
		}
		return n
	}
	b := bit(h, shift)
	if n.datamap&b != 0 {
		i := index(n.datamap, b)
		if n.keys[i] != key {
			return n
		}
		st.removed = true
		if e.live {
			t := editable(n, e)
			t.keys = removeInPlace(t.keys, i)
			t.values = removeInPlace(t.values, i)
			t.datamap ^= b
			t.size--
			return t
		}
		return &node{datamap: n.datamap ^ b, nodemap: n.nodemap, keys: removed(n.keys, i), values: removed(n.values, i), nodes: n.nodes, size: n.size - 1, owner: e}
	}
	if n.nodemap&b == 0 {
		return n
	}
	slot := index(n.nodemap, b)
	updated := remove(n.nodes[slot], h, key, shift+5, e, st)
	if !st.removed {
		return n
	}
	if isSingle(updated) {
		// Pull the lone entry up into this node.
		i := index(n.datamap, b)
		mk, mv := updated.keys[0], updated.values[0]
		if e.live {
			t := editable(n, e)
			t.nodes = removeInPlace(t.nodes, slot)
			t.keys = insertInPlace(t.keys, i, mk)
			t.values = insertInPlace(t.values, i, mv)
			t.datamap |= b
			t.nodemap ^= b
			t.size--
			return t
		}
		return &node{datamap: n.datamap | b, nodemap: n.nodemap ^ b, keys: inserted(n.keys, i, mk), values: inserted(n.values, i, mv), nodes: removed(n.nodes, slot), size: n.size - 1, owner: e}
	}
	if e.live {
		t := editable(n, e)
		t.nodes[slot] = updated
		t.size--
		return t
	}
	nodes := cloneSlice(n.nodes)
	nodes[slot] = updated
	return &node{datamap: n.datamap, nodemap: n.nodemap, keys: n.keys, values: n.values, nodes: nodes, size: n.size - 1, owner: e}
}

func anyKey(n *node) (int64, bool) {
	for {
		if len(n.keys) > 0 {
			return n.keys[0], true
		}
		if len(n.nodes) == 0 {
			return 0, false
		}
		n = n.nodes[0]
	}
}

// parts is a node under construction, entries and children in bit order.
type parts struct {
	datamap, nodemap uint32
	keys, values     []int64
	nodes            []*node
	size             int
}

func (p *parts) addEntry(b uint32, key, value int64) {
	p.datamap |= b
	p.keys = append(p.keys, key)
	p.values = append(p.values, value)
	p.size++
}

func (p *parts) addChild(b uint32, child *node) {
	if child.size == 0 {
		return
	}
	if isSingle(child) {
		p.addEntry(b, child.keys[0], child.values[0])
		return
	}
	p.nodemap |= b
	p.nodes = append(p.nodes, child)
	p.size += child.size
}

func (p *parts) finish() *node {
	if p.size == 0 {
		return empty()
	}
	return &node{datamap: p.datamap, nodemap: p.nodemap, keys: p.keys, values: p.values, nodes: p.nodes, size: p.size, owner: frozen}
}

func lowestBit(b uint32) uint32 { return b & (^b + 1) }

func insertPicking(n *node, h uint64, key, value int64, shift int, pick func(a, b int64) int64, incomingLeft bool) *node {
	stored := value
	if existing, ok := entryAt(n, h, key, shift); ok {
		if incomingLeft {
			stored = pick(value, existing)
		} else {
			stored = pick(existing, value)
		}
	}
	return insert(n, h, key, stored, shift, frozen, &status{})
}

// union holds the entries of both subtrees; for a key in both,
// pick(left value, right value). Returns left itself when nothing changes.
func union(left, right *node, shift int, pick func(a, b int64) int64, pickIsOne bool) *node {
	if pickIsOne && left == right {
		return left
	}
	if right.size == 0 {
		return left
	}
	if left.size == 0 && pickIsOne {
		return right
	}
	if shift > lastShift {
		result := left
		for i, key := range right.keys {
			result = insertPicking(result, 0, key, right.values[i], shift, pick, false)
		}
		return result
	}
	var p parts
	changed := false
	remaining := left.datamap | left.nodemap | right.datamap | right.nodemap
	for remaining != 0 {
		b := lowestBit(remaining)
		remaining ^= b
		leftData := left.datamap&b != 0
		leftNode := left.nodemap&b != 0
		rightData := right.datamap&b != 0
		rightNode := right.nodemap&b != 0
		if leftData {
			i := index(left.datamap, b)
			key, value := left.keys[i], left.values[i]
			if rightData {
				j := index(right.datamap, b)
				otherKey, otherValue := right.keys[j], right.values[j]
				if key == otherKey {
					picked := pick(value, otherValue)
					if picked != value {
						changed = true
					}
					p.addEntry(b, key, picked)
				} else {
					changed = true
					p.addChild(b, pair(key, value, hash(key), otherKey, otherValue, hash(otherKey), shift+5, frozen))
				}
			} else if rightNode {
				changed = true
				other := right.nodes[index(right.nodemap, b)]
				p.addChild(b, insertPicking(other, hash(key), key, value, shift+5, pick, true))
			} else {
				p.addEntry(b, key, value)
			}
		} else if leftNode {
			child := left.nodes[index(left.nodemap, b)]
			merged := child
			if rightData {
				j := index(right.datamap, b)
				otherKey := right.keys[j]
				merged = insertPicking(child, hash(otherKey), otherKey, right.values[j], shift+5, pick, false)
			} else if rightNode {
				merged = union(child, right.nodes[index(right.nodemap, b)], shift+5, pick, pickIsOne)
			}
			if merged != child {
				changed = true
			}
			p.addChild(b, merged)
		} else if rightData {
			changed = true
			j := index(right.datamap, b)
			p.addEntry(b, right.keys[j], right.values[j])
		} else {
			changed = true
			p.addChild(b, right.nodes[index(right.nodemap, b)])
		}
	}
	if !changed {
		return left
	}
	return p.finish()
}

// Map is a persistent map: every update returns a new map.
type Map struct {
	root  *node
	count int
}

func NewMap() Map { return Map{root: empty()} }

func (m Map) Len() int { return m.count }

func (m Map) Get(key int64) (int64, bool) { return entryAt(m.root, hash(key), key, 0) }

func (m Map) Set(key, value int64) Map {
	st := status{}
	root := insert(m.root, hash(key), key, value, 0, frozen, &st)
	count := m.count
	if st.added {
		count++
	}
	return Map{root: root, count: count}
}

func (m Map) Remove(key int64) Map {
	st := status{}
	root := remove(m.root, hash(key), key, 0, frozen, &st)
	if !st.removed {
		return m
	}
	return Map{root: root, count: m.count - 1}
}

func (m Map) hashesLike(other Map) bool {
	key, ok := anyKey(other.root)
	return !ok || hash(key) == hash(key)
}

// Concat holds the entries of both maps; other's value wins.
func (m Map) Concat(other Map) Map {
	if !m.hashesLike(other) {
		panic("maps hash differently")
	}
	root := union(m.root, other.root, 0, func(_, theirs int64) int64 { return theirs }, true)
	return Map{root: root, count: root.size}
}

// Cursor walks the entries: a node's own entries, then its children.
type Cursor struct {
	path  []*node
	slots []int
	node  *node
	index int
}

func (m Map) Iterator() *Cursor {
	path := make([]*node, 0, 8)
	slots := make([]int, 0, 8)
	return &Cursor{path: append(path, m.root), slots: append(slots, 0), node: m.root}
}

func (c *Cursor) ready() bool {
	for {
		if c.index < len(c.node.keys) {
			return true
		}
		depth := len(c.path)
		if depth == 0 {
			return false
		}
		top := c.path[depth-1]
		slot := c.slots[depth-1]
		if slot < len(top.nodes) {
			c.slots[depth-1] = slot + 1
			child := top.nodes[slot]
			c.path = append(c.path, child)
			c.slots = append(c.slots, 0)
			c.node = child
			c.index = 0
		} else {
			c.path[depth-1] = nil
			c.path = c.path[:depth-1]
			c.slots = c.slots[:depth-1]
		}
	}
}

func (c *Cursor) Next() (key, value int64, ok bool) {
	if !c.ready() {
		return 0, 0, false
	}
	key, value = c.node.keys[c.index], c.node.values[c.index]
	c.index++
	return key, value, true
}

// Builder changes the nodes it owns in place.
type Builder struct {
	root  *node
	count int
	edit  *edit
}

func NewBuilder() *Builder { return &Builder{root: empty(), edit: &edit{live: true}} }

func (b *Builder) Set(key, value int64) {
	st := status{}
	b.root = insert(b.root, hash(key), key, value, 0, b.edit, &st)
	if st.added {
		b.count++
	}
}

func (b *Builder) Finish() Map {
	b.edit.live = false
	b.edit = &edit{live: true}
	return Map{root: b.root, count: b.count}
}

func randomKeys(count int, seed int64) []int64 {
	state := seed
	keys := make([]int64, 0, count)
	for i := 0; i < count; i++ {
		state = (state*1103515245 + 12345) % 2147483648
		keys = append(keys, state)
	}
	return keys
}

func ms(d time.Duration) int64 { return d.Milliseconds() }

func runPersistent(round int, keys, leftKeys, rightKeys []int64) {
	m := NewMap()
	t0 := time.Now()
	for i, k := range keys {
		m = m.Set(k, int64(i))
	}
	t1 := time.Now()
	var found int64
	for _, k := range keys {
		if v, ok := m.Get(k); ok {
			found += v
		}
	}
	t2 := time.Now()
	var walked int64
	it := m.Iterator()
	for _, v, ok := it.Next(); ok; _, v, ok = it.Next() {
		walked += v
	}
	t3 := time.Now()
	full := m
	for _, k := range keys {
		m = m.Remove(k)
	}
	t4 := time.Now()
	builder := NewBuilder()
	for i, k := range keys {
		builder.Set(k, int64(i))
	}
	built := builder.Finish()
	t5 := time.Now()
	left := NewMap()
	for _, k := range leftKeys {
		left = left.Set(k, k)
	}
	right := NewMap()
	for _, k := range rightKeys {
		right = right.Set(k, k)
	}
	t6 := time.Now()
	joined := left.Concat(right)
	t7 := time.Now()
	fmt.Printf("round %d persistent insert %d get %d iterate %d remove %d build %d union %d ms; check %d %d %d %d %d %d\n",
		round, ms(t1.Sub(t0)), ms(t2.Sub(t1)), ms(t3.Sub(t2)), ms(t4.Sub(t3)), ms(t5.Sub(t4)), ms(t7.Sub(t6)),
		found, walked, m.Len(), full.Len(), built.Len(), joined.Len())
}

func runMutable(round int, keys []int64) {
	m := make(map[int64]int64)
	t0 := time.Now()
	for i, k := range keys {
		m[k] = int64(i)
	}
	t1 := time.Now()
	var found int64
	for _, k := range keys {
		if v, ok := m[k]; ok {
			found += v
		}
	}
	t2 := time.Now()
	var walked int64
	for _, v := range m {
		walked += v
	}
	t3 := time.Now()
	// No remove phase, matching main.able.
	fmt.Printf("round %d hashmap insert %d get %d iterate %d ms; check %d %d %d\n",
		round, ms(t1.Sub(t0)), ms(t2.Sub(t1)), ms(t3.Sub(t2)), found, walked, len(m))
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
	keys := randomKeys(count, 42)
	// Two maps of 10^5 keys sharing 5 * 10^4.
	shared := randomKeys(150000, 7)
	leftKeys := shared[:100000:100000]
	rightKeys := shared[50000:]
	for r := 0; r < rounds; r++ {
		runPersistent(r, keys, leftKeys, rightKeys)
	}
	for r := 0; r < rounds; r++ {
		runMutable(r, keys)
	}
}
