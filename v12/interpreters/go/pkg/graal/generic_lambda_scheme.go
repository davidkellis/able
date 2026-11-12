package graal

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// Reuse canonical alias/constructor identities, while retaining each binder's
// position (ordinary specificity wildcards deliberately forget that relation).
func (g *gen) genericLambdaScheme(plan *genericLambdaPlan, lambda *ast.LambdaExpression) (string, bool) {
	variables := map[string]callableShape{}
	for name, typ := range plan.ambient {
		copy := typ
		variables[name] = callableShape{concrete: &copy}
	}
	if plan.template.self.kind != kindVoid {
		copy := plan.template.self
		variables["Self"] = callableShape{concrete: &copy}
	}
	var key strings.Builder
	fmt.Fprintf(&key, "forall:%d;", len(plan.template.typeParams))
	for index, name := range plan.template.typeParams {
		variables[name] = callableShape{constructor: fmt.Sprintf("parameter:%d", index)}
	}
	for index, name := range plan.template.typeParams {
		requirements, known := g.genericLambdaRequirements(plan, name, variables)
		if !known {
			return "", false
		}
		for _, requirement := range requirements {
			fmt.Fprintf(&key, "requires:%d:%q;", index, requirement)
		}
	}
	if !g.appendMethodValueRequirements(&key, plan, variables) {
		return "", false
	}
	for _, parameter := range lambda.Params {
		shape := typeCallableShape(paramTypeExpr(parameter), variables, g.structs, g.ifaces, 0)
		if !appendGenericSchemeShape(&key, shape) {
			return "", false
		}
	}
	result := lambda.ReturnType
	if result == nil {
		result = g.genericLambdaResultPattern(lambda)
	}
	if result == nil {
		return "", false
	}
	key.WriteString("returns:")
	if !appendGenericSchemeShape(&key, typeCallableShape(result, variables, g.structs, g.ifaces, 0)) {
		return "", false
	}
	return key.String(), true
}

func appendGenericSchemeShape(key *strings.Builder, shape callableShape) bool {
	if shape.concrete != nil && !genericSchemeContainsBinder(shape) {
		typ := valueType(*shape.concrete)
		fmt.Fprintf(key, "type:%d:%q:%q;", typ.kind, typeKey(typ), dictionarySpecKey(typ))
		return true
	}
	if shape.constructor != "" {
		fmt.Fprintf(key, "%q[", shape.constructor)
		for _, child := range shape.children {
			if !appendGenericSchemeShape(key, child) {
				return false
			}
		}
		key.WriteString("];")
		return true
	}
	if shape.concrete == nil || shape.wild {
		return false
	}
	typ := valueType(*shape.concrete)
	fmt.Fprintf(key, "type:%d:%q:%q;", typ.kind, typeKey(typ), dictionarySpecKey(typ))
	return true
}

func genericSchemeContainsBinder(shape callableShape) bool {
	if strings.HasPrefix(shape.constructor, "parameter:") {
		return true
	}
	for _, child := range shape.children {
		if genericSchemeContainsBinder(child) {
			return true
		}
	}
	return false
}

// Productive direct tails cover common inferred identity/factory signatures.
// Unresolved schemes stay declaration-local instead of guessing a forall type.
func (g *gen) genericLambdaResultPattern(lambda *ast.LambdaExpression) ast.TypeExpression {
	body := lambdaBlock(lambda)
	if body == nil || len(body.Body) == 0 {
		return ast.Ty("void")
	}
	for _, statement := range body.Body[:len(body.Body)-1] {
		returned := false
		ast.Walk(statement, func(node ast.Node) bool {
			switch node.(type) {
			case *ast.LambdaExpression, *ast.FunctionDefinition, *ast.SpawnExpression, *ast.IteratorLiteral:
				return false
			case *ast.ReturnStatement:
				returned = true
			}
			return !returned
		})
		if returned {
			return nil
		}
	}
	last := body.Body[len(body.Body)-1]
	if returned, ok := last.(*ast.ReturnStatement); ok {
		if returned.Argument == nil {
			return ast.Ty("void")
		}
		last = returned.Argument
	}
	if name, ok := last.(*ast.Identifier); ok {
		for _, parameter := range lambda.Params {
			id, err := paramIdent(parameter)
			if err == nil && id == name.Name {
				return paramTypeExpr(parameter)
			}
		}
		if name.Name == "void" {
			return ast.Ty("void")
		}
		if captured, ok := g.lookupBinding(name.Name); ok {
			expr, _ := resolvedTypeExpression(captured.typ)
			return expr
		}
	}
	switch value := last.(type) {
	case *ast.NilLiteral:
		return ast.Ty("nil")
	case *ast.StringLiteral:
		return ast.Ty("String")
	case *ast.BooleanLiteral:
		return ast.Ty("bool")
	case *ast.IntegerLiteral:
		typ, err := g.integerLiteralType(value)
		if err == nil {
			expr, _ := typeExprOf(typ)
			return expr
		}
	}
	return nil
}
