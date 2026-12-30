package ast

import (
	"fmt"
	"math/big"
	"slices"
)

// Copy returns a deep copy of the tree under root with the same types and
// spans. A node that root reaches along two paths is still one node in the
// copy.
func Copy[T Node](root T) T {
	c := copier{copies: map[Node]Node{}}
	return c.node(root).(T)
}

// CopyTree is Copy for a root that IsTree accepts; it is several times faster.
func CopyTree[T Node](root T) T {
	return (&copier{}).node(root).(T)
}

// IsTree reports whether no node is reachable from root along two paths.
func IsTree(root Node) bool {
	c := copier{copies: map[Node]Node{}}
	c.node(root)
	return !c.shared
}

// copier copies nodes with the generated fields method.
type copier struct {
	copies map[Node]Node // by original; nil when every node is reached once
	shared bool
}

func (c *copier) node(node Node) Node {
	if c.copies == nil {
		return c.fields(node)
	}
	if known, ok := c.copies[node]; ok {
		c.shared = true
		return known
	}
	copied := c.fields(node)
	c.copies[node] = copied
	return copied
}

func copyNode[T Node](c *copier, node T) T {
	if Node(node) == nil {
		return node
	}
	return c.node(node).(T)
}

func copyNodes[T Node](c *copier, nodes []T) []T {
	copied := slices.Clone(nodes)
	for i, node := range copied {
		copied[i] = copyNode(c, node)
	}
	return copied
}

// open copies a field of open type, which holds a node or a plain value.
func (c *copier) open(value any) any {
	switch value := value.(type) {
	case nil, bool, string, int, int64, float64:
		return value
	case Node:
		return c.node(value)
	}
	panic(fmt.Sprintf("ast: cannot copy a field that holds %T", value))
}

func copyInteger(value *big.Int) *big.Int {
	if value == nil {
		return nil
	}
	return new(big.Int).Set(value)
}
