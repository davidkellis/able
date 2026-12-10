// PersistentSortedMap benchmark, Go side: the same work as main.able on (1)
// a plain Go persistent B+tree with the stdlib's layout (leaves of parallel
// key/value slices, branches of separators and children, 16 to 32 keys per
// node) that copies the nodes on the changed path and shares the rest, and
// (2) for reference Go's built-in map, sorting the keys for the ordered
// phases.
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

type PMap[K cmp.Ordered, V any] struct {
	root *node[K, V]
	size int
}

func NewPMap[K cmp.Ordered, V any]() *PMap[K, V] {
	return &PMap[K, V]{root: &node[K, V]{keys: []K{}, values: []V{}}}
}

func (m *PMap[K, V]) Get(key K) (V, bool) {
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

func replaced[T any](items []T, i int, v T) []T {
	out := make([]T, len(items))
	copy(out, items)
	out[i] = v
	return out
}

func joined[T any](a, b []T) []T {
	out := make([]T, 0, len(a)+len(b))
	return append(append(out, a...), b...)
}

func slice[T any](items []T, from, to int) []T {
	out := make([]T, to-from)
	copy(out, items[from:to])
	return out
}

func splitLeaf[K cmp.Ordered, V any](keys []K, values []V) *split[K, V] {
	half := len(keys) / 2
	right := &node[K, V]{keys: slice(keys, half, len(keys)), values: slice(values, half, len(values))}
	return &split[K, V]{left: &node[K, V]{keys: slice(keys, 0, half), values: slice(values, 0, half)}, key: right.keys[0], right: right}
}

func splitBranch[K cmp.Ordered, V any](keys []K, children []*node[K, V]) *split[K, V] {
	half := len(keys) / 2
	return &split[K, V]{
		left:  &node[K, V]{keys: slice(keys, 0, half), children: slice(children, 0, half+1)},
		key:   keys[half],
		right: &node[K, V]{keys: slice(keys, half+1, len(keys)), children: slice(children, half+1, len(children))},
	}
}

// Set returns a new map; m is unchanged.
func (m *PMap[K, V]) Set(key K, value V) *PMap[K, V] {
	n, s, added := pinsert(m.root, key, value)
	root := n
	if s != nil {
		root = &node[K, V]{keys: []K{s.key}, children: []*node[K, V]{s.left, s.right}}
	}
	size := m.size
	if added {
		size++
	}
	return &PMap[K, V]{root: root, size: size}
}

func pinsert[K cmp.Ordered, V any](n *node[K, V], key K, value V) (*node[K, V], *split[K, V], bool) {
	if n.leaf() {
		i := lowerBound(n.keys, key)
		if i < len(n.keys) && n.keys[i] == key {
			return &node[K, V]{keys: n.keys, values: replaced(n.values, i, value)}, nil, false
		}
		keys, values := inserted(n.keys, i, key), inserted(n.values, i, value)
		if len(keys) > nodeMax {
			return nil, splitLeaf(keys, values), true
		}
		return &node[K, V]{keys: keys, values: values}, nil, true
	}
	c := upperBound(n.keys, key)
	child, s, added := pinsert(n.children[c], key, value)
	if s == nil {
		return &node[K, V]{keys: n.keys, children: replaced(n.children, c, child)}, nil, added
	}
	keys := inserted(n.keys, c, s.key)
	children := inserted(replaced(n.children, c, s.left), c+1, s.right)
	if len(keys) > nodeMax {
		return nil, splitBranch(keys, children), true
	}
	return &node[K, V]{keys: keys, children: children}, nil, true
}

// Remove returns a new map without key; m is unchanged.
func (m *PMap[K, V]) Remove(key K) *PMap[K, V] {
	n := premove(m.root, key)
	if n == nil {
		return m
	}
	if !n.leaf() && len(n.keys) == 0 {
		n = n.children[0]
	}
	return &PMap[K, V]{root: n, size: m.size - 1}
}

func premove[K cmp.Ordered, V any](n *node[K, V], key K) *node[K, V] {
	if n.leaf() {
		i := lowerBound(n.keys, key)
		if i >= len(n.keys) || n.keys[i] != key {
			return nil
		}
		return &node[K, V]{keys: removed(n.keys, i), values: removed(n.values, i)}
	}
	c := upperBound(n.keys, key)
	child := premove(n.children[c], key)
	if child == nil {
		return nil
	}
	if len(child.keys) >= nodeMin {
		return &node[K, V]{keys: n.keys, children: replaced(n.children, c, child)}
	}
	return rebalanced(n, c, child)
}

// rebalanced is a copy of n with child c replaced by child, which fell below
// nodeMin: it borrows from or merges with a copied sibling.
func rebalanced[K cmp.Ordered, V any](n *node[K, V], c int, child *node[K, V]) *node[K, V] {
	if c > 0 && len(n.children[c-1].keys) > nodeMin {
		left := n.children[c-1]
		last := len(left.keys) - 1
		var nl, nc *node[K, V]
		if child.leaf() {
			nl = &node[K, V]{keys: slice(left.keys, 0, last), values: slice(left.values, 0, last)}
			nc = &node[K, V]{keys: inserted(child.keys, 0, left.keys[last]), values: inserted(child.values, 0, left.values[last])}
		} else {
			nl = &node[K, V]{keys: slice(left.keys, 0, last), children: slice(left.children, 0, last+1)}
			nc = &node[K, V]{keys: inserted(child.keys, 0, n.keys[c-1]), children: inserted(child.children, 0, left.children[last+1])}
		}
		children := replaced(n.children, c-1, nl)
		children[c] = nc
		return &node[K, V]{keys: replaced(n.keys, c-1, left.keys[last]), children: children}
	}
	if c+1 < len(n.children) && len(n.children[c+1].keys) > nodeMin {
		right := n.children[c+1]
		var nc, nr *node[K, V]
		var sep K
		if child.leaf() {
			nc = &node[K, V]{keys: inserted(child.keys, len(child.keys), right.keys[0]), values: inserted(child.values, len(child.values), right.values[0])}
			nr = &node[K, V]{keys: slice(right.keys, 1, len(right.keys)), values: slice(right.values, 1, len(right.values))}
			sep = right.keys[1]
		} else {
			nc = &node[K, V]{keys: inserted(child.keys, len(child.keys), n.keys[c]), children: inserted(child.children, len(child.children), right.children[0])}
			nr = &node[K, V]{keys: slice(right.keys, 1, len(right.keys)), children: slice(right.children, 1, len(right.children))}
			sep = right.keys[0]
		}
		children := replaced(n.children, c, nc)
		children[c+1] = nr
		return &node[K, V]{keys: replaced(n.keys, c, sep), children: children}
	}
	l, left, right := c-1, n.children[0], child
	if c == 0 {
		l, right = 0, n.children[1]
		left = child
	} else {
		left = n.children[c-1]
	}
	var merged *node[K, V]
	if left.leaf() {
		merged = &node[K, V]{keys: joined(left.keys, right.keys), values: joined(left.values, right.values)}
	} else {
		merged = &node[K, V]{keys: joined(inserted(left.keys, len(left.keys), n.keys[l]), right.keys), children: joined(left.children, right.children)}
	}
	children := removed(n.children, l+1)
	children[l] = merged
	return &node[K, V]{keys: removed(n.keys, l), children: children}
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

func (m *PMap[K, V]) cursorAt(key K, from bool) *Cursor[K, V] {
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

func (m *PMap[K, V]) Iterator() *Cursor[K, V] {
	var zero K
	return m.cursorAt(zero, false)
}

func (m *PMap[K, V]) Between(from, until K) *Cursor[K, V] {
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
	m := NewPMap[int32, int32]()
	t0 := time.Now()
	for i, k := range keys {
		m = m.Set(k, int32(i))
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
		m = m.Remove(k)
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
