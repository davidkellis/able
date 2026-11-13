// Matched Go program for v12/examples/benchmarks/binarytrees.able: one
// goroutine per depth (Able spawns a task each), results read in order.
package main

import (
	"bufio"
	"fmt"
	"os"
)

type node struct {
	left, right *node
}

type depthResult struct {
	iterations, depth, check int32
}

func parsePositive(text string) int32 {
	result := int32(0)
	for i := 0; i < len(text); i++ {
		b := text[i]
		if b < '0' || b > '9' {
			return 0
		}
		result = result*10 + int32(b-'0')
	}
	return result
}

func requestedDepth() int32 {
	if len(os.Args) > 1 {
		if depth := parsePositive(os.Args[1]); depth > 0 {
			return depth
		}
	}
	return 21
}

func makeTree(depth int32) *node {
	if depth <= 0 {
		return &node{}
	}
	return &node{left: makeTree(depth - 1), right: makeTree(depth - 1)}
}

func checkTree(n *node) int32 {
	if n.left == nil {
		return 1
	}
	rightCheck := int32(0)
	if n.right != nil {
		rightCheck = checkTree(n.right)
	}
	return 1 + checkTree(n.left) + rightCheck
}

func main() {
	n := requestedDepth()
	minDepth := int32(4)
	maxDepth := n
	if minDepth+2 > n {
		maxDepth = minDepth + 2
	}
	stretchDepth := maxDepth + 1
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	fmt.Fprintf(w, "stretch tree of depth %d\t check: %d\n", stretchDepth, checkTree(makeTree(stretchDepth)))
	longLived := makeTree(maxDepth)
	var handles []chan depthResult
	for depth := minDepth; depth <= maxDepth; depth += 2 {
		handle := make(chan depthResult, 1)
		handles = append(handles, handle)
		go func(workerDepth int32) {
			iterations := int32(1) << (maxDepth - workerDepth + minDepth)
			batchCheck := int32(0)
			for i := int32(1); i <= iterations; i++ {
				batchCheck += checkTree(makeTree(workerDepth))
			}
			handle <- depthResult{iterations, workerDepth, batchCheck}
		}(depth)
	}
	for _, handle := range handles {
		result := <-handle
		fmt.Fprintf(w, "%d\t trees of depth %d\t check: %d\n", result.iterations, result.depth, result.check)
	}
	fmt.Fprintf(w, "long lived tree of depth %d\t check: %d\n", maxDepth, checkTree(longLived))
}
