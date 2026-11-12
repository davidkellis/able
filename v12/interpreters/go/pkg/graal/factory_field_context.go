package graal

import "able/interpreter-go/pkg/ast"

type factoryFieldConstraint struct {
	field ast.TypeExpression
	want  valType
}

// Retry only stalled inference. Later assignments to known bindings supply
// context directly or through a nominal factory's fields. Every initializer,
// projection and write still executes in its original source order.
func (g *gen) factoryFieldContext(name string, initializer ast.Expression, following []ast.Statement) (valType, bool) {
	template, _ := g.receiverFactoryOwner(initializer)
	var direct []valType
	var constraints []factoryFieldConstraint
	for _, statement := range following {
		g.walkFactSyntax(statement, func(node ast.Node) bool {
			switch value := node.(type) {
			case *ast.FunctionDefinition, *ast.LambdaExpression, *ast.IteratorLiteral, *ast.SpawnExpression:
				return false
			case *ast.AssignmentExpression:
				if value.Operator != ast.AssignmentAssign {
					break
				}
				target, named := value.Left.(*ast.Identifier)
				if !named {
					break
				}
				bound, known := g.lookupBinding(target.Name)
				if !known {
					break
				}
				if source, ok := value.Right.(*ast.Identifier); ok && source.Name == name {
					direct = append(direct, bound.typ)
					break
				}
				member, projection := value.Right.(*ast.MemberAccessExpression)
				if !projection || member.Safe || template == nil || template.kernelKind != kindVoid {
					break
				}
				owner, direct := member.Object.(*ast.Identifier)
				field, fieldName := member.Member.(*ast.Identifier)
				if !direct || !fieldName || owner.Name != name {
					break
				}
				for _, declaration := range template.fields {
					if declaration.name == field.Name {
						constraints = append(constraints, factoryFieldConstraint{declaration.typ, bound.typ})
					}
				}
			}
			return true
		})
	}
	var selected valType
	have := false
	for _, want := range direct {
		if have && (!selected.same(want) || conflictingTypeEvidence(selected, want)) {
			return valType{}, false
		}
		if have {
			selected = commonTypeEvidence(selected, want)
		} else {
			selected, have = want, true
		}
	}
	if len(constraints) != 0 {
		seed := map[string]valType{}
		if have {
			layout := g.layoutByClass(selected.class)
			if selected.kind != kindStruct || layout == nil || layout.template != template {
				return valType{}, false
			}
			arguments := nominalArguments(selected, layout)
			if len(arguments) != len(template.typeParams) {
				return valType{}, false
			}
			for i, name := range template.typeParams {
				seed[name] = arguments[i]
			}
		}
		projected, ok := g.solveFactoryFields(template, constraints, seed)
		if !ok || have && (!selected.same(projected) || conflictingTypeEvidence(selected, projected)) {
			return valType{}, false
		}
		if have {
			selected = commonTypeEvidence(selected, projected)
		} else {
			selected, have = projected, true
		}
	}
	if !have {
		return valType{}, false
	}
	return selected, true
}

func (g *gen) solveFactoryFields(template *structTemplate, constraints []factoryFieldConstraint, seed map[string]valType) (valType, bool) {
	previous := currentTypes()
	structs, ifaces := g.structs, g.ifaces
	if template.home != nil {
		template.home.types.activate()
		activeGlobals = previous.globals
		structs, ifaces = template.home.structs, template.home.ifaces
	}
	defer previous.activate()
	parameters := map[string]bool{}
	for _, name := range template.typeParams {
		parameters[name] = true
	}
	bound := copyEnv(seed)
	for _, constraint := range constraints {
		if err := bindTypeExpr(constraint.field, constraint.want, bound, parameters, structs, ifaces, nil); err != nil {
			return valType{}, false
		}
	}
	for _, constraint := range constraints {
		actual, err := resolveTypeEnv(constraint.field, structs, ifaces, bound)
		if err != nil || !actual.same(constraint.want) || conflictingTypeEvidence(actual, constraint.want) {
			return valType{}, false
		}
	}
	arguments := make([]valType, len(template.typeParams))
	for i, name := range template.typeParams {
		argument, known := bound[name]
		if !known {
			return valType{}, false
		}
		arguments[i] = argument
	}
	previous.activate()
	layout, err := instantiateStruct(template, arguments, g.structs, g.ifaces)
	if err != nil {
		return valType{}, false
	}
	return valType{kind: kindStruct, class: layout.className, arguments: arguments}, true
}
