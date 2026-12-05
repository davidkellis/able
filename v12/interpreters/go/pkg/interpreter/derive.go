package interpreter

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) validateDynamicDerivedFields(def *ast.ImplementationDefinition, target ast.TypeExpression, env *runtime.Environment) error {
	name := def.InterfaceName.Name
	for _, component := range def.DerivedFields {
		subject := canonicalizeTypeExpression(component.Type, env, i.typeAliases)
		iface := ast.TypeExpression(ast.Ty(name))
		if len(def.InterfaceArgs) != 0 {
			iface = ast.Gen(iface, subject)
		}
		if err := i.checkDynamicDeriveInterface(subject, target, def.ImplName == nil, constraintSpec{ifaceType: iface}); err != nil {
			label := "member " + ast.TypeLabel(subject)
			if component.Name != "" {
				label = fmt.Sprintf("field '%s' of type %s", component.Name, ast.TypeLabel(subject))
			}
			return fmt.Errorf("cannot derive %s for %s: %s does not implement %s", name, ast.TypeLabel(def.TargetType), label, name)
		}
	}
	return nil
}

func (i *Interpreter) checkDynamicDeriveInterface(subject, target ast.TypeExpression, allowsSelf bool, spec constraintSpec) error {
	if allowsSelf && typeExpressionsEqual(subject, target) {
		return nil
	}
	iface, _ := parseTypeExpression(spec.ifaceType)
	if iface.name == "Eq" || iface.name == "PartialEq" {
		switch typ := subject.(type) {
		case *ast.NullableTypeExpression:
			return i.checkDynamicDeriveInterface(typ.InnerType, target, allowsSelf, spec)
		case *ast.UnionTypeExpression:
			for _, member := range typ.Members {
				if err := i.checkDynamicDeriveInterface(member, target, allowsSelf, spec); err != nil {
					return err
				}
			}
			return nil
		}
	}
	return i.enforceConstraintSpecSubject(spec, subject)
}

func (i *Interpreter) expandDerivedImplementations(module *ast.Module, env *runtime.Environment) error {
	return derive.Expand(module, i.deriveLookup(env), nil)
}

func (i *Interpreter) deriveLookup(env *runtime.Environment) derive.Lookup {
	return func(name string) (ast.Statement, derive.Lookup) {
		if iface := i.interfaces[name]; iface != nil && strings.HasPrefix(name, kernelPackageName+".") {
			return iface.Node, nil
		}
		if def, ok := env.StructDefinition(name); ok && def != nil {
			return def.Node, nil
		}
		if value, err := env.Get(name); err == nil {
			switch def := value.(type) {
			case *runtime.UnionDefinitionValue:
				return def.Node, nil
			case runtime.UnionDefinitionValue:
				return def.Node, nil
			case *runtime.InterfaceDefinitionValue:
				return def.Node, nil
			case runtime.InterfaceDefinitionValue:
				return def.Node, nil
			}
		}
		if alias := i.typeAliases[name]; alias != nil {
			return alias, nil
		}
		return nil, nil
	}
}
