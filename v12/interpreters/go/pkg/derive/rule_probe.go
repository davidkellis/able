package derive

import (
	"errors"
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// RuleProbe writes a package that derives with every rule of a module for a
// struct with one field of an unknown type, which has only what the rule asks
// of its fields, or for a union of such a type and a struct without fields. Checking it checks the rules where they stand: the code keeps
// their positions. owner is the module's package. The result is nil for a
// module without rules.
func RuleProbe(owner string, module *ast.Module, packages map[string]*ast.Module, origins map[ast.Node]string) (*ast.Module, map[ast.Node]string, ast.Node, error) {
	rules := moduleRules(module)
	if len(rules) == 0 {
		return nil, nil, nil, nil
	}
	probe := ast.NewModule(nil, nil, nil)
	probeOrigins := map[ast.Node]string{}
	set := newPackageSet(probe, packages)
	set.probing = true
	set.owners = map[ast.Statement]string{}
	for _, statement := range module.Body {
		set.owners[statement] = owner
	}
	if packages[owner] != module { // a file that is checked by itself
		set.packages = map[string]*ast.Module{owner: module}
	}
	for index, rule := range rules {
		var iface *ast.InterfaceDefinition
		for _, statement := range module.Body {
			if def, ok := statement.(*ast.InterfaceDefinition); ok && def.ID != nil && def.ID.Name == rule.InterfaceName.Name {
				iface = def
			}
		}
		if iface == nil {
			continue
		}
		name := fmt.Sprintf("%s%s%d", rule.Parameter.Name, ruleMark, index+1)
		field := "Field" + ruleMark
		held := ast.NewStructFieldDefinition(ast.Ty(field), ast.ID("value"))
		var decl ast.Statement = ast.NewStructDefinition(ast.ID(name), []*ast.StructFieldDefinition{held}, ast.StructKindNamed, []*ast.GenericParameter{ast.GenericParam(field)}, nil, false)
		if rule.IsUnion {
			empty := ast.NewStructDefinition(ast.ID("Empty"+name), nil, ast.StructKindSingleton, nil, nil, false)
			ast.SetSpan(empty, rule.Span())
			probeOrigins[empty] = origins[rule]
			probe.Body = append(probe.Body, empty)
			decl = ast.NewUnionDefinition(ast.ID(name), []ast.TypeExpression{ast.Ty(empty.ID.Name), ast.Ty(field)}, []*ast.GenericParameter{ast.GenericParam(field)}, nil, false)
		}
		ast.SetSpan(decl, rule.Span())
		local, _ := set.localName(owner, module, iface.ID.Name)
		impl := ast.NewImplementationDefinition(ast.ID(local), ast.Gen(ast.Ty(name), ast.Ty(field)), nil, nil, []*ast.GenericParameter{ast.GenericParam(field)}, nil, nil, false)
		for _, arg := range rule.InterfaceArgs {
			parameter, _ := namedType(arg)
			impl.GenericParams = append(impl.GenericParams, ast.GenericParam(parameter+ruleMark))
			impl.InterfaceArgs = append(impl.InterfaceArgs, ast.Ty(parameter+ruleMark))
		}
		if rule.KindField != nil {
			impl.KindField = ast.Str(rule.KindField.Name)
		}
		impl.Derived = true
		ast.SetSpan(impl, rule.Span())
		probe.Body = append(probe.Body, decl)
		if err := set.applyRule(impl, iface, moduleScope(probe, nil), nil); err != nil {
			var mistake *ruleError
			if errors.As(err, &mistake) && mistake.node != nil {
				return nil, nil, mistake.node, fmt.Errorf("the derive rule for %s: %w", iface.ID.Name, mistake)
			}
			return nil, nil, rule, err
		}
		impl.Derived = false // an ordinary implementation, for messages
		probeOrigins[decl] = origins[rule]
		markGenerated(impl, origins[rule], probeOrigins, func(node ast.Node) ast.Span {
			if node.Span() == (ast.Span{}) {
				return rule.Span()
			}
			return node.Span()
		})
		probe.Body = append(probe.Body, impl)
	}
	return probe, probeOrigins, nil, nil
}

// tryRules writes the methods of the module's rules once, so that a mistake in
// a rule is found where it stands rather than at each derive.
func (set *packageSet) tryRules() (ast.Node, error) {
	owner := ""
	for name, module := range set.packages {
		if module == set.module {
			owner = name
		}
	}
	_, _, rule, err := RuleProbe(owner, set.module, set.packages, nil)
	return rule, err
}
