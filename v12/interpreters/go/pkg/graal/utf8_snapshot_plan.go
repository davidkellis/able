package graal

import "able/interpreter-go/pkg/ast"

type utf8SnapshotPlan struct {
	call             *ast.FunctionCall
	source, snapshot binding
	validated        bool
}

type utf8SnapshotState struct {
	decls map[*ast.AssignmentExpression]*utf8SnapshotPlan
	uses  map[*ast.Identifier]*utf8SnapshotPlan
}

// Only a single, immediate body-level encoder use can take ownership of the
// snapshot. Captures, repeated/control-flow uses, aliases and rebinding reject it.
func (g *gen) planUTF8Snapshots() {
	g.utf8Snapshots = nil
	if g.fn == nil || g.fn.fn == nil || g.fn.fn.Body == nil {
		return
	}
	body := g.fn.fn.Body
	state := &utf8SnapshotState{decls: map[*ast.AssignmentExpression]*utf8SnapshotPlan{}, uses: map[*ast.Identifier]*utf8SnapshotPlan{}}
	array := arrayType(integerType(8, true))
	for index, stmt := range body.Body {
		decl, ok := stmt.(*ast.AssignmentExpression)
		if !ok || decl.Operator != ast.AssignmentDeclare {
			continue
		}
		id := scalarDeclaredName(decl.Left)
		call, ok := decl.Right.(*ast.FunctionCall)
		if id == nil || !ok || !g.utf8ConstructorCall(call) {
			continue
		}
		bound, ok := g.lookupBinding(id.Name)
		if !ok || bound.typ.kind != kindString {
			continue
		}
		if _, captured := g.cellSlot(bound.slot); captured {
			continue
		}
		var use *ast.Identifier
		for _, later := range body.Body[index+1:] {
			var expression ast.Expression
			switch later := later.(type) {
			case *ast.AssignmentExpression:
				expression = later.Right
			case *ast.ReturnStatement:
				expression = later.Argument
			default:
				continue
			}
			encode, ok := expression.(*ast.FunctionCall)
			if !ok || len(encode.Arguments) != 1 {
				continue
			}
			arg, ok := encode.Arguments[0].(*ast.Identifier)
			if !ok || arg.Name != id.Name {
				continue
			}
			bridgeCall, qualified := g.packageScalarBridge(encode)
			if !qualified {
				bridgeCall = encode
			}
			bridge, found, err := scalarKernelBridge(bridgeCall, qualified)
			if found && err == nil && bridge.operation == "utf8_encode" {
				if use != nil {
					use = nil
					break
				}
				use = arg
			}
		}
		if use == nil {
			continue
		}
		safe, occurrences := true, 0
		walkScalarArrayAST(body, nil, false, func(node, parent ast.Node, barrier bool) {
			if read, ok := node.(*ast.Identifier); ok && read.Name == id.Name {
				occurrences++
				if barrier || read != id && read != use {
					safe = false
				}
			}
		})
		if !safe || occurrences != 2 || g.nextSlot+2 >= 256-tempCount*2-3-3*8-6 {
			continue
		}
		validated := g.adjacentUTF8Literal(body, index, call.Arguments[0]) && g.pureUTF8Constructor(call)
		plan := &utf8SnapshotPlan{call: call, source: g.allocSlot(array), snapshot: g.allocSlot(array), validated: validated}
		state.decls[decl], state.uses[use] = plan, plan
	}
	if len(state.decls) > 0 {
		g.utf8Snapshots = state
	}
}

