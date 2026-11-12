package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// 4.2.1 and 14.1.7 define these primitive capabilities. Host identity is a
// language boundary; arbitrary nominal names never receive this treatment.
func supplyKernelHostHandles(full string, module *ast.Module) {
	if full != "able.kernel" {
		return
	}
	for _, name := range []string{"IoHandle", "ProcHandle"} {
		typ := ast.Ty(name)
		self := ast.NewFunctionParameter(ast.ID("self"), typ)
		other := ast.NewFunctionParameter(ast.ID("other"), typ)
		eq := ast.NewFunctionDefinition(ast.ID("eq"), []*ast.FunctionParameter{self, other},
			ast.Block(ast.NewBinaryExpression("==", ast.ID("self"), ast.ID("other"))), ast.Ty("bool"), nil, nil, false, false)
		module.Body = append(module.Body, ast.NewImplementationDefinition(ast.ID("Eq"), typ, []*ast.FunctionDefinition{eq}, nil, nil, nil, nil, false))
		helperName := "$host_identity_" + name
		helper := ast.NewFunctionDefinition(ast.ID(helperName), []*ast.FunctionParameter{ast.NewFunctionParameter(ast.ID("value"), typ)}, nil, ast.Ty("u32"), nil, nil, false, true)
		module.Body = append(module.Body, ast.NewExternFunctionBody(ast.HostTargetJava, helper, `return Integer.toUnsignedLong(System.identityHashCode(value));`))
		identity := ast.NewFunctionCall(ast.ID(helperName), []ast.Expression{ast.ID("self")}, nil, false)
		write := ast.NewFunctionCall(ast.NewMemberAccessExpression(ast.ID("state"), ast.ID("write_u32")), []ast.Expression{identity}, nil, false)
		hash := ast.NewFunctionDefinition(ast.ID("hash"), []*ast.FunctionParameter{self, ast.NewFunctionParameter(ast.ID("state"), ast.Ty("Hasher"))}, ast.Block(write), ast.Ty("void"), nil, nil, false, false)
		module.Body = append(module.Body, ast.NewImplementationDefinition(ast.ID("Hash"), typ, []*ast.FunctionDefinition{hash}, nil, nil, nil, nil, false))
	}
}

func rejectHostHandleCapabilityRedefinitions(scope *pkgScope, module *ast.Module) error {
	if kernelHashScope == nil || scope.full == "able.kernel" {
		return nil
	}
	for _, statement := range module.Body {
		impl, ok := statement.(*ast.ImplementationDefinition)
		if !ok || impl.InterfaceName == nil {
			continue
		}
		iface := ifaceNamed(impl.InterfaceName.Name, scope.ifaces, scope.structs)
		for _, name := range []string{"Eq", "Hash", "Ord", "Default"} {
			if iface == nil || iface != kernelHashScope.ifaces[name] {
				continue
			}
			typ, err := resolveTypeEnv(impl.TargetType, scope.structs, scope.ifaces, nil)
			if err == nil && typ.kind == kindHostHandle {
				return fmt.Errorf("%s:%d: cannot define %s for an opaque host primitive", scope.full, lineOf(impl), name)
			}
		}
	}
	return nil
}
