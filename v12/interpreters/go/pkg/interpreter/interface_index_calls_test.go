package interpreter

import (
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func TestIndexCallsKeepCapturedDictionariesAndConcreteReceivers(t *testing.T) {
	for _, bytecode := range []bool{false, true} {
		name := "tree"
		if bytecode {
			name = "bytecode"
		}
		t.Run(name, func(t *testing.T) {
			interp := New()
			if bytecode {
				interp = NewBytecode()
			}
			array := monoCharArrayValueForTest(t, 'a', 'b')
			definition := &runtime.InterfaceDefinitionValue{Node: ast.Iface("Index", nil, nil, nil, nil, nil, false), QualifiedName: "Index"}
			interp.interfaces["Index"] = definition
			method := func(result rune) runtime.NativeFunctionValue {
				return runtime.NativeFunctionValue{Name: "get", Arity: 1, Impl: func(_ *runtime.NativeCallContext, args []runtime.Value) (runtime.Value, error) {
					if len(args) != 2 || args[0] != array {
						t.Fatalf("Index receiver/arity: %#v", args)
					}
					return runtime.CharValue{Val: result}, nil
				}}
			}
			left := &runtime.InterfaceValue{Interface: definition, Underlying: array, Methods: map[string]runtime.Value{"get": method('x')}}
			right := runtime.InterfaceValue{Interface: definition, Underlying: array, SharedMethods: map[string]runtime.Value{"get": method('y')}}
			vm := newBytecodeVM(interp, interp.GlobalEnvironment())
			vm.slots = []runtime.Value{left, runtime.NewSmallInt(0, runtime.IntegerI32)}
			for index, view := range []runtime.Value{left, right} {
				var value runtime.Value
				var err error
				if bytecode {
					vm.slots[0] = view
					err = vm.execArrayIndexGetSlot(&bytecodeInstruction{op: bytecodeOpArrayIndexGetSlot, argCount: 0, loopBreak: 1})
					if err == nil {
						value = vm.stack[index]
					}
				} else {
					value, err = interp.IndexGet(view, vm.slots[1], interp.GlobalEnvironment())
				}
				if err != nil {
					t.Fatal(err)
				}
				want := 'x' + rune(index)
				if got, ok := value.(runtime.CharValue); !ok || got.Val != want {
					t.Fatalf("captured Index result: %#v, want %c", value, want)
				}
			}
		})
	}
}
