package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Earlier canonical stdlib releases supply this implicit primitive operation
// themselves. Accept that exact identity declaration as the provider; arbitrary
// consumer implementations remain forbidden, including private/named ones.
func canonicalPrimitiveClone(full string, statement ast.Statement) bool {
	impl, ok := statement.(*ast.ImplementationDefinition)
	if !ok || impl.InterfaceName == nil || impl.InterfaceName.Name != "Clone" || impl.IsPrivate || impl.ImplName != nil || len(impl.GenericParams) != 0 || len(impl.InterfaceArgs) != 0 || len(impl.WhereClause) != 0 || len(impl.Definitions) != 1 {
		return false
	}
	name, ok := typeNameOf(impl.TargetType)
	if !ok || !(name == "nil" && full == "able.core.options" || name == "String" && full == "able.text.string") {
		return false
	}
	method := impl.Definitions[0]
	if method.ID == nil || method.ID.Name != "clone" || method.IsPrivate || len(method.Params) != 1 || method.Params[0] == nil || len(method.GenericParams) != 0 || len(method.WhereClause) != 0 || method.Body == nil || len(method.Body.Body) != 1 {
		return false
	}
	receiver, ok := typeNameOf(paramTypeExpr(method.Params[0]))
	if !ok || receiver != "Self" && receiver != name {
		return false
	}
	result, ok := typeNameOf(method.ReturnType)
	if !ok || result != name {
		return false
	}
	value := method.Body.Body[0]
	if ret, ok := value.(*ast.ReturnStatement); ok {
		value = ret.Argument
	}
	if _, nilLiteral := value.(*ast.NilLiteral); nilLiteral && name == "nil" {
		return true
	}
	parameter, parameterOK := method.Params[0].Name.(*ast.Identifier)
	identifier, identifierOK := value.(*ast.Identifier)
	return parameterOK && identifierOK && parameter.Name == identifier.Name
}

// Fold only the canonical library's identity declarations into the implicit
// host capability. The host declaration remains available before dependencies
// are lowered, independent of import order. Source files are left untouched.
func normalizeCanonicalPrimitiveClones(scope *pkgScope, module *ast.Module) *ast.Module {
	if kernelHashScope == nil || ifaceNamed("Clone", scope.ifaces, scope.structs) != kernelHashScope.ifaces["Clone"] {
		return module
	}
	copy := *module
	copy.Body = nil
	for _, statement := range module.Body {
		if !canonicalPrimitiveClone(scope.full, statement) {
			copy.Body = append(copy.Body, statement)
		}
	}
	return &copy
}

func rejectPrimitiveCloneRedefinitions(scope *pkgScope, module *ast.Module) error {
	if kernelHashScope == nil || scope.full == "able.kernel" {
		return nil
	}
	canonical := kernelHashScope.ifaces["Clone"]
	for _, statement := range module.Body {
		impl, ok := statement.(*ast.ImplementationDefinition)
		if !ok || impl.InterfaceName == nil || impl.ImplName != nil {
			continue // A named one is chosen where it is wanted (§14.1.7).
		}
		iface := ifaceNamed(impl.InterfaceName.Name, scope.ifaces, scope.structs)
		if iface != canonical {
			continue
		}
		typ, err := resolveTypeEnv(impl.TargetType, scope.structs, scope.ifaces, nil)
		if err == nil && (typ.kind == kindHostHandle || typ.numeric() || typ.character || typ.kind == kindBool || typ.kind == kindString || typ.kind == kindNil) {
			return fmt.Errorf("%s:%d: cannot redefine the implicit primitive Clone implementation", sourceFile(impl, scope.full), lineOf(impl))
		}
	}
	return nil
}

// The host supplies these implicit primitive implementations (v12 14.1.7).
// Reuse ordinary interface lowering so captured dictionaries and Self returns
// have exactly the same representation as source implementations.
func supplyKernelPrimitiveClone(full string, module *ast.Module) {
	if full != "able.kernel" {
		return
	}
	for _, name := range []string{"bool", "char", "String", "i8", "i16", "i32", "i64", "i128", "u8", "u16", "u32", "u64", "u128", "f32", "f64", "nil"} {
		typ := ast.Ty(name)
		method := ast.NewFunctionDefinition(ast.ID("clone"),
			[]*ast.FunctionParameter{ast.NewFunctionParameter(ast.ID("self"), typ)},
			ast.Block(ast.ID("self")), typ, nil, nil, false, false)
		implementation := ast.NewImplementationDefinition(ast.ID("Clone"), typ,
			[]*ast.FunctionDefinition{method}, nil, nil, nil, nil, false)
		module.Body = append(module.Body, implementation)
	}
}
