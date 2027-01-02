package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

const (
	chanClass  = "able/prog/Chan"
	mutexClass = "able/prog/Mutex"
)

func channelType(elem valType) valType {
	copied := elem
	return valType{kind: kindChannel, class: chanClass, elem: &copied}
}

func mutexType() valType { return valType{kind: kindMutex, class: mutexClass} }

func prototypeImportsOnly(module *ast.Module) bool {
	if module == nil || len(module.Imports) == 0 {
		return false
	}
	for _, imp := range module.Imports {
		if !kernelConcurrencyImport(imp) && !awaitDefaultImport(imp) {
			return false
		}
	}
	return true
}

func awaitDefaultImport(imp *ast.ImportStatement) bool {
	if imp == nil || imp.IsWildcard || imp.Alias != nil || len(imp.Selectors) != 1 {
		return false
	}
	if joinPath(imp.PackagePath) != "able.concurrency" {
		return false
	}
	sel := imp.Selectors[0]
	return sel != nil && sel.Name != nil && sel.Alias == nil && sel.Name.Name == "Await"
}

func kernelConcurrencyImport(imp *ast.ImportStatement) bool {
	if imp == nil || imp.IsWildcard || imp.Alias != nil || len(imp.Selectors) == 0 {
		return false
	}
	if joinPath(imp.PackagePath) != "able.kernel" {
		return false
	}
	for _, sel := range imp.Selectors {
		if sel == nil || sel.Name == nil {
			return false
		}
		switch sel.Name.Name {
		case "Channel", "Mutex":
		default:
			return false
		}
	}
	return true
}

func checkSourceImports(module *ast.Module) error {
	if module == nil || len(module.Imports) == 0 {
		return nil
	}
	if prototypeImportsOnly(module) {
		return nil
	}
	return fmt.Errorf("imports are outside this prototype")
}

func (g *gen) channelElemFor(id *ast.Identifier, rhs ast.Expression) (valType, *ast.MemberAccessExpression, bool, error) {
	call, ok := rhs.(*ast.FunctionCall)
	if !ok {
		return valType{}, nil, false, nil
	}
	mem, ok := call.Callee.(*ast.MemberAccessExpression)
	if !ok {
		return valType{}, nil, false, nil
	}
	member, _ := mem.Member.(*ast.Identifier)
	if member == nil || g.syncConstructorKind(mem) != kindChannel || member.Name != "new" {
		return valType{}, nil, false, nil
	}
	binding := id.Name
	if context, found := g.returnedBindings[binding]; found {
		if channel, found := contextualChannelType(context); found {
			return *channel.elem, mem, true, nil
		}
	}
	if context, found := g.laterUseContext(id); found { // the checker has seen all uses
		if channel, found := contextualChannelType(context); found {
			return *channel.elem, mem, true, nil
		}
	}
	elem, err := g.findSendElem(binding)
	if err != nil {
		return valType{}, nil, true, err
	}
	return elem, mem, true, nil
}

