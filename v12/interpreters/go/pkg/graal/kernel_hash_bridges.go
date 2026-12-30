package graal

import (
	"errors"
	"strings"

	"able/interpreter-go/pkg/ast"
)

const hashStorageClass = "able/prog/HashStorage"
const hashOpsClass = hashStorageClass + "$Ops"
const hashCursorClass = hashStorageClass + "$Cursor"

var hashKernelNames = []string{
	"__able_hash_map_new", "__able_hash_map_with_capacity", "__able_hash_map_get",
	"__able_hash_map_set", "__able_hash_map_remove", "__able_hash_map_contains",
	"__able_hash_map_size", "__able_hash_map_clear", "__able_hash_map_for_each",
	"__able_hash_map_clone", "__able_hash_map_stamp", "__able_hash_map_next_slot",
	"__able_hash_map_slot_seq", "__able_hash_map_slot_key", "__able_hash_map_slot_value",
}

type hashBridge struct {
	operation string
	params    []valType
	ret       valType
	key       valType
}

func (g *gen) kernelBridgeType(call *ast.FunctionCall, qualified bool) (valType, bool, error) {
	if bridge, found, err := g.osKernelBridge(call, qualified); found || err != nil {
		return bridge.ret, found, err
	}
	if bridge, found, err := g.rawSyncBridge(call, qualified); found || err != nil {
		return bridge.ret, found, err
	}
	if typ, found, err := g.syncKernelType(call, qualified); found || err != nil {
		return typ, found, err
	}
	if bridge, found, err := g.hashKernelBridge(call, qualified); found || err != nil {
		return bridge.ret, found, err
	}
	if bridge, found, err := g.awaitKernelBridge(call, qualified); found || err != nil {
		return bridge.ret, found, err
	}
	if _, found, err := g.cloneIsSame(call, qualified); found || err != nil {
		return boolType(), found, err
	}
	bridge, found, err := scalarKernelBridge(call, qualified)
	return bridge.ret, found, err
}

func (g *gen) emitKernelBridge(call *ast.FunctionCall, qualified bool) (valType, bool, error) {
	if bridge, found, err := g.osKernelBridge(call, qualified); found || err != nil {
		if err != nil {
			return valType{}, true, err
		}
		typ, err := g.emitOSKernel(call, bridge)
		return typ, true, err
	}
	if bridge, found, err := g.rawSyncBridge(call, qualified); found || err != nil {
		if err != nil {
			return valType{}, true, err
		}
		typ, err := g.emitRawSync(call, bridge)
		return typ, true, err
	}
	if typ, found, err := g.emitSyncKernel(call, qualified); found || err != nil {
		return typ, found, err
	}
	if bridge, found, err := g.hashKernelBridge(call, qualified); found || err != nil {
		if err != nil {
			return valType{}, true, err
		}
		typ, err := g.emitHashKernelBridge(call, bridge)
		return typ, true, err
	}
	if typ, found, err := g.emitAwaitKernelBridge(call, qualified); found || err != nil {
		return typ, found, err
	}
	if same, found, err := g.cloneIsSame(call, qualified); found || err != nil {
		g.a.iconst(boolInt(same))
		return boolType(), found, err
	}
	return g.emitScalarKernelBridge(call, qualified)
}

