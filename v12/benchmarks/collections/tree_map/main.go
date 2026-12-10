// TreeMap benchmark, Go side: the same work as main.able on (1) a plain Go
// B+tree with the stdlib TreeMap's layout (leaves of parallel key/value
// slices, branches of separators and children, 16 to 32 keys per node,
// rebalancing by copying siblings) and (2) for reference Go's built-in map,
// sorting the keys for the ordered phases.
// Usage: go run main.go [n] [rounds]
package main

import (
	"cmp"
	"fmt"
	"os"
	"sort"
	"strconv"
	"time"
)

const nodeMax = 32
const nodeMin = 16

type node[K cmp.Ordered, V any] struct {
	keys     []K
	values   []V // leaves only
	children []*node[K, V]
}

func (n *node[K, V]) leaf() bool { return n.children == nil }

type split[K cmp.Ordered, V any] struct {
	left  *node[K, V]
	key   K
	right *node[K, V]
}

type TreeMap[K cmp.Ordered, V any] struct {
	root *node[K, V]
	size int
}

func NewTreeMap[K cmp.Ordered, V any]() *TreeMap[K, V] {
	return &TreeMap[K, V]{root: &node[K, V]{keys: []K{}, values: []V{}}}
}

func lowerBound[K cmp.Ordered](keys []K, key K) int {
	low, high := 0, len(keys)
	for low < high {
		mid := (low + high) / 2
		if keys[mid] < key {
			low = mid + 1
		} else {
			high = mid
		}
	}
	return low
}

