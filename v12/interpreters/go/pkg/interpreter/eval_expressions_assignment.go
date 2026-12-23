package interpreter

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) evaluateAssignment(assign *ast.AssignmentExpression, env *runtime.Environment, soft bool) (runtime.Value, error) {
	value, err := i.evaluateExpression(assign.Right, env)
	if err != nil {
		return nil, err
	}
	if assign.Operator == ast.AssignmentAssign {
		if expected := i.assignmentDestinationType(assign.Left, env); expected != nil {
			value, err = i.assignmentTypedPatternValue(expected, value, env)
			if err != nil {
				return i.assignmentMatchFailure(err, soft || i.assignmentConversionIsSoft(assign.Left))
			}
		}
	}
	binaryOp, isCompound := binaryOpForAssignment(assign.Operator)

	switch lhs := assign.Left.(type) {
	case *ast.Identifier:
		switch assign.Operator {
		case ast.AssignmentDeclare:
			if env.HasInCurrentScope(lhs.Name) {
				return nil, fmt.Errorf(":= requires at least one new binding")
			}
			env.Define(lhs.Name, value)
			if i.currentPackage != "" && env.Parent() == i.global && !assign.IsPrivate {
				i.registerSymbol(lhs.Name, value)
			}
		case ast.AssignmentAssign:
			value, err = i.convertBindingAssignment(lhs.Name, value, env)
			if err != nil {
				return i.assignmentMatchFailure(err, soft)
			}
			if !env.AssignExisting(lhs.Name, value) {
				env.Define(lhs.Name, value)
				if i.currentPackage != "" && env.Parent() == i.global && !assign.IsPrivate {
					i.registerSymbol(lhs.Name, value)
				}
			}
			i.publishDynamicAssignment(env, lhs.Name, value)
		default:
			if !isCompound {
				return nil, fmt.Errorf("unsupported assignment operator %s", assign.Operator)
			}
			current, err := env.Get(lhs.Name)
			if err != nil {
				return nil, err
			}
			computed, err := applyBinaryOperator(i, binaryOp, current, value)
			if err != nil {
				return nil, err
			}
			computed, err = i.convertBindingAssignment(lhs.Name, computed, env)
			if err != nil {
				return i.assignmentMatchFailure(err, soft)
			}
			if err := env.Assign(lhs.Name, computed); err != nil {
				return nil, err
			}
			return computed, nil
		}
	case *ast.MemberAccessExpression:
		if lhs.Safe {
			return nil, fmt.Errorf("Cannot assign through safe navigation")
		}
		if assign.Operator == ast.AssignmentDeclare {
			return nil, fmt.Errorf("Cannot use := on member access")
		}
		target, err := i.evaluateExpression(lhs.Object, env)
		if err != nil {
			return nil, err
		}
		switch inst := target.(type) {
		case *runtime.StructInstanceValue:
			return assignStructMember(i, inst, lhs.Member, value, assign.Operator, binaryOp, isCompound, env)
		case *runtime.ArrayValue:
			arrayVal := inst
			switch member := lhs.Member.(type) {
			case *ast.IntegerLiteral:
				if member.Value == nil {
					return nil, fmt.Errorf("Array index out of bounds")
				}
				idx := int(member.Value.Int64())
				state, err := i.ensureArrayState(arrayVal, 0)
				if err != nil {
					return nil, err
				}
				if idx < 0 || idx >= len(state.Values) {
					return nil, fmt.Errorf("Array index out of bounds")
				}
				if assign.Operator == ast.AssignmentAssign {
					state.Values[idx] = value
					i.syncTrackedArrayWrite(arrayVal, state, idx, value)
					return value, nil
				}
				if !isCompound {
					return nil, fmt.Errorf("unsupported assignment operator %s", assign.Operator)
				}
				current := state.Values[idx]
				computed, err := applyBinaryOperator(i, binaryOp, current, value)
				if err != nil {
					return nil, err
				}
				state.Values[idx] = computed
				i.syncTrackedArrayWrite(arrayVal, state, idx, computed)
				return computed, nil
			case *ast.Identifier:
				if assign.Operator != ast.AssignmentAssign {
					return nil, fmt.Errorf("unsupported assignment operator %s", assign.Operator)
				}
				switch member.Name {
				case "storage_handle":
					if _, err := i.ensureArrayStateForMetadata(arrayVal, 0); err != nil {
						return nil, err
					}
					intVal, ok := value.(runtime.IntegerValue)
					if !ok {
						return nil, fmt.Errorf("array storage_handle must be an integer")
					}
					handle, fits := intVal.ToInt64()
					if !fits {
						return nil, fmt.Errorf("array storage_handle must be an integer")
					}
					if handle <= 0 {
						return nil, fmt.Errorf("array storage_handle must be positive")
					}
					prevHandle := arrayVal.Handle
					if prevHandle == 0 {
						prevHandle = arrayVal.TrackedHandle
					}
					newState, err := runtime.ArrayStoreEnsureHandle(handle, 0, 0)
					if err != nil {
						return nil, err
					}
					i.trackArrayValue(handle, arrayVal)
					arrayVal.Elements = newState.Values
					if handle == prevHandle {
						i.syncTrackedArrayState(arrayVal, newState)
					} else {
						i.syncArrayValues(handle, newState)
					}
					return value, nil
				case "length":
					state, err := i.ensureArrayStateForMetadata(arrayVal, 0)
					if err != nil {
						return nil, err
					}
					newLen, err := arrayIndexFromValue(value)
					if err != nil {
						return nil, raiseSignal{value: runtime.ErrorValue{Message: "array length must be a non-negative integer"}}
					}
					setArrayLength(state, newLen)
					i.syncArrayHandleLength(arrayVal.Handle, state)
					return value, nil
				case "capacity", "allocated":
					state, err := i.ensureArrayStateForMetadata(arrayVal, 0)
					if err != nil {
						return nil, err
					}
					newCap, err := arrayIndexFromValue(value)
					if err != nil {
						return nil, raiseSignal{value: runtime.ErrorValue{Message: "array capacity must be a non-negative integer"}}
					}
					if newCap < len(state.Values) {
						newCap = len(state.Values)
					}
					if ensureArrayCapacity(state, newCap) {
						// ensureArrayCapacity already sets capacity and sync handles reallocations
					} else if newCap > state.Capacity {
						state.Capacity = newCap
					}
					i.syncArrayHandleMetadata(arrayVal.Handle, state)
					return value, nil
				default:
					return nil, fmt.Errorf("Array has no member '%s'", member.Name)
				}
			default:
				return nil, fmt.Errorf("Array member assignment requires integer member")
			}
		default:
			return nil, fmt.Errorf("Member assignment requires struct or array")
		}
	case *ast.ImplicitMemberExpression:
		if assign.Operator == ast.AssignmentDeclare {
			if lhs.Member != nil {
				return nil, fmt.Errorf("Cannot use := on implicit member '#%s'", lhs.Member.Name)
			}
			return nil, fmt.Errorf("Cannot use := on implicit member")
		}
		state := i.stateFromEnv(env)
		receiver, ok := state.currentImplicitReceiver()
		if !ok || receiver == nil {
			if lhs.Member != nil {
				return nil, fmt.Errorf("Implicit member '#%s' used outside of function with implicit receiver", lhs.Member.Name)
			}
			return nil, fmt.Errorf("Implicit member used outside of function with implicit receiver")
		}
		switch inst := receiver.(type) {
		case *runtime.StructInstanceValue:
			return assignStructMember(i, inst, lhs.Member, value, assign.Operator, binaryOp, isCompound, env)
		default:
			return nil, fmt.Errorf("Implicit member assignments supported only on struct instances")
		}
	case *ast.IndexExpression:
		arrObj, err := i.evaluateExpression(lhs.Object, env)
		if err != nil {
			return nil, err
		}
		context := indexAssignmentContext{expected: i.assignmentDestinationType(lhs, env), env: env}
		if assign.Operator == ast.AssignmentAssign && context.expected == nil {
			value, context.converted, err = i.convertIndexValueForReceiver(arrObj, value, context)
			if err != nil {
				return nil, err
			}
		}
		idxVal, err := i.evaluateExpression(lhs.Index, env)
		if err != nil {
			return nil, err
		}
		return i.assignIndex(arrObj, idxVal, value, assign.Operator, binaryOp, isCompound, context)
	case ast.Pattern:
		if isCompound {
			return nil, fmt.Errorf("compound assignment not supported with patterns")
		}
		result, err := i.assignPatternExpression(lhs, value, env, assign.Operator, soft)
		if err != nil {
			return nil, err
		}
		return result, nil
	default:
		return nil, fmt.Errorf("unsupported assignment target %s", lhs.NodeType())
	}

	return value, nil
}