func (g *gen) hashKernelBridge(call *ast.FunctionCall, qualified bool) (hashBridge, bool, error) {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return hashBridge{}, false, nil
	}
	name := id.Name
	if !qualified && activeGlobals != nil {
		if activeGlobals.functionNames[name] {
			return hashBridge{}, false, nil
		}
		if canonical := activeGlobals.bridgeNames[name]; canonical != "" {
			name = canonical
		}
	}
	known := false
	for _, candidate := range hashKernelNames {
		known = known || name == candidate
	}
	if !known {
		return hashBridge{}, false, nil
	}
	operation := strings.TrimPrefix(name, "__able_hash_map_")
	bridge := hashBridge{operation: operation, params: []valType{integerType(64, false)}, ret: valType{kind: kindVoid}}
	switch operation {
	case "new":
		bridge.params, bridge.ret = nil, integerType(64, false)
	case "with_capacity":
		bridge.params, bridge.ret = []valType{sizeType()}, integerType(64, false)
	case "clone":
		bridge.ret = integerType(64, false)
	case "size":
		bridge.ret = sizeType()
	case "stamp":
		bridge.ret = longType()
	case "next_slot":
		bridge.params = append(bridge.params, sizeType(), longType(), longType())
		bridge.ret = sizeType()
	case "slot_seq":
		bridge.params = append(bridge.params, sizeType())
		bridge.ret = longType()
	case "slot_key", "slot_value":
		bridge.params = append(bridge.params, sizeType())
		want := g.hint
		if !g.hinted && g.fn != nil {
			want = g.fn.ret
		}
		if !g.hinted && g.fn == nil || want.kind == kindVoid {
			return bridge, true, g.fail(call, "%s needs a result context", id.Name)
		}
		bridge.ret = want
	case "get", "remove", "contains", "set", "for_each":
		bridge.params = append(bridge.params, valType{})
		if operation == "set" {
			bridge.params = append(bridge.params, valType{})
		}
	}
	if len(call.TypeArguments) != 0 || len(call.Arguments) != len(bridge.params) {
		return bridge, true, g.fail(call, "%s expects %d arguments and no type arguments", id.Name, len(bridge.params))
	}
	if len(bridge.params) < 2 || hashCursorOperations[operation] != "" {
		return bridge, true, nil
	}
	leave := g.withoutValueContext()
	key, err := g.inferHandleType(call.Arguments[1])
	leave()
	if err != nil {
		return bridge, true, err
	}
	bridge.key, bridge.params[1] = key, key
	if operation == "for_each" {
		shape := functionShape(key)
		if key.kind != kindFunc || len(shape.params) != 2 || valueType(shape.ret).kind != kindUnit {
			return bridge, true, g.fail(call, "hash traversal needs a (K, V) -> void callback")
		}
		return bridge, true, nil
	}
	if operation == "set" {
		leave := g.withoutValueContext()
		value, err := g.inferHandleType(call.Arguments[2])
		leave()
		if err != nil {
			return bridge, true, err
		}
		bridge.params[2] = value
	}
	if operation == "contains" {
		bridge.ret = boolType()
	}
	if operation == "get" || operation == "remove" {
		want := g.hint
		if !g.hinted || want.kind != kindOption {
			if g.fn != nil {
				want = g.fn.ret
			}
		}
		if want.kind != kindOption || want.elem == nil {
			return bridge, true, g.fail(call, "hash lookup needs an optional result context")
		}
		bridge.ret = want
	}
	return bridge, true, nil
}

func (g *gen) emitHashKeyOps(key valType, at ast.Node) error {
	code := -1
	switch {
	case key.kind != kindStruct && namedHashKeyDictionary(key):
		code = -2 // A named Hash or Eq replaces the kernel's own for this key.
	case key.character:
		code = 8
	case key.kind == kindLong:
		for i, bits := range []int{8, 16, 32, 64} {
			if key.bits() == bits {
				code = i
				if key.unsigned {
					code += 4
				}
			}
		}
	case key.kind == kindBool:
		code = 9
	case key.kind == kindString:
		code = 10
	case key.kind == kindWide:
		code = 11
		if key.unsigned {
			code++
		}
	}
	if code < 0 {
		if code == -1 && (key.floating() || key.kind == kindNil || key.kind == kindUnit) {
			g.a.ldcString(kernelKeyTypeName(key))
			g.a.invoke(0xb8, hashStorageClass, "missing", "(Ljava/lang/String;)L"+hashOpsClass+";", false)
			return nil
		}
		class, err := g.customHashKeyOps(key, at)
		if err != nil {
			var missing missingKernelKeyInterface
			if errors.As(err, &missing) {
				g.a.ldcString(kernelKeyTypeName(key))
				g.a.invoke(0xb8, hashStorageClass, "missing", "(Ljava/lang/String;)L"+hashOpsClass+";", false)
				return nil
			}
			return err
		}
		g.a.getstatic(class, "INSTANCE", "L"+class+";")
		return nil
	}
	g.a.iconst(code)
	g.a.invoke(0xb8, hashStorageClass, "primitive", "(I)L"+hashOpsClass+";", false)
	return nil
}

func namedHashKeyDictionary(key valType) bool {
	for _, dictionary := range key.dictionaries {
		if dictionary.implementation != nil && dictionary.implementation.name != "" &&
			hashKeyInterface(dictionary) {
			return true
		}
	}
	return false
}

func hashKeyInterface(dictionary *ifaceLayout) bool {
	if kernelHashScope == nil {
		return false
	}
	for _, name := range []string{"Hash", "Eq"} {
		if want := kernelHashScope.ifaces[name]; want != nil && interfaceProvides(dictionary, want.className) {
			return true
		}
	}
	return false
}
