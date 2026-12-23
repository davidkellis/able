package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Spec 14.1.7 makes this a kernel capability. The generated implementations use
// the same primitive formatting and ordinary dictionary machinery as calls.
func supplyKernelPrimitiveDisplay(full string, module *ast.Module) {
	if full != "able.kernel" {
		return
	}
	for _, name := range []string{"IoHandle", "ProcHandle", "bool", "char", "String", "i8", "i16", "i32", "i64", "i128", "u8", "u16", "u32", "u64", "u128", "f32", "f64"} {
		typ := ast.Ty(name)
		body := ast.Block(ast.NewStringInterpolation([]ast.Expression{ast.ID("self")}))
		method := ast.NewFunctionDefinition(ast.ID("to_string"),
			[]*ast.FunctionParameter{ast.NewFunctionParameter(ast.ID("self"), typ)}, body, ast.Ty("String"), nil, nil, false, false)
		module.Body = append(module.Body, ast.NewImplementationDefinition(ast.ID("Display"), typ,
			[]*ast.FunctionDefinition{method}, nil, nil, nil, nil, false))
	}
}

func rejectPrimitiveDisplayRedefinitions(scope *pkgScope, module *ast.Module) error {
	if kernelHashScope == nil || scope.full == "able.kernel" {
		return nil
	}
	canonical := kernelHashScope.ifaces["Display"]
	for _, statement := range module.Body {
		impl, ok := statement.(*ast.ImplementationDefinition)
		if !ok || impl.InterfaceName == nil || ifaceNamed(impl.InterfaceName.Name, scope.ifaces, scope.structs) != canonical {
			continue
		}
		typ, err := resolveTypeEnv(impl.TargetType, scope.structs, scope.ifaces, nil)
		if err == nil && (typ.kind == kindHostHandle || typ.numeric() || typ.character || typ.kind == kindBool || typ.kind == kindString) {
			return fmt.Errorf("%s:%d: cannot redefine the implicit primitive Display implementation", sourceFile(impl, scope.full), lineOf(impl))
		}
	}
	return nil
}
