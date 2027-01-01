package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const (
	openIteratorClass      = "able/prog/OpenIterator"
	openIterationOperation = "open_iteration"
	openIteratorOpen       = "__able_open_iterator"
	openIteratorNext       = "__able_open_iterator_next"
	openIteratorElement    = "__able_open_iterator_element"
	openIteratorClose      = "__able_open_iterator_close"
)

// scanOpenFor lowers a loop over a value whose type is known only at run time:
// the value supplies the iteration, and each element is again an open value.
func (g *gen) scanOpenFor(loop *ast.ForLoop) error {
	name := g.loopIteratorName()
	g.forLoops[loop] = forState{}
	iterator := ast.ID(name)
	call := func(operation string, arg ast.Expression) *ast.FunctionCall {
		return ast.NewFunctionCall(ast.ID(operation), []ast.Expression{arg}, nil, false)
	}
	finish := ast.NewBlockExpression([]ast.Statement{ast.NewBreakStatement(nil, ast.ID("void"))})
	guard := ast.NewIfExpression(ast.NewUnaryExpression(ast.UnaryOperatorNot, call(openIteratorNext, iterator)), finish, nil, nil)
	clauses := g.appendLoopMismatch([]*ast.MatchClause{ast.NewMatchClause(loop.Pattern, loop.Body, nil)}, loop, name)
	step := ast.NewMatchExpression(call(openIteratorElement, iterator), clauses)
	body := ast.NewLoopExpression(ast.NewBlockExpression([]ast.Statement{guard, step}))
	protected := ast.NewEnsureExpression(body, ast.NewBlockExpression([]ast.Statement{call(openIteratorClose, iterator)}))
	declare := ast.NewAssignmentExpression(ast.AssignmentDeclare, iterator, call(openIteratorOpen, loop.Iterable))
	block := ast.NewBlockExpression([]ast.Statement{declare, protected})
	ast.SetSpan(block, loop.Span())
	if err := g.scanStmt(declare); err != nil {
		return err
	}
	if err := g.scanStmts(body.Body.Body); err != nil {
		return err
	}
	return g.finishProtocolFor(loop, block, body, protected)
}

func openIteratorBridge(name string) scalarBridge {
	ret := dynamicValueType()
	switch name {
	case openIteratorNext:
		ret = boolType()
	case openIteratorClose:
		ret = valType{kind: kindVoid}
	}
	return scalarBridge{[]valType{dynamicValueType()}, ret, openIterationOperation}
}

func (g *gen) emitOpenIteration(call *ast.FunctionCall, bridge scalarBridge) (valType, error) {
	arg := call.Arguments[0]
	var typ valType
	var err error
	if g.inDynamicRealm() && g.directDynamicResult(arg) {
		typ, err = g.emitExpectedRaw(arg, fieldValueType())
	} else {
		typ, err = g.emitExpr(arg)
	}
	if err != nil {
		return valType{}, err
	}
	if err := g.emitSemanticValue(typ); err != nil {
		return valType{}, err
	}
	method := map[string]string{openIteratorOpen: "open", openIteratorNext: "next",
		openIteratorElement: "element", openIteratorClose: "close"}[call.Callee.(*ast.Identifier).Name]
	return g.emitKernelOperation(func() (valType, error) {
		g.a.invoke(0xb8, openIteratorClass, method, methodDesc([]valType{fieldValueType()}, bridge.ret), false)
		return bridge.ret, nil
	})
}

// iterationView names the implementations a value offers to an open loop.
type iterationView struct {
	native                bool
	iterator, next, close *callableCandidate
}

func (v iterationView) offered() bool { return v.native || v.iterator != nil || v.next != nil }

func (v iterationView) key() string {
	key := ""
	for _, method := range []*callableCandidate{v.iterator, v.next, v.close} {
		if method != nil {
			key += ":" + method.bound.iface.className + ":" + interfaceMethodJVM(method.bound.method)
		}
	}
	return key
}

// publish makes a nominal value's iteration known for its class: code of another
// package that handles the value need not see its implementations.
func (v iterationView) publish(class string, typ valType) []func(*assembler) {
	if typ.kind != kindStruct || !v.offered() {
		return nil
	}
	return []func(*assembler){func(a *assembler) {
		a.ldcClass(typ.class)
		a.ldcString(typeIdentity(typ))
		a.getstatic(class, "INSTANCE", "L"+class+";")
		a.invoke(0xb8, openIteratorClass, "provide", "(Ljava/lang/Class;Ljava/lang/String;L"+fieldValueClass+"$ValueView;)V", false)
	}}
}

func (g *gen) semanticIteration(typ valType) (iterationView, error) {
	switch typ.kind {
	case kindArray:
		return iterationView{native: typ.elem != nil}, nil
	case kindStruct:
		if _, ok := rangeElement(typ); ok {
			return iterationView{native: true}, nil
		}
	}
	if typ.kind != kindStruct && typ.kind != kindChannel && typ.kind != kindInterface {
		return iterationView{}, nil
	}
	if err := demandIteration(typ, g.structs); err != nil {
		return iterationView{}, nil // packing a value does not report its implementations' errors
	}
	var view iterationView
	for _, step := range []struct {
		method         **callableCandidate
		protocol, name string
	}{{&view.next, "Iterator", "next"}, {&view.close, "Iterator", "close"}, {&view.iterator, "Iterable", "iterator"}} {
		method, err := g.semanticProtocolValue(typ, step.protocol, step.name)
		if err != nil {
			return view, err
		}
		if method != nil {
			method.arguments = nil
			*step.method = method
		}
	}
	if view.next != nil {
		view.iterator = nil
	}
	return view, nil
}

