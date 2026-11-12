package graal

import "able/interpreter-go/pkg/ast"

const processStateClass = "able/prog/ProcessState"

var osKernelNames = []string{"__able_os_args", "__able_os_exit"}

func (g *gen) osKernelBridge(call *ast.FunctionCall, qualified bool) (scalarBridge, bool, error) {
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return scalarBridge{}, false, nil
	}
	name := id.Name
	if !qualified {
		if _, bound := g.lookupBinding(name); bound {
			return scalarBridge{}, false, nil
		}
		if activeGlobals != nil {
			if activeGlobals.functionNames[name] {
				return scalarBridge{}, false, nil
			}
			if canonical := activeGlobals.bridgeNames[name]; canonical != "" {
				name = canonical
			}
		}
	}
	var bridge scalarBridge
	switch name {
	case "__able_os_args":
		bridge = scalarBridge{ret: arrayType(stringType()), operation: "arguments"}
	case "__able_os_exit":
		bridge = scalarBridge{params: []valType{integerType(32, false)}, operation: "exit"}
	default:
		return scalarBridge{}, false, nil
	}
	if len(call.TypeArguments) != 0 || len(call.Arguments) != len(bridge.params) {
		return bridge, true, g.fail(call, "%s expects %d arguments and no type arguments", name, len(bridge.params))
	}
	return bridge, true, nil
}

func (g *gen) emitOSKernel(call *ast.FunctionCall, bridge scalarBridge) (valType, error) {
	if bridge.operation == "arguments" {
		g.a.newObject(bridge.ret.class)
		g.a.dup()
		g.a.invoke(0xb8, processStateClass, "arguments", "()[Ljava/lang/String;", false)
		g.a.invoke(0xb7, bridge.ret.class, "<init>", "([Ljava/lang/String;)V", true)
		g.arrays[bridge.ret.class] = stringType()
		return bridge.ret, nil
	}
	return g.emitKernelOperation(func() (valType, error) {
		got, err := g.emitExpected(call.Arguments[0], bridge.params[0])
		if err != nil {
			return valType{}, err
		}
		if err := g.coerce(got, bridge.params[0], call.Arguments[0]); err != nil {
			return valType{}, err
		}
		g.a.l2i()
		g.a.invoke(0xb8, processStateClass, "exit", "(I)V", false)
		return valType{kind: kindVoid}, nil
	})
}
