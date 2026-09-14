package main

func makeWeight(bias, factor, twist int64) weightFunc {
	return func(node *treeNode, left, right, scale int64) (int64, *control) {
		value, failure := checkedMulI64(node.weight, factor)
		if failure != nil {
			return 0, failure
		}
		term, failure := checkedMulI64(int64(node.id), bias)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return 0, failure
		}
		term, failure = checkedMulI64(int64(node.depth), twist)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return 0, failure
		}
		term, failure = checkedMulI64(left, scale)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return 0, failure
		}
		scalePlusTwo, failure := checkedAddI64(scale, 2)
		if failure != nil {
			return 0, failure
		}
		term, failure = checkedMulI64(right, scalePlusTwo)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return 0, failure
		}
		term, failure = checkedMulI64(bias, twist)
		if failure != nil {
			return 0, failure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return 0, failure
		}
		return checkedRemI64(value, modulus)
	}
}

func makePruner(divisor, offset int64) pruneFunc {
	return func(node *treeNode, left, right int64) (bool, *control) {
		value, failure := checkedAddI64(int64(node.id), node.weight)
		if failure != nil {
			return false, failure
		}
		value, failure = checkedAddI64(value, left)
		if failure != nil {
			return false, failure
		}
		value, failure = checkedAddI64(value, right)
		if failure != nil {
			return false, failure
		}
		term, failure := checkedMulI64(int64(node.depth), offset)
		if failure != nil {
			return false, failure
		}
		value, failure = checkedAddI64(value, term)
		if failure != nil {
			return false, failure
		}
		value, failure = checkedRemI64(value, divisor)
		return value == 0, failure
	}
}

func nodeCount(levels int32) (int32, *control) {
	var count int32
	width := int32(1)
	var level int32
	for level < levels {
		var failure *control
		count, failure = checkedAddI32(count, width)
		if failure != nil {
			return 0, failure
		}
		width, failure = checkedMulI32(width, 2)
		if failure != nil {
			return 0, failure
		}
		level, failure = checkedAddI32(level, 1)
		if failure != nil {
			return 0, failure
		}
	}
	return count, nil
}

func buildTree(lane int64, levels int32) (*array[*treeNode], *control) {
	count, failure := nodeCount(levels)
	if failure != nil {
		return nil, failure
	}
	nodes, failure := arrayWithCapacity[*treeNode](count)
	if failure != nil {
		return nil, failure
	}
	var id, depth int32
	nextBoundary := int32(1)
	for id < count {
		if id >= nextBoundary {
			depth, failure = checkedAddI32(depth, 1)
			if failure != nil {
				return nil, failure
			}
			nextBoundary, failure = checkedMulI32(nextBoundary, 2)
			if failure != nil {
				return nil, failure
			}
			nextBoundary, failure = checkedAddI32(nextBoundary, 1)
			if failure != nil {
				return nil, failure
			}
		}
		left, failure := checkedMulI32(id, 2)
		if failure != nil {
			return nil, failure
		}
		left, failure = checkedAddI32(left, 1)
		if failure != nil {
			return nil, failure
		}
		right, failure := checkedAddI32(left, 1)
		if failure != nil {
			return nil, failure
		}
		if left >= count {
			left, right = -1, -1
		}

		weight, failure := checkedMulI64(int64(id), 97)
		if failure != nil {
			return nil, failure
		}
		term, failure := checkedMulI64(lane, 131)
		if failure != nil {
			return nil, failure
		}
		weight, failure = checkedAddI64(weight, term)
		if failure != nil {
			return nil, failure
		}
		idRem, failure := checkedRemI64(int64(id), 13)
		if failure != nil {
			return nil, failure
		}
		term, failure = checkedMulI64(idRem, 17)
		if failure != nil {
			return nil, failure
		}
		weight, failure = checkedAddI64(weight, term)
		if failure != nil {
			return nil, failure
		}
		term, failure = checkedMulI64(int64(depth), 23)
		if failure != nil {
			return nil, failure
		}
		weight, failure = checkedAddI64(weight, term)
		if failure != nil {
			return nil, failure
		}
		weight, failure = checkedAddI64(weight, 29)
		if failure != nil {
			return nil, failure
		}
		weight, failure = checkedRemI64(weight, 997)
		if failure != nil {
			return nil, failure
		}
		weight, failure = checkedAddI64(weight, 1)
		if failure != nil {
			return nil, failure
		}
		nodes.push(&treeNode{
			id: id, weight: weight, left: left, right: right, depth: depth,
		})
		id, failure = checkedAddI32(id, 1)
		if failure != nil {
			return nil, failure
		}
	}
	return nodes, nil
}

func foldTree(
	lane int64,
	levels int32,
	algebra foldAlgebra,
	weight weightFunc,
	prune pruneFunc,
) (*foldReport, *control) {
	nodes, failure := buildTree(lane, levels)
	if failure != nil {
		return nil, failure
	}
	values, failure := arrayWithCapacity[int64](nodes.len())
	if failure != nil {
		return nil, failure
	}
	var fill int32
	for fill < nodes.len() {
		values.push(0)
		fill, failure = checkedAddI32(fill, 1)
		if failure != nil {
			return nil, failure
		}
	}
	checksum, failure := checkedMulI64(lane, 71)
	if failure != nil {
		return nil, failure
	}
	checksum, failure = checkedAddI64(checksum, 19)
	if failure != nil {
		return nil, failure
	}
	state := &foldState{checksum: checksum}
	index, failure := checkedSubI32(nodes.len(), 1)
	if failure != nil {
		return nil, failure
	}
	for index >= 0 {
		node, readFailure := nodes.readSlot(index)
		if readFailure != nil {
			return nil, readFailure
		}
		var left, right int64
		if node.left >= 0 {
			left, readFailure = values.readSlot(node.left)
			if readFailure != nil {
				return nil, readFailure
			}
		}
		if node.right >= 0 {
			right, readFailure = values.readSlot(node.right)
			if readFailure != nil {
				return nil, readFailure
			}
		}
		step, combineFailure := algebra.combine(
			node, left, right, state, lane, weight, prune,
		)
		if combineFailure != nil {
			return nil, combineFailure
		}
		if writeFailure := values.writeSlot(index, step.value); writeFailure != nil {
			return nil, writeFailure
		}
		state = step.state
		index, failure = checkedSubI32(index, 1)
		if failure != nil {
			return nil, failure
		}
	}
	root, failure := values.readSlot(0)
	if failure != nil {
		return nil, failure
	}
	return state.report(lane, root), nil
}
