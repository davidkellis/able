package interpreter

import "able/interpreter-go/pkg/runtime"

type dynamicFunctionBinding struct {
	packageName string
	name        string
}

// A new def replaces a name's old family. Declarations within that same def
// merge normally, including when a nested definition temporarily changes batch.
func (i *Interpreter) beginDynamicFunctionBatch() func() {
	previous := i.dynamicFunctionBatch
	i.dynamicFunctionBatch = make(map[dynamicFunctionBinding]bool)
	return func() { i.dynamicFunctionBatch = previous }
}

func (i *Interpreter) bindFunctionDeclaration(env *runtime.Environment, name string, value runtime.Value) {
	if !i.dynamicDefinitionMode || i.dynamicFunctionBatch == nil || i.dynamicPackageEnvs[i.currentPackage] != env {
		i.defineInEnv(env, name, value)
		i.registerSymbol(name, value)
		return
	}
	key := dynamicFunctionBinding{packageName: i.currentPackage, name: name}
	if i.dynamicFunctionBatch[key] {
		env.Define(name, value)
		if merged, ok := runtime.MergeFunctionValues(i.packageRegistry[i.currentPackage][name], value); ok {
			value = merged
		}
	} else {
		i.defineInEnv(env, name, value)
	}
	i.registerSymbol(name, value)
	i.dynamicFunctionBatch[key] = true
}

// An ordinary assignment replaces a callable just like any other value. Only
// named declarations form overload families; retain no temporary lexical envs.
func (i *Interpreter) publishDynamicAssignment(env *runtime.Environment, name string, value runtime.Value) {
	if i.dynamicDefinitionMode && i.dynamicPackageEnvs[i.currentPackage] == env {
		i.registerSymbol(name, value)
	}
}

func publicDynamicFunctions(value runtime.Value) runtime.Value {
	group, ok := value.(*runtime.FunctionOverloadValue)
	if !ok || group == nil {
		return value
	}
	public := make([]*runtime.FunctionValue, 0, len(group.Overloads))
	for _, fn := range group.Overloads {
		if fn != nil && !isPrivateSymbol(fn) {
			public = append(public, fn)
		}
	}
	if len(public) == len(group.Overloads) {
		return group
	}
	if len(public) == 0 {
		return nil
	}
	if len(public) == 1 {
		return public[0]
	}
	return &runtime.FunctionOverloadValue{Overloads: public}
}

func isPrivateDynamicSymbol(value runtime.Value) bool {
	if group, ok := value.(*runtime.FunctionOverloadValue); ok {
		return publicDynamicFunctions(group) == nil
	}
	return isPrivateSymbol(value)
}