func (i *Interpreter) indexGet(obj runtime.Value, idxVal runtime.Value) (runtime.Value, error) {
	if method, err := i.findIndexMethod(obj, "get", "Index"); err != nil {
		return nil, err
	} else if method != nil {
		return i.callIndexMethod(method, obj, idxVal)
	}
	return i.indexGetWithoutMethod(obj, idxVal)
}

func (i *Interpreter) indexGetWithoutMethod(obj runtime.Value, idxVal runtime.Value) (runtime.Value, error) {
	arr, err := i.toArrayValue(obj)
	if err != nil {
		return nil, err
	}
	idx, err := indexFromValue(idxVal)
	if err != nil {
		return nil, err
	}
	state, err := i.ensureArrayState(arr, 0)
	if err != nil {
		return nil, err
	}
	if idx < 0 || idx >= len(state.Values) {
		return i.makeIndexErrorValue(idx, len(state.Values)), nil
	}
	val := state.Values[idx]
	if val == nil {
		return i.makeIndexErrorValue(idx, len(state.Values)), nil
	}
	return val, nil
}

func (i *Interpreter) assignIndex(obj runtime.Value, idxVal runtime.Value, value runtime.Value, op ast.AssignmentOperator, binaryOp string, isCompound bool, declared ...indexAssignmentContext) (runtime.Value, error) {
	if op == ast.AssignmentDeclare {
		return nil, fmt.Errorf("Cannot use := on index assignment")
	}
	if setMethod, err := i.findIndexMethod(obj, "set", "IndexMut"); err != nil {
		return nil, err
	} else if setMethod != nil {
		if op == ast.AssignmentAssign {
			value, err = i.convertIndexSetterValue(setMethod, obj, value, declared...)
			if err != nil {
				return i.assignmentMatchFailure(err, false)
			}
			setResult, err := i.callIndexMethod(setMethod, obj, idxVal, value)
			if err != nil {
				return nil, err
			}
			if isErrorResult(i, setResult) {
				return setResult, nil
			}
			return value, nil
		}
		if !isCompound {
			return nil, fmt.Errorf("unsupported assignment operator %s", op)
		}
		getMethod, err := i.findIndexMethod(obj, "get", "Index")
		if err != nil {
			return nil, err
		}
		if getMethod == nil {
			return nil, fmt.Errorf("Compound index assignment requires readable Index implementation")
		}
		current, err := i.callIndexMethod(getMethod, obj, idxVal)
		if err != nil {
			return nil, err
		}
		if isErrorResult(i, current) {
			return current, nil
		}
		computed, err := applyBinaryOperator(i, binaryOp, current, value)
		if err != nil {
			return nil, err
		}
		computed, err = i.convertIndexSetterValue(setMethod, obj, computed, declared...)
		if err != nil {
			return i.assignmentMatchFailure(err, false)
		}
		setResult, err := i.callIndexMethod(setMethod, obj, idxVal, computed)
		if err != nil {
			return nil, err
		}
		if isErrorResult(i, setResult) {
			return setResult, nil
		}
		return computed, nil
	}
	return i.assignIndexWithoutMethods(obj, idxVal, value, op, binaryOp, isCompound, declared...)
}

