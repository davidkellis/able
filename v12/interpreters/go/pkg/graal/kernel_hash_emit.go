package graal

import "able/interpreter-go/pkg/ast"

type hashTraversal struct{ handle, cache, visit, cursor binding }

func (g *gen) scanHashKernelCall(call *ast.FunctionCall) error {
	qualified := false
	if rewritten, ok := g.packageScalarBridge(call); ok {
		call, qualified = rewritten, true
	}
	bridge, found, err := g.hashKernelBridge(call, qualified)
	if err != nil || !found {
		return err
	}
	if bridge.operation != "new" && bridge.operation != "with_capacity" && g.hashHandleScratch == nil {
		slot := g.allocSlot(integerType(64, false))
		g.hashHandleScratch = &slot
	}
	if bridge.operation != "for_each" {
		return nil
	}
	if g.hashTraversals == nil {
		g.hashTraversals = map[ast.Expression]hashTraversal{}
	}
	if _, ready := g.hashTraversals[call.Arguments[1]]; !ready {
		g.hashTraversals[call.Arguments[1]] = hashTraversal{
			handle: g.allocSlot(bridge.params[0]), visit: g.allocSlot(bridge.params[1]),
			cache:  g.allocSlot(valType{kind: kindIter, class: hashDataClass}),
			cursor: g.allocSlot(valType{kind: kindIter, class: hashCursorClass}),
		}
	}
	return nil
}

func (g *gen) emitHashKernelBridge(call *ast.FunctionCall, bridge hashBridge) (valType, error) {
	if bridge.operation == "for_each" {
		return g.emitHashTraversal(call, bridge)
	}
	if hashCursorOperations[bridge.operation] != "" {
		return g.emitHashCursorOperation(call, bridge)
	}
	if at := hashWordReaders[wordKind(bridge.ret)]; bridge.operation == "get" && at != "" {
		return g.emitHashWordLookup(call, bridge, at)
	}
	return g.emitKernelOperation(func() (valType, error) {
		valuePrimitive := false
		if bridge.operation == "set" {
			kind := bridge.params[2].kind
			valuePrimitive = kind == kindLong || kind == kindFloat || kind == kindDouble || kind == kindWide || kind == kindBool
		}
		for i, arg := range call.Arguments {
			if i == 0 && bridge.operation != "new" && bridge.operation != "with_capacity" {
				if err := g.emitHashHandle(arg); err != nil {
					return valType{}, err
				}
				continue
			}
			if i == 1 {
				if err := g.emitHashKeyOps(bridge.key, call); err != nil {
					return valType{}, err
				}
			}
			got, err := g.emitExpected(arg, bridge.params[i])
			if err != nil {
				return valType{}, err
			}
			if err := g.coerce(got, bridge.params[i], arg); err != nil {
				return valType{}, err
			}
			if i > 0 && !(i == 2 && valuePrimitive) {
				g.box(bridge.params[i])
			}
		}
		name, desc := bridge.operation, "(J"+hashDataDesc+")J"
		switch name {
		case "new":
			g.a.lconst(0)
			name, desc = "create", "(J)J"
		case "with_capacity":
			name, desc = "create", "(J)J"
		case "clone":
			name = "cloneMap"
		case "clear":
			desc = "(J" + hashDataDesc + ")V"
		case "set":
			valueDesc := "Ljava/lang/Object;"
			if valuePrimitive {
				names := map[kindTag]string{kindLong: "setLong", kindFloat: "setFloat", kindDouble: "setDouble", kindWide: "setWide", kindBool: "setBool"}
				name, valueDesc = names[bridge.params[2].kind], bridge.params[2].descriptor()
			}
			desc = "(J" + hashDataDesc + "L" + hashOpsClass + ";Ljava/lang/Object;" + valueDesc + ")V"
		case "contains":
			desc = "(J" + hashDataDesc + "L" + hashOpsClass + ";Ljava/lang/Object;)Z"
		case "get", "remove":
			name += "Value"
			desc = "(J" + hashDataDesc + "L" + hashOpsClass + ";Ljava/lang/Object;)Ljava/lang/Object;"
		}
		g.a.invoke(0xb8, hashStorageClass, name, desc, false)
		if bridge.operation == "get" || bridge.operation == "remove" {
			g.emitHashLookupValue(*bridge.ret.elem)
		}
		return bridge.ret, nil
	})
}

// The storage's readers of values that are JVM primitives.
var hashWordReaders = map[kindTag]string{kindLong: "longAt", kindFloat: "floatAt", kindDouble: "doubleAt", kindBool: "boolAt"}

func wordKind(option valType) kindTag {
	if option.kind != kindOption || option.elem == nil {
		return kindVoid
	}
	return option.elem.kind
}

// emitHashWordLookup finds the entry and then reads its value as a primitive,
// so the lookup boxes nothing even where the JIT does not inline it. An
// invalid handle still raises after the key's evaluation.
func (g *gen) emitHashWordLookup(call *ast.FunctionCall, bridge hashBridge, reader string) (valType, error) {
	return g.emitKernelOperation(func() (valType, error) {
		if err := g.emitHashHandle(call.Arguments[0]); err != nil {
			return valType{}, err
		}
		key := bridge.params[1]
		got, err := g.emitExpected(call.Arguments[1], key)
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, key, call.Arguments[1]); err != nil {
			return valType{}, err
		}
		g.box(key)
		g.a.astore(g.scratchObj, "java/lang/Object")
		g.a.invoke(0xb8, hashStorageClass, "require", "(J"+hashDataDesc+")"+hashDataDesc, false)
		g.a.dup()
		if err := g.emitHashKeyOps(bridge.key, call); err != nil {
			return valType{}, err
		}
		g.a.aload(g.scratchObj)
		g.a.invoke(0xb8, hashStorageClass, "locate", "("+hashDataDesc+"L"+hashOpsClass+";Ljava/lang/Object;)I", false)
		missing, done := g.fresh("hash_missing"), g.fresh("hash_lookup_done")
		g.a.dup()
		g.a.ifBranch(0x9b, missing) // iflt
		prefix := append([]vinfo(nil), g.a.stack...)
		value := *bridge.ret.elem
		g.a.invoke(0xb8, hashStorageClass, reader, "("+hashDataDesc+"I)"+value.descriptor(), false)
		g.makeSuccess(outcomeType(kindOption, value))
		g.a.gotoLabel(done)
		g.a.setStack(prefix)
		g.a.label(missing)
		g.a.popInt()
		g.a.popCat1()
		g.makeNil(bridge.ret)
		g.a.label(done)
		return bridge.ret, nil
	})
}

