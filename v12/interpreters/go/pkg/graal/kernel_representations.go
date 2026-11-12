package graal

import "able/interpreter-go/pkg/ast"

var kernelStructLayouts map[string]*structLayout

func arrayCountType(name string) valType {
	if name == "size" {
		return integerType(64, true)
	}
	return integerType(32, false)
}

// These are existing language/kernel carrier boundaries, identified at the
// canonical kernel declaration. A user type or stdlib container with the same
// short name never acquires this representation.
func declaredKernelKind(name string) kindTag {
	if activeGlobals == nil || activeGlobals.home == nil || activeGlobals.home.full != "able.kernel" {
		return kindVoid
	}
	switch name {
	case "Array":
		return kindArray
	case "Channel":
		return kindChannel
	case "Mutex":
		return kindMutex
	}
	return kindVoid
}

func nativeKernelMethodTarget(expr ast.TypeExpression) bool {
	if applied, ok := expr.(*ast.GenericTypeExpression); ok {
		expr = applied.Base
	}
	name, ok := typeNameOf(expr)
	return ok && declaredKernelKind(name) != kindVoid
}

func templateKernelType(template *structTemplate, args []valType) (valType, bool) {
	if template == nil || len(args) != 1 {
		return valType{}, false
	}
	switch template.kernelKind {
	case kindArray:
		return arrayType(valueType(args[0])), true
	case kindChannel:
		return channelType(valueType(args[0])), true
	}
	return valType{}, false
}