func (i *Interpreter) assignIndexWithoutMethods(obj runtime.Value, idxVal runtime.Value, value runtime.Value, op ast.AssignmentOperator, binaryOp string, isCompound bool, declared ...indexAssignmentContext) (runtime.Value, error) {
	if op == ast.AssignmentDeclare {
		return nil, fmt.Errorf("Cannot use := on index assignment")
	}
	arr, err := i.toArrayValue(obj)
	if err != nil {
		return nil, err
	}
	idx, err := indexFromValue(idxVal)
	if err != nil {
		return nil, err
	}
	state, err := i.ensureArrayState(arr, 0)
	if err != nil {
		return nil, err
	}
	if idx < 0 || idx >= len(state.Values) {
		return i.makeIndexErrorValue(idx, len(state.Values)), nil
	}
	if op == ast.AssignmentAssign {
		state.Values[idx] = value
		i.syncArrayValues(arr.Handle, state)
		return value, nil
	}
	if !isCompound {
		return nil, fmt.Errorf("unsupported assignment operator %s", op)
	}
	current := state.Values[idx]
	if current == nil {
		return i.makeIndexErrorValue(idx, len(state.Values)), nil
	}
	if isErrorResult(i, current) {
		return current, nil
	}
	computed, err := applyBinaryOperator(i, binaryOp, current, value)
	if err != nil {
		return nil, err
	}
	computed, err = i.convertIndexSetterValue(nil, obj, computed, declared...)
	if err != nil {
		return i.assignmentMatchFailure(err, false)
	}
	// The operator may mutate the array's storage or length. The setter uses
	// the same receiver/key values against the current storage, as IndexMut does.
	state, err = i.ensureArrayState(arr, 0)
	if err != nil {
		return nil, err
	}
	if idx < 0 || idx >= len(state.Values) {
		return i.makeIndexErrorValue(idx, len(state.Values)), nil
	}
	state.Values[idx] = computed
	i.syncArrayValues(arr.Handle, state)
	return computed, nil
}

func isErrorResult(i *Interpreter, value runtime.Value) bool {
	if value == nil {
		return false
	}
	if _, ok := asErrorValue(value); ok {
		return true
	}
	return i.matchesType(cachedSimpleTypeExpression("Error"), value)
}

// privateBindingNode reports a package-level `private` binding (spec 13.5),
// which stays out of its package's export registry.
func privateBindingNode(node ast.Node) bool {
	assignment, ok := node.(*ast.AssignmentExpression)
	return ok && assignment != nil && assignment.IsPrivate
}
