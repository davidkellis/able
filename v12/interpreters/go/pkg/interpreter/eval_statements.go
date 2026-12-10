package interpreter

import (
	"errors"
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

type blockFrame struct {
	env    *runtime.Environment
	index  int
	result runtime.Value
}

// A block re-entered while it is active (recursion inside a task) gets its own
// frame: depth counts the active evaluations of that block, outermost first,
// so a resumed task re-enters each level's frame in the same order.
type blockFrameKey struct {
	block *ast.BlockExpression
	depth int
}

func (i *Interpreter) acquireTreewalkerBlockScopeEnv(block *ast.BlockExpression, parent *runtime.Environment, scopeCapacity int) (*runtime.Environment, bool) {
	if i != nil && i.blockAllowsTransientRuntimeScopeCached(block) {
		return i.acquireTransientRuntimeScopeEnvWithCapacity(parent, scopeCapacity), true
	}
	return runtime.NewEnvironmentWithValueCapacity(parent, scopeCapacity), false
}

func (i *Interpreter) evaluateStatement(node ast.Statement, env *runtime.Environment) (result runtime.Value, err error) {
	state := i.stateFromEnv(env)
	defer func() {
		err = i.attachRuntimeContext(err, node, state)
	}()
	switch n := node.(type) {
	case *ast.UsingDeclaration:
		// Designations are lexical facts installed before evaluation.
		return runtime.NilValue{}, nil
	case ast.Expression:
		return i.evaluateExpression(n, env)
	case *ast.StructDefinition:
		return i.evaluateStructDefinition(n, env)
	case *ast.UnionDefinition:
		return i.evaluateUnionDefinition(n, env)
	case *ast.TypeAliasDefinition:
		if n.ID != nil {
			if n.ID.Name == "_" {
				return nil, errors.New("type alias name '_' is reserved")
			}
			alias := n
			if n.TargetType != nil {
				canonicalTarget := canonicalizeTypeExpression(n.TargetType, env, i.typeAliases)
				clone := *n
				clone.TargetType = canonicalTarget
				alias = &clone
			}
			i.setTypeAlias(n.ID.Name, alias)
		}
		return runtime.NilValue{}, nil
	case *ast.MethodsDefinition:
		return i.evaluateMethodsDefinition(n, env)
	case *ast.InterfaceDefinition:
		return i.evaluateInterfaceDefinition(n, env)
	case *ast.ImplementationDefinition:
		return i.evaluateImplementationDefinition(n, env, false)
	case *ast.FunctionDefinition:
		return i.evaluateFunctionDefinition(n, env)
	case *ast.WhileLoop:
		return i.evaluateWhileLoop(n, env)
	case *ast.ForLoop:
		return i.evaluateForLoop(n, env)
	case *ast.RaiseStatement:
		return i.evaluateRaiseStatement(n, env)
	case *ast.BreakStatement:
		return i.evaluateBreakStatement(n, env)
	case *ast.ContinueStatement:
		return i.evaluateContinueStatement(n, env)
	case *ast.ReturnStatement:
		return i.evaluateReturnStatement(n, env)
	case *ast.YieldStatement:
		gen := i.currentGenerator()
		if gen == nil {
			return nil, fmt.Errorf("yield may only appear inside iterator literal")
		}
		var value runtime.Value = runtime.NilValue{}
		if n.Expression != nil {
			val, err := i.evaluateExpression(n.Expression, env)
			if err != nil {
				return nil, err
			}
			value = val
		}
		if err := gen.emit(value); err != nil {
			return nil, err
		}
		return runtime.NilValue{}, nil
	case *ast.RethrowStatement:
		return i.evaluateRethrowStatement(n, env)
	case *ast.PackageStatement:
		return runtime.NilValue{}, nil
	case *ast.ImportStatement:
		return i.evaluateImportStatement(n, env)
	case *ast.ExportStatement:
		if err := i.evaluateModuleExports([]*ast.ExportStatement{n}, env); err != nil {
			return nil, err
		}
		return runtime.NilValue{}, nil
	case *ast.DynImportStatement:
		return i.evaluateDynImportStatement(n, env)
	case *ast.PreludeStatement:
		return runtime.NilValue{}, nil
	case *ast.ExternFunctionBody:
		return i.evaluateExternFunctionBody(n, env)
	default:
		return nil, fmt.Errorf("unsupported statement type: %s", n.NodeType())
	}
}

func (i *Interpreter) evaluateBlock(block *ast.BlockExpression, env *runtime.Environment) (runtime.Value, error) {
	return i.evaluateBlockWithTail(block, env, nil)
}

func (i *Interpreter) evaluateBlockWithTail(block *ast.BlockExpression, env *runtime.Environment, tail func(ast.Statement, *runtime.Environment) (runtime.Value, error)) (runtime.Value, error) {
	evaluate := func(index int, scope *runtime.Environment) (runtime.Value, error) {
		if tail != nil && index == len(block.Body)-1 {
			return tail(block.Body[index], scope)
		}
		return i.evaluateStatement(block.Body[index], scope)
	}
	payload := payloadFromState(i.runtimeDataFromEnv(env))
	scopeCapacity := blockLocalBindingCapacity(block)
	if payload == nil {
		scope, transient := i.acquireTreewalkerBlockScopeEnv(block, env, scopeCapacity)
		if transient {
			defer i.releaseTransientRuntimeScopeEnv(scope)
		}
		var result runtime.Value = runtime.VoidValue{}
		for index := range block.Body {
			val, err := evaluate(index, scope)
			if err != nil {
				return nil, err
			}
			result = val
		}
		return result, nil
	}

	state := i.stateFromEnv(env)
	if state == nil {
		return runtime.NilValue{}, fmt.Errorf("async evaluation state missing")
	}
	if state.blockFrames == nil {
		state.blockFrames = make(map[blockFrameKey]*blockFrame)
	}
	if state.blockDepths == nil {
		state.blockDepths = make(map[*ast.BlockExpression]int)
	}
	key := blockFrameKey{block: block, depth: state.blockDepths[block]}
	state.blockDepths[block] = key.depth + 1
	defer func() {
		if key.depth == 0 {
			delete(state.blockDepths, block)
		} else {
			state.blockDepths[block] = key.depth
		}
	}()
	frame := state.blockFrames[key]
	if frame == nil {
		frame = &blockFrame{
			env:    runtime.NewEnvironmentWithValueCapacity(env, scopeCapacity),
			index:  0,
			result: runtime.VoidValue{},
		}
		state.blockFrames[key] = frame
	}
	scope := frame.env
	if scope == nil {
		scope = runtime.NewEnvironmentWithValueCapacity(env, scopeCapacity)
		frame.env = scope
	}
	result := frame.result
	idx := frame.index
	for idx < len(block.Body) {
		val, err := evaluate(idx, scope)
		if err != nil {
			if errors.Is(err, errSerialYield) {
				nextIdx := idx
				if !payload.isAwaitBlocked() {
					nextIdx++
					result = runtime.VoidValue{}
				}
				frame.index = nextIdx
				frame.result = result
				return nil, err
			}
			delete(state.blockFrames, key)
			return nil, err
		}
		result = val
		idx++
	}
	delete(state.blockFrames, key)
	return result, nil
}

func (i *Interpreter) evaluateWhileLoop(loop *ast.WhileLoop, env *runtime.Environment) (runtime.Value, error) {
	// A condition that declares names binds them afresh on each iteration,
	// visible to the body only (spec 8.2.1).
	conditionBinds := expressionNeedsCurrentScopeBinding(loop.Condition)
	for {
		iterationEnv := env
		if conditionBinds {
			iterationEnv = runtime.NewEnvironment(env)
		}
		cond, err := i.evaluateCondition(loop.Condition, iterationEnv)
		if err != nil {
			return nil, err
		}
		if !i.isTruthy(cond) {
			return runtime.VoidValue{}, nil
		}
		if _, err := i.evaluateBlock(loop.Body, iterationEnv); err != nil {
			switch sig := err.(type) {
			case breakSignal:
				if sig.label != "" {
					return nil, sig
				}
				return sig.value, nil
			case continueSignal:
				if sig.label != "" {
					return nil, fmt.Errorf("Labeled continue not supported")
				}
				continue
			case raiseSignal:
				return nil, sig
			case returnSignal:
				return nil, sig
			default:
				return nil, err
			}
		}
	}
}

func (i *Interpreter) evaluateLoopExpression(loop *ast.LoopExpression, env *runtime.Environment) (runtime.Value, error) {
	if loop == nil || loop.Body == nil {
		return runtime.VoidValue{}, nil
	}
	for {
		_, err := i.evaluateBlock(loop.Body, env)
		if err != nil {
			switch sig := err.(type) {
			case breakSignal:
				if sig.label != "" {
					return nil, sig
				}
				return sig.value, nil
			case continueSignal:
				if sig.label != "" {
					return nil, fmt.Errorf("Labeled continue not supported")
				}
				continue
			case raiseSignal:
				return nil, sig
			case returnSignal:
				return nil, sig
			default:
				return nil, err
			}
		}
	}
}

func (i *Interpreter) evaluateRaiseStatement(stmt *ast.RaiseStatement, env *runtime.Environment) (runtime.Value, error) {
	val, err := i.evaluateExpression(stmt.Expression, env)
	if err != nil {
		return nil, err
	}
	errVal := i.makeErrorValue(val, env)
	return nil, raiseSignal{value: errVal}
}

func (i *Interpreter) evaluateReturnStatement(stmt *ast.ReturnStatement, env *runtime.Environment) (runtime.Value, error) {
	var result runtime.Value = runtime.VoidValue{}
	if stmt.Argument != nil {
		val, err := i.evaluateExpression(stmt.Argument, env)
		if err != nil {
			return nil, err
		}
		result = val
	}
	return nil, returnSignal{value: result, node: stmt}
}

func (i *Interpreter) evaluateForLoop(loop *ast.ForLoop, env *runtime.Environment) (runtime.Value, error) {
	iterable, err := i.evaluateExpression(loop.Iterable, env)
	if err != nil {
		return nil, err
	}
	baseEnv := runtime.NewEnvironment(env)
	switch it := iterable.(type) {
	case *runtime.IteratorValue:
		return i.iterateDynamicIterator(loop, baseEnv, it)
	default:
		iterator, err := i.resolveIteratorValue(iterable, env)
		if err != nil {
			return nil, err
		}
		return i.iterateDynamicIterator(loop, baseEnv, iterator)
	}
}

func (i *Interpreter) iterateDynamicIterator(loop *ast.ForLoop, baseEnv *runtime.Environment, iterator *runtime.IteratorValue) (value runtime.Value, err error) {
	if iterator == nil {
		return nil, fmt.Errorf("iterator is nil")
	}
	defer func() {
		if closeErr := iterator.CloseWithError(); closeErr != nil {
			value, err = nil, closeErr
		}
	}()
	for {
		value, done, err := iterator.Next()
		if err != nil {
			return nil, err
		}
		if done {
			return runtime.VoidValue{}, nil
		}
		val, continueLoop, err := i.runForLoopBody(loop, baseEnv, value)
		if err != nil {
			return nil, err
		}
		if !continueLoop {
			return val, nil
		}
	}
}

func (i *Interpreter) runForLoopBody(loop *ast.ForLoop, baseEnv *runtime.Environment, element runtime.Value) (runtime.Value, bool, error) {
	iterCapacity := patternBindingCapacity(loop.Pattern) + blockLocalBindingCapacity(loop.Body)
	iterEnv := runtime.NewEnvironmentWithValueCapacity(baseEnv, iterCapacity)
	if err := i.assignPatternForLoop(loop.Pattern, element, iterEnv); err != nil {
		return nil, false, err
	}
	val, err := i.evaluateBlock(loop.Body, iterEnv)
	if err != nil {
		switch sig := err.(type) {
		case breakSignal:
			if sig.label != "" {
				return nil, false, sig
			}
			return sig.value, false, nil
		case continueSignal:
			if sig.label != "" {
				return nil, false, fmt.Errorf("Labeled continue not supported")
			}
			return runtime.NilValue{}, true, nil
		case raiseSignal:
			return nil, false, sig
		case returnSignal:
			return nil, false, sig
		default:
			return nil, false, err
		}
	}
	return val, true, nil
}

func (i *Interpreter) resolveIteratorValue(iterable runtime.Value, env *runtime.Environment) (*runtime.IteratorValue, error) {
	ident := ast.NewIdentifier("iterator")
	if adapted, err := i.adaptIteratorValue(iterable, env); err != nil {
		return nil, err
	} else if adapted != nil {
		return adapted, nil
	}
	switch it := iterable.(type) {
	case *runtime.StructInstanceValue:
		member, err := i.structInstanceMember(it, ident, env, true)
		if err != nil {
			// In compiled no-bootstrap mode, fall back to compiled Iterable dispatch.
			// The resolved method has arity+1 (includes self), so call with [self].
			if i.interfaceMethodResolver != nil {
				if resolved, found := i.interfaceMethodResolver(it, "Iterable", "iterator"); found && resolved != nil {
					value, callErr := i.CallFunctionIn(resolved, []runtime.Value{it}, env)
					if callErr != nil {
						return nil, callErr
					}
					if adapted, adaptErr := i.adaptIteratorValue(value, env); adaptErr != nil {
						return nil, adaptErr
					} else if adapted != nil {
						return adapted, nil
					}
					if iterator, ok := value.(*runtime.IteratorValue); ok {
						return iterator, nil
					}
					return nil, fmt.Errorf("iterator() on %s did not return Iterator", iterable.Kind())
				}
			}
			return nil, err
		}
		value, err := i.CallFunctionIn(member, nil, env)
		if err != nil {
			return nil, err
		}
		if adapted, err := i.adaptIteratorValue(value, env); err != nil {
			return nil, err
		} else if adapted != nil {
			return adapted, nil
		}
		iterator, ok := value.(*runtime.IteratorValue)
		if !ok {
			return nil, fmt.Errorf("iterator() on %s did not return Iterator", iterable.Kind())
		}
		return iterator, nil
	case *runtime.InterfaceValue:
		member, err := i.interfaceMember(it, ident)
		if err != nil {
			return nil, err
		}
		value, err := i.CallFunctionIn(member, nil, env)
		if err != nil {
			return nil, err
		}
		if adapted, err := i.adaptIteratorValue(value, env); err != nil {
			return nil, err
		} else if adapted != nil {
			return adapted, nil
		}
		iterator, ok := value.(*runtime.IteratorValue)
		if !ok {
			return nil, fmt.Errorf("iterator() on %s did not return Iterator", iterable.Kind())
		}
		return iterator, nil
	default:
		member, err := i.memberAccessOnValueWithOptions(iterable, ident, env, true)
		if err == nil && member != nil {
			value, callErr := i.CallFunctionIn(member, nil, env)
			if callErr != nil {
				return nil, callErr
			}
			if adapted, err := i.adaptIteratorValue(value, env); err != nil {
				return nil, err
			} else if adapted != nil {
				return adapted, nil
			}
			if iterator, ok := value.(*runtime.IteratorValue); ok {
				return iterator, nil
			}
			return nil, fmt.Errorf("iterator() on %s did not return Iterator", iterable.Kind())
		}
		return nil, fmt.Errorf("for-loop iterable of kind %s is not Iterable", iterable.Kind())
	}
}

// ResolveIteratorValue exposes iterator resolution for compiled interop.
func (i *Interpreter) ResolveIteratorValue(iterable runtime.Value, env *runtime.Environment) (*runtime.IteratorValue, error) {
	if i == nil {
		return nil, fmt.Errorf("interpreter: nil interpreter")
	}
	return i.resolveIteratorValue(iterable, env)
}

func (i *Interpreter) adaptIteratorValue(candidate runtime.Value, env *runtime.Environment) (*runtime.IteratorValue, error) {
	if iter, ok := candidate.(*runtime.IteratorValue); ok && iter != nil {
		return iter, nil
	}
	if iface, ok := candidate.(*runtime.InterfaceValue); ok && iface != nil {
		return i.adaptIteratorValue(iface.Underlying, env)
	}
	if iface, ok := candidate.(runtime.InterfaceValue); ok {
		return i.adaptIteratorValue(iface.Underlying, env)
	}
	inst, ok := candidate.(*runtime.StructInstanceValue)
	if !ok || inst == nil {
		return nil, nil
	}
	// The `for` protocol uses the value's own Iterator impl. Generic code (an
	// Iterable default in able.core.iteration) iterates values whose types it
	// cannot name, so when its package cannot see the impl, look it up from
	// the program's package, whose import closure produced the value.
	lookupEnv := env
	nextVal, err := i.memberAccessOnValueWithOptions(inst, ast.NewIdentifier("next"), lookupEnv, true)
	if (err != nil || nextVal == nil) && env != nil {
		lookupEnv = nil
		nextVal, err = i.memberAccessOnValueWithOptions(inst, ast.NewIdentifier("next"), lookupEnv, true)
	}
	if err != nil || nextVal == nil {
		return nil, nil
	}
	var closeVal runtime.Value
	if closeCandidate, err := i.memberAccessOnValueWithOptions(inst, ast.NewIdentifier("close"), lookupEnv, true); err == nil {
		closeVal = closeCandidate
	}
	step := func() (runtime.Value, bool, error) {
		res, err := i.CallFunctionIn(nextVal, nil, env)
		if err != nil {
			return nil, true, err
		}
		if i.isIteratorEnd(res) {
			return runtime.IteratorEnd, true, nil
		}
		if res == nil {
			return runtime.NilValue{}, false, nil
		}
		return res, false, nil
	}
	var closer func() error
	if closeVal != nil {
		closer = func() error {
			_, err := i.CallFunctionIn(closeVal, nil, env)
			return err
		}
	}
	return runtime.NewIteratorValueFromHostDriver(runtime.IteratorHostDriver{Next: step, FinalizeErr: closer}, false), nil
}

func (i *Interpreter) isIteratorEnd(val runtime.Value) bool {
	if val == nil {
		return false
	}
	switch v := val.(type) {
	case runtime.IteratorEndValue:
		return true
	case *runtime.StructDefinitionValue:
		return v != nil && v.Node != nil && v.Node.ID != nil && isSingletonStructDef(v.Node) && v.Node.ID.Name == "IteratorEnd"
	case runtime.StructDefinitionValue:
		return v.Node != nil && v.Node.ID != nil && isSingletonStructDef(v.Node) && v.Node.ID.Name == "IteratorEnd"
	case *runtime.InterfaceValue:
		return i.isIteratorEnd(v.Underlying)
	case *runtime.StructInstanceValue:
		return v.Definition != nil && v.Definition.Node != nil && v.Definition.Node.ID != nil && v.Definition.Node.ID.Name == "IteratorEnd"
	default:
		return val.Kind() == runtime.KindIteratorEnd
	}
}

func (i *Interpreter) evaluateBreakStatement(stmt *ast.BreakStatement, env *runtime.Environment) (runtime.Value, error) {
	var val runtime.Value = runtime.NilValue{}
	if stmt.Value != nil {
		var err error
		val, err = i.evaluateExpression(stmt.Value, env)
		if err != nil {
			return nil, err
		}
	}
	label := ""
	if stmt.Label != nil {
		label = stmt.Label.Name
		state := i.stateFromEnv(env)
		if !state.hasBreakpoint(label) {
			return nil, fmt.Errorf("Unknown break label '%s'", label)
		}
	}
	return nil, breakSignal{label: label, value: val}
}

func (i *Interpreter) evaluateContinueStatement(stmt *ast.ContinueStatement, env *runtime.Environment) (runtime.Value, error) {
	label := ""
	if stmt.Label != nil {
		label = stmt.Label.Name
		return nil, fmt.Errorf("Labeled continue not supported")
	}
	return nil, continueSignal{label: label}
}
