package ast

import (
	"runtime"
	"testing"
)

func TestNodeSetHoldsEveryNodeOnce(t *testing.T) {
	var nodes []Node
	for range 5000 {
		nodes = append(nodes, ID("x"))
	}
	for range 2 { // the second set uses the memory of the first
		set := new(nodeSet)
		for _, node := range nodes {
			if !set.add(node) {
				t.Fatal("a new node counts as seen")
			}
		}
		for _, node := range nodes {
			if set.add(node) {
				t.Fatal("a node is new twice")
			}
		}
		set.release()
	}
}

// A visitor that replaces nodes makes garbage whose memory new nodes reuse.
func TestWalkVisitsNodesThatReplaceOthers(t *testing.T) {
	block := &BlockExpression{}
	for range 3000 {
		block.Body = append(block.Body, ID("old"))
	}
	replaced := 0
	Walk(block, func(node Node) bool {
		if id, ok := node.(*Identifier); ok {
			if id.Name != "new" {
				t.Fatalf("visited %q", id.Name)
			}
			replaced++
			if at := replaced; at < len(block.Body) {
				block.Body[at] = ID("new")
			}
			if replaced%500 == 0 {
				runtime.GC()
			}
		} else if _, ok := node.(*BlockExpression); ok {
			block.Body[0] = ID("new")
		}
		return true
	})
	if replaced != len(block.Body) {
		t.Fatalf("visited %d of %d nodes", replaced, len(block.Body))
	}
}