func upperBound[K cmp.Ordered](keys []K, key K) int {
	low, high := 0, len(keys)
	for low < high {
		mid := (low + high) / 2
		if keys[mid] > key {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return low
}

func (m *TreeMap[K, V]) Get(key K) (V, bool) {
	n := m.root
	for !n.leaf() {
		n = n.children[upperBound(n.keys, key)]
	}
	i := lowerBound(n.keys, key)
	if i < len(n.keys) && n.keys[i] == key {
		return n.values[i], true
	}
	var zero V
	return zero, false
}

func insertAt[T any](items []T, i int, v T) []T {
	var zero T
	items = append(items, zero)
	copy(items[i+1:], items[i:])
	items[i] = v
	return items
}

func removeAt[T any](items []T, i int) []T {
	copy(items[i:], items[i+1:])
	var zero T
	items[len(items)-1] = zero
	return items[:len(items)-1]
}

func cloneRange[T any](items []T, from, to int) []T {
	out := make([]T, to-from, nodeMax+2)
	copy(out, items[from:to])
	return out
}

func splitLeaf[K cmp.Ordered, V any](n *node[K, V]) *split[K, V] {
	half := len(n.keys) / 2
	right := &node[K, V]{keys: cloneRange(n.keys, half, len(n.keys)), values: cloneRange(n.values, half, len(n.values))}
	left := &node[K, V]{keys: cloneRange(n.keys, 0, half), values: cloneRange(n.values, 0, half)}
	return &split[K, V]{left: left, key: right.keys[0], right: right}
}

func splitBranch[K cmp.Ordered, V any](n *node[K, V]) *split[K, V] {
	half := len(n.keys) / 2
	left := &node[K, V]{keys: cloneRange(n.keys, 0, half), children: cloneRange(n.children, 0, half+1)}
	right := &node[K, V]{keys: cloneRange(n.keys, half+1, len(n.keys)), children: cloneRange(n.children, half+1, len(n.children))}
	return &split[K, V]{left: left, key: n.keys[half], right: right}
}

func (m *TreeMap[K, V]) Set(key K, value V) {
	if s := m.insert(m.root, key, value); s != nil {
		m.root = &node[K, V]{keys: []K{s.key}, children: []*node[K, V]{s.left, s.right}}
	}
}

func (m *TreeMap[K, V]) insert(n *node[K, V], key K, value V) *split[K, V] {
	if n.leaf() {
		i := lowerBound(n.keys, key)
		if i < len(n.keys) && n.keys[i] == key {
			n.values[i] = value
			return nil
		}
		n.keys = insertAt(n.keys, i, key)
		n.values = insertAt(n.values, i, value)
		m.size++
		if len(n.keys) > nodeMax {
			return splitLeaf(n)
		}
		return nil
	}
	c := upperBound(n.keys, key)
	s := m.insert(n.children[c], key, value)
	if s == nil {
		return nil
	}
	n.children[c] = s.left
	n.keys = insertAt(n.keys, c, s.key)
	n.children = insertAt(n.children, c+1, s.right)
	if len(n.keys) > nodeMax {
		return splitBranch(n)
	}
	return nil
}

func (m *TreeMap[K, V]) Remove(key K) (V, bool) {
	v, ok := m.remove(m.root, key)
	if !m.root.leaf() && len(m.root.keys) == 0 {
		m.root = m.root.children[0]
	}
	return v, ok
}

func (m *TreeMap[K, V]) remove(n *node[K, V], key K) (V, bool) {
	if n.leaf() {
		i := lowerBound(n.keys, key)
		if i >= len(n.keys) || n.keys[i] != key {
			var zero V
			return zero, false
		}
		v := n.values[i]
		n.keys = removeAt(n.keys, i)
		n.values = removeAt(n.values, i)
		m.size--
		return v, true
	}
	c := upperBound(n.keys, key)
	child := n.children[c]
	v, ok := m.remove(child, key)
	if ok && len(child.keys) < nodeMin {
		rebalance(n, c)
	}
	return v, ok
}

// rebalance fixes child c of n, which fell below nodeMin, by borrowing from
// or merging with a sibling (copying the siblings, as the Able tree does).
func rebalance[K cmp.Ordered, V any](n *node[K, V], c int) {
	child := n.children[c]
	if c > 0 && len(n.children[c-1].keys) > nodeMin {
		left := n.children[c-1]
		last := len(left.keys) - 1
		if child.leaf() {
			nl := &node[K, V]{keys: cloneRange(left.keys, 0, last), values: cloneRange(left.values, 0, last)}
			nc := &node[K, V]{keys: insertAt(cloneRange(child.keys, 0, len(child.keys)), 0, left.keys[last]), values: insertAt(cloneRange(child.values, 0, len(child.values)), 0, left.values[last])}
			n.children[c-1], n.children[c] = nl, nc
			n.keys[c-1] = nc.keys[0]
		} else {
			nl := &node[K, V]{keys: cloneRange(left.keys, 0, last), children: cloneRange(left.children, 0, last+1)}
			nc := &node[K, V]{keys: insertAt(cloneRange(child.keys, 0, len(child.keys)), 0, n.keys[c-1]), children: insertAt(cloneRange(child.children, 0, len(child.children)), 0, left.children[last+1])}
			n.children[c-1], n.children[c] = nl, nc
			n.keys[c-1] = left.keys[last]
		}
		return
	}
	if c+1 < len(n.children) && len(n.children[c+1].keys) > nodeMin {
		right := n.children[c+1]
		if child.leaf() {
			nc := &node[K, V]{keys: append(cloneRange(child.keys, 0, len(child.keys)), right.keys[0]), values: append(cloneRange(child.values, 0, len(child.values)), right.values[0])}
			nr := &node[K, V]{keys: cloneRange(right.keys, 1, len(right.keys)), values: cloneRange(right.values, 1, len(right.values))}
			n.children[c], n.children[c+1] = nc, nr
			n.keys[c] = nr.keys[0]
		} else {
			nc := &node[K, V]{keys: append(cloneRange(child.keys, 0, len(child.keys)), n.keys[c]), children: append(cloneRange(child.children, 0, len(child.children)), right.children[0])}
			nr := &node[K, V]{keys: cloneRange(right.keys, 1, len(right.keys)), children: cloneRange(right.children, 1, len(right.children))}
			n.children[c], n.children[c+1] = nc, nr
			n.keys[c] = right.keys[0]
		}
		return
	}
	l := c - 1
	if c == 0 {
		l = 0
	}
	left, right := n.children[l], n.children[l+1]
	var merged *node[K, V]
	if left.leaf() {
		merged = &node[K, V]{keys: append(cloneRange(left.keys, 0, len(left.keys)), right.keys...), values: append(cloneRange(left.values, 0, len(left.values)), right.values...)}
	} else {
		keys := append(cloneRange(left.keys, 0, len(left.keys)), n.keys[l])
		merged = &node[K, V]{keys: append(keys, right.keys...), children: append(cloneRange(left.children, 0, len(left.children)), right.children...)}
	}
	n.children[l] = merged
	n.children = removeAt(n.children, l+1)
	n.keys = removeAt(n.keys, l)
}

// Cursor walks entries in key order from a position, up to an optional limit.
type Cursor[K cmp.Ordered, V any] struct {
	path     []*node[K, V]
	slots    []int
	leaf     *node[K, V]
	index    int
	limit    K
	hasLimit bool
}

func (m *TreeMap[K, V]) cursorAt(key K, from bool) *Cursor[K, V] {
	c := &Cursor[K, V]{}
	n := m.root
	for !n.leaf() {
		i := 0
		if from {
			i = upperBound(n.keys, key)
		}
		c.path = append(c.path, n)
		c.slots = append(c.slots, i)
		n = n.children[i]
	}
	c.leaf = n
	if from {
		c.index = lowerBound(n.keys, key)
	}
	return c
}

func (c *Cursor[K, V]) nextLeaf() bool {
	for len(c.path) > 0 {
		d := len(c.path) - 1
		b := c.path[d]
		i := c.slots[d] + 1
		if i < len(b.children) {
			c.slots[d] = i
			n := b.children[i]
			for !n.leaf() {
				c.path = append(c.path, n)
				c.slots = append(c.slots, 0)
				n = n.children[0]
			}
			c.leaf, c.index = n, 0
			return true
		}
		c.path, c.slots = c.path[:d], c.slots[:d]
	}
	return false
}

// Next returns the next entry, or ok = false at the end or the limit.
func (c *Cursor[K, V]) Next() (k K, v V, ok bool) {
	for c.index >= len(c.leaf.keys) {
		if !c.nextLeaf() {
			return k, v, false
		}
	}
	k = c.leaf.keys[c.index]
	if c.hasLimit && k >= c.limit {
		return k, v, false
	}
	v = c.leaf.values[c.index]
	c.index++
	return k, v, true
}

func (m *TreeMap[K, V]) Iterator() *Cursor[K, V] {
	var zero K
	return m.cursorAt(zero, false)
}

func (m *TreeMap[K, V]) Between(from, until K) *Cursor[K, V] {
	c := m.cursorAt(from, true)
	c.limit, c.hasLimit = until, true
	return c
}

func randomKeys(count int, seed int64) []int32 {
	state := seed
	keys := make([]int32, 0, count)
	for i := 0; i < count; i++ {
		state = (state*1103515245 + 12345) % 2147483648
		keys = append(keys, int32(state))
	}
	return keys
}

func ms(d time.Duration) int64 { return d.Milliseconds() }

func stop(start, span int32) int32 {
	if start > 2147483647-span {
		return 2147483647
	}
	return start + span
}

func runTree(round int, keys, queries []int32, span int32) {
	m := NewTreeMap[int32, int32]()
	t0 := time.Now()
	for i, k := range keys {
		m.Set(k, int32(i))
	}
	t1 := time.Now()
	var found int64
	for _, k := range keys {
		if v, ok := m.Get(k); ok {
			found += int64(v)
		}
	}
	t2 := time.Now()
	var ordered int64
	previous := int32(-1)
	it := m.Iterator()
	for k, _, ok := it.Next(); ok; k, _, ok = it.Next() {
		if k <= previous {
			panic("out of order")
		}
		previous = k
		ordered += int64(k)
	}
	t3 := time.Now()
	var ranged int64
	for _, start := range queries {
		c := m.Between(start, stop(start, span))
		for _, v, ok := c.Next(); ok; _, v, ok = c.Next() {
			ranged += int64(v)
		}
	}
	t4 := time.Now()
	for _, k := range keys {
		m.Remove(k)
	}
	t5 := time.Now()
	fmt.Printf("round %d insert %d get %d iterate %d range %d remove %d ms; check %d %d %d %d\n",
		round, ms(t1.Sub(t0)), ms(t2.Sub(t1)), ms(t3.Sub(t2)), ms(t4.Sub(t3)), ms(t5.Sub(t4)), found, ordered, ranged, m.size)
}

// runBuiltin does the same work on map[int32]int32; the ordered phases sort
// the keys first (counted in their time) and search the sorted keys.
func runBuiltin(round int, keys, queries []int32, span int32) {
	m := make(map[int32]int32)
	t0 := time.Now()
	for i, k := range keys {
		m[k] = int32(i)
	}
	t1 := time.Now()
	var found int64
	for _, k := range keys {
		if v, ok := m[k]; ok {
			found += int64(v)
		}
	}
	t2 := time.Now()
	sorted := make([]int32, 0, len(m))
	for k := range m {
		sorted = append(sorted, k)
	}
	sort.Slice(sorted, func(a, b int) bool { return sorted[a] < sorted[b] })
	var ordered int64
	for _, k := range sorted {
		ordered += int64(k)
	}
	t3 := time.Now()
	var ranged int64
	for _, start := range queries {
		limit := stop(start, span)
		for i := sort.Search(len(sorted), func(i int) bool { return sorted[i] >= start }); i < len(sorted) && sorted[i] < limit; i++ {
			ranged += int64(m[sorted[i]])
		}
	}
	t4 := time.Now()
	for _, k := range keys {
		delete(m, k)
	}
	t5 := time.Now()
	fmt.Printf("builtin round %d insert %d get %d iterate+sort %d range %d remove %d ms; check %d %d %d %d\n",
		round, ms(t1.Sub(t0)), ms(t2.Sub(t1)), ms(t3.Sub(t2)), ms(t4.Sub(t3)), ms(t5.Sub(t4)), found, ordered, ranged, len(m))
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
	queries := randomKeys(10000, 7)
	span := int32(int64(2147483647) / int64(count) * 100)
	for r := 0; r < rounds; r++ {
		runTree(r, keys, queries, span)
	}
	for r := 0; r < rounds; r++ {
		runBuiltin(r, keys, queries, span)
	}
}
