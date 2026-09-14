package main

const modulus int64 = 1_000_003

type treeNode struct {
	id     int32
	weight int64
	left   int32
	right  int32
	depth  int32
}

type foldState struct {
	nodes    int64
	kept     int64
	pruned   int64
	total    int64
	checksum int64
	maxDepth int32
}

type foldStep struct {
	state *foldState
	value int64
}

type foldReport struct {
	lane     int64
	nodes    int64
	kept     int64
	pruned   int64
	root     int64
	total    int64
	checksum int64
	maxDepth int32
}

type weightFunc func(*treeNode, int64, int64, int64) (int64, *control)
type pruneFunc func(*treeNode, int64, int64) (bool, *control)

type foldAlgebra interface {
	combine(
		*treeNode,
		int64,
		int64,
		*foldState,
		int64,
		weightFunc,
		pruneFunc,
	) (*foldStep, *control)
}

type additiveFold struct {
	scale int64
	salt  int64
}

type multiplicativeFold struct {
	scale int64
	salt  int64
}

func (node *treeNode) isLeaf() bool {
	return node.left < 0
}

func (node *treeNode) signature(lane int64) (int64, *control) {
	idTerm, failure := checkedMulI64(int64(node.id), 43)
	if failure != nil {
		return 0, failure
	}
	weightTerm, failure := checkedMulI64(node.weight, 17)
	if failure != nil {
		return 0, failure
	}
	value, failure := checkedAddI64(idTerm, weightTerm)
	if failure != nil {
		return 0, failure
	}
	depthTerm, failure := checkedMulI64(int64(node.depth), 29)
	if failure != nil {
		return 0, failure
	}
	value, failure = checkedAddI64(value, depthTerm)
	if failure != nil {
		return 0, failure
	}
	leafTerm := int64(47)
	if node.isLeaf() {
		leafTerm = 31
	}
	value, failure = checkedAddI64(value, leafTerm)
	if failure != nil {
		return 0, failure
	}
	laneTerm, failure := checkedMulI64(lane, 53)
	if failure != nil {
		return 0, failure
	}
	value, failure = checkedAddI64(value, laneTerm)
	if failure != nil {
		return 0, failure
	}
	return checkedRemI64(value, modulus)
}

func (state *foldState) record(
	node *treeNode,
	value int64,
	prunedNode bool,
	lane int64,
) (*foldState, *control) {
	nextTotal, failure := checkedAddI64(state.total, value)
	if failure != nil {
		return nil, failure
	}
	signature, failure := node.signature(lane)
	if failure != nil {
		return nil, failure
	}
	nextTotal, failure = checkedAddI64(nextTotal, signature)
	if failure != nil {
		return nil, failure
	}
	depthTerm, failure := checkedMulI64(int64(node.depth), 11)
	if failure != nil {
		return nil, failure
	}
	nextTotal, failure = checkedAddI64(nextTotal, depthTerm)
	if failure != nil {
		return nil, failure
	}
	nextTotal, failure = checkedRemI64(nextTotal, modulus)
	if failure != nil {
		return nil, failure
	}

	nextChecksum, failure := checkedMulI64(state.checksum, 131)
	if failure != nil {
		return nil, failure
	}
	term, failure := checkedMulI64(nextTotal, 7)
	if failure != nil {
		return nil, failure
	}
	nextChecksum, failure = checkedAddI64(nextChecksum, term)
	if failure != nil {
		return nil, failure
	}
	term, failure = checkedMulI64(value, 13)
	if failure != nil {
		return nil, failure
	}
	nextChecksum, failure = checkedAddI64(nextChecksum, term)
	if failure != nil {
		return nil, failure
	}
	term, failure = checkedMulI64(node.weight, 19)
	if failure != nil {
		return nil, failure
	}
	nextChecksum, failure = checkedAddI64(nextChecksum, term)
	if failure != nil {
		return nil, failure
	}
	term, failure = checkedMulI64(int64(node.id), 23)
	if failure != nil {
		return nil, failure
	}
	nextChecksum, failure = checkedAddI64(nextChecksum, term)
	if failure != nil {
		return nil, failure
	}
	nextChecksum, failure = checkedRemI64(nextChecksum, modulus)
	if failure != nil {
		return nil, failure
	}

	nextNodes, failure := checkedAddI64(state.nodes, 1)
	if failure != nil {
		return nil, failure
	}
	keptIncrement, prunedIncrement := int64(1), int64(0)
	if prunedNode {
		keptIncrement, prunedIncrement = 0, 1
	}
	nextKept, failure := checkedAddI64(state.kept, keptIncrement)
	if failure != nil {
		return nil, failure
	}
	nextPruned, failure := checkedAddI64(state.pruned, prunedIncrement)
	if failure != nil {
		return nil, failure
	}
	maxDepth := state.maxDepth
	if node.depth > maxDepth {
		maxDepth = node.depth
	}
	return &foldState{
		nodes: nextNodes, kept: nextKept, pruned: nextPruned,
		total: nextTotal, checksum: nextChecksum, maxDepth: maxDepth,
	}, nil
}