// demandIteration applies the generic implementations a value iterates
// with, and no others: packing a value must not materialize unrelated proofs.
func demandIteration(typ valType, structs map[string]*structLayout) error {
	if typ.kind == kindInterface {
		return nil
	}
	previous := currentImplementationGoal
	currentImplementationGoal = &implementationGoal{value: implementationEligibilityKey(typ), class: "iteration",
		names: map[string]bool{"Iterable": true, "Iterator": true}}
	defer func() { currentImplementationGoal = previous }()
	return ensureInterfaceImpls(typ, structs)
}

func (g *gen) semanticIterationViews(pool *constPool, class string, typ valType, view iterationView) ([]methodInfo, error) {
	var methods []methodInfo
	add := func(name, desc string, slots int, body func(*assembler, *gen) error) error {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		a.noteLocal(1, fieldValueType().vinfo())
		if slots > 2 {
			a.noteLocal(2, vinfo{kind: vtLong})
		}
		context := g.callableConversionContext(a, slots)
		context.bindings, context.overlay, context.boxed, context.localVersions = nil, nil, nil, nil
		a.ldcString("")
		a.astore(context.scratchRef, "java/lang/String")
		if err := body(a, context); err != nil {
			return err
		}
		method, err := a.finish(0x0001, name, desc)
		methods = append(methods, method)
		return err
	}
	value := fieldValueType().descriptor()
	receiver := func(a *assembler, context *gen) {
		a.aload(1)
		a.invoke(0xb6, fieldValueClass, "capturedView", "()Ljava/lang/Object;", true)
		context.unbox(typ)
	}
	if view.native {
		elem := longType()
		if typ.elem != nil {
			elem = *typ.elem
		} else if bounds, ok := rangeElement(typ); ok {
			elem = bounds
		}
		if err := add("element", "("+value+"J)"+value, 4, func(a *assembler, context *gen) error {
			if typ.kind == kindArray {
				receiver(a, context)
				a.lload(2)
				a.invoke(0xb6, typ.class, "get", "(J)"+elem.descriptor(), true)
			} else {
				a.lload(2)
				if elem.character {
					a.invoke(0xb8, "able/prog/Numerics", "charAt", "(J)J", false)
				}
			}
			if err := context.emitSemanticValue(elem); err != nil {
				return err
			}
			a.areturn()
			return nil
		}); err != nil {
			return nil, err
		}
		if typ.kind == kindArray {
			err := add("count", "("+value+")J", 2, func(a *assembler, context *gen) error {
				receiver(a, context)
				context.emitArrayCount(typ.class)
				a.i2l()
				a.lreturn()
				return nil
			})
			if err != nil {
				return nil, err
			}
			err = add("tail", "("+value+"J)"+value, 5, func(a *assembler, context *gen) error {
				receiver(a, context)
				context.emitOpenArraySnapshot(typ.class)
				a.astore(4, typ.class)
				a.aload(4)
				a.lload(2)
				a.aload(4)
				a.invoke(0xb6, typ.class, "size", "()J", true)
				a.invoke(0xb6, typ.class, "slice", "(JJ)"+typ.descriptor(), true)
				if err := context.emitSemanticValue(typ); err != nil {
					return err
				}
				a.areturn()
				return nil
			})
			return methods, err
		}
		err := add("rangeBounds", "("+value+")[J", 2, func(a *assembler, context *gen) error {
			a.iconst(4)
			a.newPrimArray(11, "[J")
			for i, field := range []string{"start", "end", "inclusive", "step"} {
				a.dup()
				a.iconst(i)
				receiver(a, context)
				if err := context.getRangeField(typ, field); err != nil {
					return err
				}
				switch {
				case field == "inclusive":
					a.i2l()
				case elem.character && field != "step":
					a.invoke(0xb8, "able/prog/Numerics", "charPlace", "(J)J", false)
				}
				a.xastore(0x50, vinfo{kind: vtLong})
			}
			a.areturn()
			return nil
		})
		return methods, err
	}
	for _, step := range []struct {
		name   string
		method *callableCandidate
	}{{"iterator", view.iterator}, {"next", view.next}, {"close", view.close}} {
		if step.method == nil {
			continue
		}
		if err := add(step.name, "("+value+")"+value, 2, func(a *assembler, context *gen) error {
			receiver(a, context)
			result, err := context.emitProtocolMethod(step.method, typ, nil)
			if err != nil {
				return fmt.Errorf("open iteration of %s: %w", typeIdentity(typ), err)
			}
			if result.kind == kindVoid {
				a.aconstNull()
				a.checkcast(fieldValueClass)
			} else if err := context.emitSemanticValue(result); err != nil {
				return err
			} else if step.name == "next" {
				end, err := context.iteratorEndType(typ)
				if err != nil {
					return err
				}
				a.ldcString(typeIdentity(end))
				a.invoke(0xb8, openIteratorClass, "step", "("+value+"Ljava/lang/String;)"+value, false)
			}
			a.areturn()
			return nil
		}); err != nil {
			return nil, err
		}
	}
	if view.next != nil {
		a := newAssembler(pool)
		a.noteLocal(0, vinfo{kind: vtObject, class: class})
		a.iconst(1)
		a.ireturn()
		iterates, err := a.finish(0x0001, "iterates", "()Z")
		if err != nil {
			return nil, err
		}
		methods = append(methods, iterates)
	}
	return methods, nil
}
