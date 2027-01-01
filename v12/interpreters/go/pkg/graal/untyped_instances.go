package graal

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/typechecker"
)

// untypedInstance has the checker's facts about the body of a function with
// untyped parameters, for one list of their types (spec 7.1.1).
type untypedInstance struct {
	params   []ast.TypeExpression // nil where the type is not known
	result   ast.TypeExpression
	laterUse map[laterUseKey]ast.TypeExpression
	literals map[laterUseKey]ast.TypeExpression
}

func untypedInstanceTable(result typechecker.CheckResult) map[boundReceiverKey][]*untypedInstance {
	table := map[boundReceiverKey][]*untypedInstance{}
	for _, facts := range result.Instances {
		if facts == nil || facts.Name == nil || facts.Name.Span().Start.Line == 0 {
			continue
		}
		instance := &untypedInstance{laterUse: map[laterUseKey]ast.TypeExpression{}, literals: map[laterUseKey]ast.TypeExpression{}}
		for _, param := range facts.Params {
			typ, _ := factTypeExpression(param)
			instance.params = append(instance.params, typ)
		}
		instance.result, _ = factTypeExpression(facts.Return)
		for node, typ := range facts.LaterUse {
			if expr, ok := factTypeExpression(typ); ok {
				instance.laterUse[laterUseKeyOf(node.(*ast.Identifier))] = expr
			}
		}
		for node, fact := range facts.Literals {
			if expr, ok := factTypeExpression(fact.Type); ok {
				instance.literals[laterUseKeyOf(node.(*ast.Identifier))] = expr
			}
		}
		key := boundReceiverKeyOf(facts.Name, facts.File)
		table[key] = append(table[key], instance)
	}
	return table
}

// untypedInstanceOf finds the facts for the types that fn's parameters have.
func (g *gen) untypedInstanceOf(fn *fnSig) *untypedInstance {
	if fn == nil || fn.fn == nil || fn.fn.ID == nil || len(fn.subst) == 0 {
		return nil
	}
	if checkedLaterUse.instances == nil {
		load := checkedLaterUse.loadLiterals
		if load == nil {
			return nil
		}
		checkedLaterUse.instances = map[boundReceiverKey][]*untypedInstance{}
		if result, err := load(); err == nil {
			checkedLaterUse.instances = untypedInstanceTable(result)
		}
	}
	for _, instance := range checkedLaterUse.instances[boundReceiverKeyOf(fn.fn.ID, sourceFile(fn.fn, g.file))] {
		if len(instance.params) != len(fn.params) {
			continue
		}
		fits := true
		for i, param := range instance.params {
			if param == nil {
				continue
			}
			typ, err := g.resolveFactType(param)
			fits = fits && err == nil && sameWrittenType(valueType(typ), fn.params[i])
		}
		if fits {
			return instance
		}
	}
	return nil
}

// sameWrittenType compares types apart from the implementations that a value
// carries: the checker's types do not say them.
func sameWrittenType(a, b valType) bool {
	return a.same(b) || a.kind == b.kind && a.String() == b.String()
}

// instanceLambda types the parameters of a function literal from those facts.
func (g *gen) instanceLambda(lambda *ast.LambdaExpression) *ast.LambdaExpression {
	if lambda == nil || !hasUntypedParameters(lambda.Params) {
		return nil
	}
	instance := g.untypedInstanceOf(g.fn)
	if instance == nil {
		return nil
	}
	typed := *lambda
	typed.Params = make([]*ast.FunctionParameter, len(lambda.Params))
	for i, param := range lambda.Params {
		copied := *param
		if name, ok := param.Name.(*ast.Identifier); ok && param.ParamType == nil {
			if copied.ParamType = instance.literals[laterUseKeyOf(name)]; copied.ParamType == nil {
				return nil
			}
		}
		typed.Params[i] = &copied
	}
	if g.contextualLambdas == nil {
		g.contextualLambdas = map[*ast.LambdaExpression]*ast.LambdaExpression{}
	}
	g.contextualLambdas[lambda] = &typed
	return &typed
}

// checkedRecursiveResult is the checker's result type for a recursive function
// whose own results do not say it.
func (g *gen) checkedRecursiveResult(fn *fnSig) (valType, bool) {
	if fn == nil || fn.fn == nil || fn.fn.ID == nil {
		return valType{}, false
	}
	var result ast.TypeExpression
	if instance := g.untypedInstanceOf(fn); instance != nil {
		result = instance.result
	} else {
		result, _ = checkedReturnType(fn.fn, g.file)
	}
	if result == nil {
		return valType{}, false
	}
	defer func(fn *fnSig, subst map[string]valType) { g.fn, g.subst = fn, subst }(g.fn, g.subst)
	g.fn, g.subst = fn, fn.subst
	typ, err := g.resolveFactType(result)
	return typ, err == nil
}