func (state *foldState) report(lane, root int64) *foldReport {
	return &foldReport{
		lane: lane, nodes: state.nodes, kept: state.kept, pruned: state.pruned,
		root: root, total: state.total, checksum: state.checksum,
		maxDepth: state.maxDepth,
	}
}

func (fold *additiveFold) combine(
	node *treeNode,
	left, right int64,
	state *foldState,
	lane int64,
	weight weightFunc,
	prune pruneFunc,
) (*foldStep, *control) {
	weighted, failure := weight(node, left, right, fold.scale)
	if failure != nil {
		return nil, failure
	}
	prunedNode, failure := prune(node, left, right)
	if failure != nil {
		return nil, failure
	}
	value := weighted
	if prunedNode {
		signature, signatureFailure := node.signature(lane)
		if signatureFailure != nil {
			return nil, signatureFailure
		}
		value, failure = checkedAddI64(value, signature)
		if failure != nil {
			return nil, failure
		}
		term, termFailure := checkedMulI64(fold.salt, 37)
		if termFailure != nil {
			return nil, termFailure
		}
		value, failure = checkedAddI64(value, term)
	} else {
		term, termFailure := checkedMulI64(left, 3)
		if termFailure != nil {
			return nil, termFailure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return nil, failure
		}
		term, termFailure = checkedMulI64(right, 5)
		if termFailure != nil {
			return nil, termFailure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return nil, failure
		}
		term, termFailure = checkedMulI64(fold.salt, 41)
		if termFailure != nil {
			return nil, termFailure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return nil, failure
		}
		term, termFailure = checkedMulI64(lane, 7)
		if termFailure != nil {
			return nil, termFailure
		}
		value, failure = checkedAddI64(value, term)
	}
	if failure != nil {
		return nil, failure
	}
	value, failure = checkedRemI64(value, modulus)
	if failure != nil {
		return nil, failure
	}
	nextState, failure := state.record(node, value, prunedNode, lane)
	if failure != nil {
		return nil, failure
	}
	return &foldStep{state: nextState, value: value}, nil
}

func (fold *multiplicativeFold) combine(
	node *treeNode,
	left, right int64,
	state *foldState,
	lane int64,
	weight weightFunc,
	prune pruneFunc,
) (*foldStep, *control) {
	weighted, failure := weight(node, left, right, fold.scale)
	if failure != nil {
		return nil, failure
	}
	prunedNode, failure := prune(node, left, right)
	if failure != nil {
		return nil, failure
	}
	leftPlusOne, failure := checkedAddI64(left, 1)
	if failure != nil {
		return nil, failure
	}
	rightPlusOne, failure := checkedAddI64(right, 1)
	if failure != nil {
		return nil, failure
	}
	product, failure := checkedMulI64(leftPlusOne, rightPlusOne)
	if failure != nil {
		return nil, failure
	}
	product, failure = checkedRemI64(product, modulus)
	if failure != nil {
		return nil, failure
	}

	value := weighted
	if prunedNode {
		term, termFailure := checkedMulI64(node.weight, fold.salt)
		if termFailure != nil {
			return nil, termFailure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return nil, failure
		}
		term, termFailure = checkedMulI64(lane, 59)
		if termFailure != nil {
			return nil, termFailure
		}
		value, failure = checkedAddI64(value, term)
	} else {
		value, failure = checkedAddI64(value, product)
		if failure != nil {
			return nil, failure
		}
		term, termFailure := checkedMulI64(left, fold.scale)
		if termFailure != nil {
			return nil, termFailure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return nil, failure
		}
		term, termFailure = checkedMulI64(right, fold.salt)
		if termFailure != nil {
			return nil, termFailure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return nil, failure
		}
		signature, signatureFailure := node.signature(lane)
		if signatureFailure != nil {
			return nil, signatureFailure
		}
		value, failure = checkedAddI64(value, signature)
	}
	if failure != nil {
		return nil, failure
	}
	value, failure = checkedRemI64(value, modulus)
	if failure != nil {
		return nil, failure
	}
	nextState, failure := state.record(node, value, prunedNode, lane)
	if failure != nil {
		return nil, failure
	}
	return &foldStep{state: nextState, value: value}, nil
}