func (g *gen) findSendElem(binding string) (valType, error) {
	if g.fn == nil || g.fn.fn == nil || g.fn.fn.Body == nil {
		return valType{}, fmt.Errorf("Channel.new needs a send")
	}
	var found valType
	var have bool
	var walkExpr func(ast.Expression) error
	var walkStmts func([]ast.Statement) error
	walkExpr = func(expr ast.Expression) error {
		if expr == nil {
			return nil
		}
		if spawn, ok := expr.(*ast.SpawnExpression); ok {
			return walkExpr(spawn.Expression)
		}
		if block, ok := expr.(*ast.BlockExpression); ok {
			return walkStmts(block.Body)
		}
		if ensured, ok := expr.(*ast.EnsureExpression); ok {
			return walkExpr(ensured.TryExpression)
		}
		if await, ok := expr.(*ast.AwaitExpression); ok {
			return walkExpr(await.Expression)
		}
		if list, ok := expr.(*ast.ArrayLiteral); ok {
			for _, element := range list.Elements {
				if err := walkExpr(element); err != nil {
					return err
				}
			}
			return nil
		}
		call, ok := expr.(*ast.FunctionCall)
		if !ok {
			return nil
		}
		mem, ok := call.Callee.(*ast.MemberAccessExpression)
		if !ok {
			return nil
		}
		obj, _ := mem.Object.(*ast.Identifier)
		member, _ := mem.Member.(*ast.Identifier)
		if obj == nil || member == nil || obj.Name != binding {
			return nil
		}
		if (member.Name == "send" || member.Name == "try_send") && len(call.Arguments) >= 1 {
			typ, err := g.inferType(call.Arguments[0])
			if err != nil {
				return err
			}
			if have && !typ.same(found) {
				return g.fail(call, "channel %s sends must share one type", binding)
			}
			found = typ
			have = true
		}
		for _, arg := range call.Arguments {
			if err := walkExpr(arg); err != nil {
				return err
			}
		}
		return nil
	}
	walkStmts = func(stmts []ast.Statement) error {
		for _, stmt := range stmts {
			switch n := stmt.(type) {
			case *ast.AssignmentExpression:
				if err := walkExpr(n.Right); err != nil {
					return err
				}
			case *ast.IfExpression:
				if err := walkExpr(n.IfCondition); err != nil {
					return err
				}
				if n.IfBody != nil {
					if err := walkStmts(n.IfBody.Body); err != nil {
						return err
					}
				}
				for _, clause := range n.ElseIfClauses {
					if err := walkExpr(clause.Condition); err != nil {
						return err
					}
					if clause.Body != nil {
						if err := walkStmts(clause.Body.Body); err != nil {
							return err
						}
					}
				}
				if n.ElseBody != nil {
					if err := walkStmts(n.ElseBody.Body); err != nil {
						return err
					}
				}
			case *ast.BlockExpression:
				if err := walkStmts(n.Body); err != nil {
					return err
				}
			default:
				if expr, ok := stmt.(ast.Expression); ok {
					if err := walkExpr(expr); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}
	if err := walkStmts(g.fn.fn.Body.Body); err != nil {
		return valType{}, err
	}
	if !have {
		return valType{}, fmt.Errorf("%s: Channel.new needs a send to determine the element type", g.file)
	}
	return found, nil
}

func (g *gen) syncCallType(mem *ast.MemberAccessExpression) (valType, bool, error) {
	member, _ := mem.Member.(*ast.Identifier)
	if member == nil {
		return valType{}, false, nil
	}
	switch g.syncConstructorKind(mem) {
	case kindChannel:
		if member.Name != "new" {
			return valType{}, false, nil
		}
		elem, ok := g.channelConstructorElement(mem)
		if !ok {
			return valType{}, true, g.fail(mem, "Channel.new needs a later send to determine the element type")
		}
		return channelType(elem), true, nil
	case kindMutex:
		if member.Name != "new" {
			return valType{}, false, nil
		}
		return mutexType(), true, nil
	default:
		return valType{}, false, nil
	}
}

func (g *gen) syncMethodType(obj valType, name string, at ast.Node) (valType, error) {
	if typ, found, err := g.nativeAwaitMethodType(obj, name, at); found || err != nil {
		return typ, err
	}
	switch obj.kind {
	case kindChannel:
		switch name {
		case "send":
			return valType{kind: kindVoid}, nil
		case "try_send", "receive_into":
			return boolType(), nil
		case "receive", "try_receive":
			if obj.elem == nil {
				return valType{}, g.fail(at, "channel is missing an element type")
			}
			return outcomeType(kindOption, *obj.elem), nil
		case "close":
			return valType{kind: kindVoid}, nil
		case "is_closed":
			return boolType(), nil
		}
	case kindMutex:
		switch name {
		case "lock", "unlock":
			return valType{kind: kindVoid}, nil
		}
	}
	return valType{}, g.fail(at, "method %s is not lowered yet", name)
}

func (g *gen) emitSyncCallCore(mem *ast.MemberAccessExpression, name string, args []ast.Expression) (valType, bool, error) {
	switch g.syncConstructorKind(mem) {
	case kindChannel:
		if name != "new" {
			return valType{}, false, nil
		}
		elem, ok := g.channelConstructorElement(mem)
		if !ok {
			return valType{}, true, g.fail(mem, "Channel.new needs a later send to determine the element type")
		}
		if len(args) != 1 {
			return valType{}, true, g.fail(mem, "Channel.new expects a capacity")
		}
		typ, err := g.emitExpected(args[0], sizeType())
		if err != nil {
			return valType{}, true, err
		}
		if typ.kind != kindLong {
			return valType{}, true, g.fail(args[0], "Channel.new expects an i64 capacity")
		}
		constructor := "create"
		if elem.kind == kindLong {
			constructor = "createLong"
		}
		g.a.invoke(0xb8, chanClass, constructor, "(J)L"+chanClass+";", false)
		return channelType(elem), true, nil
	case kindMutex:
		if name != "new" {
			return valType{}, false, nil
		}
		if len(args) != 0 {
			return valType{}, true, g.fail(mem, "Mutex.new expects no arguments")
		}
		g.a.invoke(0xb8, mutexClass, "create", "()L"+mutexClass+";", false)
		return mutexType(), true, nil
	default:
		return valType{}, false, nil
	}
}

func (g *gen) emitSyncMethodCore(obj valType, name string, args []ast.Expression, at ast.Node) (valType, error) {
	switch obj.kind {
	case kindChannel:
		return g.emitChannelMethod(obj, name, args, at)
	case kindMutex:
		return g.emitMutexMethod(name, args, at)
	default:
		return valType{}, g.fail(at, "method %s is not lowered yet", name)
	}
}

func (g *gen) emitChannelMethod(obj valType, name string, args []ast.Expression, at ast.Node) (valType, error) {
	switch name {
	case "send", "try_send":
		if len(args) != 1 || obj.elem == nil {
			return valType{}, g.fail(at, "channel %s expects the element value", name)
		}
		typ, err := g.emitExpected(args[0], *obj.elem)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(typ, *obj.elem, args[0]); err != nil {
			return valType{}, err
		}
		g.box(*obj.elem)
		if name == "send" {
			g.a.invoke(0xb6, chanClass, "send", "(Ljava/lang/Object;)V", true)
			return valType{kind: kindVoid}, nil
		}
		g.a.invoke(0xb6, chanClass, "trySend", "(Ljava/lang/Object;)Z", true)
		return boolType(), nil
	case "receive", "try_receive":
		if len(args) != 0 || obj.elem == nil {
			return valType{}, g.fail(at, "channel %s expects no arguments", name)
		}
		method := "receive"
		if name == "try_receive" {
			method = "tryReceive"
		}
		g.a.invoke(0xb6, chanClass, method, "()Ljava/lang/Object;", true)
		return g.packReceived(*obj.elem), nil
	case "receive_into":
		return g.emitReceiveInto(obj, args, at)
	case "close":
		if len(args) != 0 {
			return valType{}, g.fail(at, "close expects no arguments")
		}
		g.a.invoke(0xb6, chanClass, "close", "()V", true)
		return valType{kind: kindVoid}, nil
	case "is_closed":
		if len(args) != 0 {
			return valType{}, g.fail(at, "is_closed expects no arguments")
		}
		g.a.invoke(0xb6, chanClass, "isClosed", "()Z", true)
		return boolType(), nil
	default:
		return valType{}, g.fail(at, "channel method %s is not lowered yet", name)
	}
}

func (g *gen) emitMutexMethod(name string, args []ast.Expression, at ast.Node) (valType, error) {
	if len(args) != 0 {
		return valType{}, g.fail(at, "%s expects no arguments", name)
	}
	switch name {
	case "lock":
		g.a.invoke(0xb6, mutexClass, "lock", "()V", true)
		return valType{kind: kindVoid}, nil
	case "unlock":
		g.a.invoke(0xb6, mutexClass, "unlock", "()V", true)
		return valType{kind: kindVoid}, nil
	default:
		return valType{}, g.fail(at, "mutex method %s is not lowered yet", name)
	}
}

// emitReceiveInto appends the received value to an array and yields true, or
// yields false once the channel is closed and drained: unlike `receive`, it
// tells a nil that was sent from the end.
func (g *gen) emitReceiveInto(obj valType, args []ast.Expression, at ast.Node) (valType, error) {
	if len(args) != 1 || obj.elem == nil {
		return valType{}, g.fail(at, "receive_into expects an array of the channel's elements")
	}
	target := arrayType(*obj.elem)
	typ, err := g.emitExpected(args[0], target)
	if err != nil {
		return valType{}, err
	}
	if err := g.coerce(typ, target, args[0]); err != nil {
		return valType{}, err
	}
	g.a.swap()
	g.a.invoke(0xb6, chanClass, "receive", "()Ljava/lang/Object;", true)
	done, drained := g.fresh("received"), g.fresh("drained")
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-2]...)
	waiting := append([]vinfo(nil), g.a.stack...)
	g.a.dup()
	g.a.ifNull(drained)
	g.a.checkcast(chanClass + "$Received")
	g.a.getfield(chanClass+"$Received", "value", "Ljava/lang/Object;")
	g.unbox(*obj.elem)
	g.a.invoke(0xb6, target.class, "push", "("+obj.elem.descriptor()+")V", true)
	g.a.iconst(1)
	g.a.gotoLabel(done)
	g.a.setStack(waiting)
	g.a.label(drained)
	g.a.popCat1()
	g.a.popCat1()
	g.a.iconst(0)
	g.a.setStack(append(prefix, boolType().vinfo()))
	g.a.label(done)
	return boolType(), nil
}

func (g *gen) packReceived(elem valType) valType {
	present := g.fresh("got")
	missing := g.fresh("nil")
	prefix := append([]vinfo(nil), g.a.stack[:len(g.a.stack)-1]...)
	g.a.dup()
	g.a.ifNull(missing)
	g.a.checkcast(chanClass + "$Received")
	g.a.getfield(chanClass+"$Received", "value", "Ljava/lang/Object;")
	g.unbox(elem)
	g.makeSuccess(outcomeType(kindOption, elem))
	g.a.gotoLabel(present)
	g.a.setStack(append(append([]vinfo(nil), prefix...), vinfo{kind: vtObject, class: "java/lang/Object"}))
	g.a.label(missing)
	g.a.popCat1()
	g.makeNil(outcomeType(kindOption, elem))
	g.a.setStack(append(append([]vinfo(nil), prefix...), outcomeType(kindOption, elem).vinfo()))
	g.a.label(present)
	return outcomeType(kindOption, elem)
}

func emitChanClass() ([]byte, error)  { return runtimeHelperClass(chanClass) }
func emitMutexClass() ([]byte, error) { return runtimeHelperClass(mutexClass) }
func emitStateThrow(a *assembler, message string) {
	a.newObject("java/lang/IllegalStateException")
	a.dup()
	a.ldcString(message)
	a.invoke(0xb7, "java/lang/IllegalStateException", "<init>", "(Ljava/lang/String;)V", true)
	a.athrow()
}
