package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) namedImplRequiresImplicitSelf(impl *ast.ImplementationDefinition, methodSet *runtime.MethodSet) bool {
	target, ok := impl.TargetType.(*ast.SimpleTypeExpression)
	if !ok || target.Name == nil || len(impl.InterfaceArgs) != 0 {
		return false
	}
	plan := i.methodSetConstraintPlan(methodSet)
	if _, generic := plan.genericNames[target.Name.Name]; !generic {
		return false
	}
	name := i.canonicalInterfaceName(impl.InterfaceName.Name)
	for _, requirement := range plan.constraints {
		subject, ok := requirement.subject.(*ast.SimpleTypeExpression)
		if !ok || subject.Name == nil || (subject.Name.Name != target.Name.Name && subject.Name.Name != "Self") {
			continue
		}
		if iface, ok := parseTypeExpression(requirement.ifaceType); ok && len(iface.typeArgs) == 0 && i.canonicalInterfaceName(iface.name) == name {
			return true
		}
	}
	return false
}

// attachImplMethodContext gives each implementation method its impl context.
// Interface defaults get a copy marked defaultBody (spec 10.3.4).
func attachImplMethodContext(methods map[string]runtime.Value, ctx *implMethodContext) {
	if ctx == nil {
		return
	}
	defaultCtx := *ctx
	defaultCtx.defaultBody = true
	for _, method := range methods {
		switch fn := method.(type) {
		case *runtime.FunctionValue:
			if fn == nil {
				continue
			}
			wrapped := runtime.NewEnvironment(fn.Closure)
			if fn.InterfaceDefault {
				wrapped.SetRuntimeData(&defaultCtx)
			} else {
				wrapped.SetRuntimeData(ctx)
			}
			fn.Closure = wrapped
		case *runtime.FunctionOverloadValue:
			if fn == nil {
				continue
			}
			for _, entry := range fn.Overloads {
				if entry == nil {
					continue
				}
				wrapped := runtime.NewEnvironment(entry.Closure)
				wrapped.SetRuntimeData(ctx)
				entry.Closure = wrapped
			}
		}
	}
}