func (g *gen) pureUTF8Constructor(call *ast.FunctionCall) bool {
	bridgeCall, qualified := g.packageScalarBridge(call)
	if !qualified {
		bridgeCall = call
	}
	if bridge, found, err := scalarKernelBridge(bridgeCall, qualified); found && err == nil {
		return bridge.operation == "utf8_decode"
	}
	previous := currentTypes()
	defer previous.activate()
	// The admitted body contains only field reads and Array.len(). Check that
	// lookup cannot replace that intrinsic with an effectful source callable.
	var sig *fnSig
	if id, ok := call.Callee.(*ast.Identifier); ok {
		sig, _, _ = g.namedFunction(g.fns[id.Name], g.generics[id.Name], call)
	} else if mem, ok := call.Callee.(*ast.MemberAccessExpression); ok {
		owner, ok := mem.Object.(*ast.Identifier)
		member, named := mem.Member.(*ast.Identifier)
		if ok && named {
			sig, _, _ = g.declaredStaticTarget(owner.Name, member.Name, call.Arguments, nil)
		}
	}
	if sig == nil || sig.home == nil {
		return false
	}
	sig.home.types.activate()
	context := *g
	context.fns, context.generics, context.specs = sig.home.fnByName, sig.home.generics, sig.home.specs
	context.structs, context.ifaces, context.aliases = sig.home.structs, sig.home.ifaces, sig.home.aliases
	context.fn, context.subst = sig, sig.subst
	_, found, err := context.memberCallable(sig.params[0], "len", nil, nil)
	return !found && err == nil
}

func (g *gen) utf8ConstructorCall(call *ast.FunctionCall) bool {
	if len(call.Arguments) != 1 || len(call.TypeArguments) != 0 {
		return false
	}
	bridgeCall, qualified := g.packageScalarBridge(call)
	if !qualified {
		bridgeCall = call
	}
	if bridge, found, err := scalarKernelBridge(bridgeCall, qualified); found && err == nil {
		return bridge.operation == "utf8_decode"
	}
	var sig *fnSig
	if id, ok := call.Callee.(*ast.Identifier); ok {
		var err error
		sig, _, err = g.namedFunction(g.fns[id.Name], g.generics[id.Name], call)
		if err != nil {
			return false
		}
	} else if mem, ok := call.Callee.(*ast.MemberAccessExpression); ok && !mem.Safe {
		owner, ok := mem.Object.(*ast.Identifier)
		member, named := mem.Member.(*ast.Identifier)
		if !ok || !named {
			return false
		}
		if bound, found := g.lookupBinding(owner.Name); found && bound.typ.kind != kindDefinition {
			return false
		}
		var found bool
		var err error
		sig, found, err = g.declaredStaticTarget(owner.Name, member.Name, call.Arguments, nil)
		if !found && err == nil {
			sig, _, err = g.staticMethodTarget(owner.Name, member.Name, call.Arguments, nil)
		}
		if err != nil {
			return false
		}
	}
	if sig == nil || sig.generic || sig.home == nil || sig.fn == nil || len(sig.params) != 1 || len(sig.fn.Params) != 1 || len(sig.captureNames) != 0 || sig.ret.kind != kindString || !sig.params[0].same(arrayType(integerType(8, true))) {
		return false
	}
	if sig.fn.Body == nil || len(sig.fn.Body.Body) != 1 {
		return false
	}
	literal, ok := sig.fn.Body.Body[0].(*ast.StructLiteral)
	if !ok || literal.StructType == nil || literal.IsPositional || len(literal.Fields) != 2 || len(literal.FunctionalUpdateSources) != 0 || len(literal.TypeArguments) != 0 {
		return false
	}
	if !primitiveStringLayout(sig.home.structs[literal.StructType.Name]) {
		return false
	}
	if sig.fn.Params[0] == nil {
		return false
	}
	parameter, ok := sig.fn.Params[0].Name.(*ast.Identifier)
	if !ok {
		return false
	}
	bytes, length := false, false
	for _, field := range literal.Fields {
		if field == nil || field.Name == nil {
			return false
		}
		switch field.Name.Name {
		case "bytes":
			id, ok := field.Value.(*ast.Identifier)
			bytes = ok && id.Name == parameter.Name
		case "len_bytes":
			call, ok := field.Value.(*ast.FunctionCall)
			if !ok || len(call.Arguments) != 0 || len(call.TypeArguments) != 0 {
				return false
			}
			mem, ok := call.Callee.(*ast.MemberAccessExpression)
			if !ok || mem.Safe {
				return false
			}
			id, ok := mem.Object.(*ast.Identifier)
			member, named := mem.Member.(*ast.Identifier)
			length = ok && named && id.Name == parameter.Name && member.Name == "len"
		default:
			return false
		}
	}
	return bytes && length
}