// emitHashLookupValue turns a lookup's object into an option: the storage
// answers an absent key with its MISSING object, so a hit allocates nothing.
func (g *gen) emitHashLookupValue(value valType) {
	g.a.astore(g.scratchObj, "java/lang/Object")
	prefix := append([]vinfo(nil), g.a.stack...)
	missing, done := g.fresh("hash_missing"), g.fresh("hash_lookup_done")
	g.a.aload(g.scratchObj)
	g.a.getstatic(hashStorageClass, "MISSING", "Ljava/lang/Object;")
	g.a.pop(vtObject)
	g.a.pop(vtObject)
	g.a.branch(0xa5, missing) // if_acmpeq
	g.a.aload(g.scratchObj)
	g.unbox(value)
	g.makeSuccess(outcomeType(kindOption, value))
	g.a.gotoLabel(done)
	g.a.setStack(prefix)
	g.a.label(missing)
	g.makeNil(outcomeType(kindOption, value))
	g.a.label(done)
}

func (g *gen) emitHashTraversal(call *ast.FunctionCall, bridge hashBridge) (valType, error) {
	callback := bridge.params[1]
	shape := functionShape(callback)
	// Evaluate both source arguments once, before acquiring traversal state.
	plan, ready := g.hashTraversals[call.Arguments[1]]
	if !ready {
		return valType{}, g.fail(call, "hash traversal was not scanned")
	}
	handle, cache, visit, cursor := plan.handle, plan.cache, plan.visit, plan.cursor
	if err := g.emitHashHandle(call.Arguments[0]); err != nil {
		return valType{}, err
	}
	g.store(cache.slot, cache.typ)
	g.store(handle.slot, handle.typ)
	got, err := g.emitExpected(call.Arguments[1], callback)
	if err != nil {
		return valType{}, err
	}
	if err := g.coerce(got, callback, call); err != nil {
		return valType{}, err
	}
	g.store(visit.slot, visit.typ)
	cursorType := cursor.typ
	_, err = g.emitKernelOperation(func() (valType, error) {
		g.load(handle.slot, handle.typ)
		g.load(cache.slot, cache.typ)
		g.a.invoke(0xb8, hashStorageClass, "cursor", "(J"+hashDataDesc+")L"+hashCursorClass+";", false)
		return cursorType, nil
	})
	if err != nil {
		return valType{}, err
	}
	g.store(cursor.slot, cursor.typ)
	prefix := append([]vinfo(nil), g.a.stack...)
	start, done := g.fresh("hash_each"), g.fresh("hash_each_done")
	g.a.label(start)
	g.load(cursor.slot, cursor.typ)
	g.a.invoke(0xb6, hashCursorClass, "next", "()Z", true)
	g.a.ifBranch(0x99, done)
	g.load(visit.slot, visit.typ)
	for i, field := range []string{"key", "value"} {
		g.load(cursor.slot, cursor.typ)
		g.a.invoke(0xb6, hashCursorClass, field, "()Ljava/lang/Object;", true)
		g.unbox(shape.params[i])
	}
	if err := g.invokeFunctionValue(callback, call); err != nil {
		return valType{}, err
	}
	g.discard(shape.ret)
	g.a.gotoLabel(start)
	g.a.setStack(prefix)
	g.a.label(done)
	return valType{kind: kindVoid}, nil
}

// The kernel cursor hooks behind the stdlib's HashMap iterators: each takes
// the handle and integer arguments and returns an integer, a key or a value.
var hashCursorOperations = map[string]string{"stamp": "stamp", "next_slot": "nextSlot", "slot_seq": "slotSeq", "slot_key": "slotKey", "slot_value": "slotValue"}

func (g *gen) emitHashCursorOperation(call *ast.FunctionCall, bridge hashBridge) (valType, error) {
	return g.emitKernelOperation(func() (valType, error) {
		if err := g.emitHashHandle(call.Arguments[0]); err != nil {
			return valType{}, err
		}
		desc := "(J" + hashDataDesc
		for i := 1; i < len(call.Arguments); i++ {
			got, err := g.emitExpected(call.Arguments[i], bridge.params[i])
			if err != nil {
				return valType{}, err
			}
			if err := g.coerce(got, bridge.params[i], call.Arguments[i]); err != nil {
				return valType{}, err
			}
			desc += bridge.params[i].descriptor()
		}
		boxed := bridge.operation == "slot_key" || bridge.operation == "slot_value"
		if boxed {
			desc += ")Ljava/lang/Object;"
		} else {
			desc += ")" + bridge.ret.descriptor()
		}
		g.a.invoke(0xb8, hashStorageClass, hashCursorOperations[bridge.operation], desc, false)
		if boxed {
			g.unbox(bridge.ret)
		}
		return bridge.ret, nil
	})
}
