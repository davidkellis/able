package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// Aliases are transparent, but their argument order, fixed arguments and
// constraints still belong to the qualifier's declaration.
func factoryNominalOwner(expr ast.TypeExpression, seen map[ast.TypeExpression]bool) (*structTemplate, *unionTemplate) {
	if expr == nil || seen[expr] {
		return nil, nil
	}
	seen[expr] = true
	if applied, ok := expr.(*ast.GenericTypeExpression); ok {
		expr = applied.Base
	}
	name, ok := typeNameOf(expr)
	if !ok {
		return nil, nil
	}
	if structure, union := structTemplates[name], unionTemplates[name]; structure != nil || union != nil {
		return structure, union
	}
	previous := currentTypes()
	defer previous.activate()
	if alias := aliasTemplates[name]; alias != nil {
		if alias.home != nil {
			alias.home.types.activate()
		}
		return factoryNominalOwner(alias.target, seen)
	}
	if target := typeAliases[name]; target != nil {
		if home := aliasHomes[name]; home != nil {
			home.types.activate()
		}
		return factoryNominalOwner(target, seen)
	}
	return nil, nil
}

func factoryQualifierParameters(owner string) []string {
	if alias := aliasTemplates[owner]; alias != nil {
		return alias.params
	}
	if structure := structTemplates[owner]; structure != nil {
		return structure.typeParams
	}
	if union := unionTemplates[owner]; union != nil {
		return union.params
	}
	return nil
}

func (g *gen) validateFactoryQualifier(owner string, self valType, explicit []ast.TypeExpression) error {
	names := factoryQualifierParameters(owner)
	if len(names) == 0 {
		return nil
	}
	if len(explicit) != 0 {
		typ, err := g.typeOf(&ast.GenericTypeExpression{Base: ast.Ty(owner), Arguments: explicit[:len(names)]})
		if err != nil {
			return err
		}
		if !typ.same(self) {
			return fmt.Errorf("factory result does not match qualifier %s", owner)
		}
		return nil
	}
	args := make([]ast.TypeExpression, len(names))
	params := map[string]bool{}
	for i, name := range names {
		args[i], params[name] = ast.Ty(name), true
	}
	expr := &ast.GenericTypeExpression{Base: ast.Ty(owner), Arguments: args}
	bound := map[string]valType{}
	if err := bindExactTypePattern(expr, self, bound, params, g.structs, g.ifaces); err != nil {
		return err
	}
	typ, err := resolveTypeEnv(expr, g.structs, g.ifaces, bound)
	if err != nil {
		return err
	}
	if !typ.same(self) {
		return fmt.Errorf("factory result does not match qualifier %s", owner)
	}
	return nil
}
