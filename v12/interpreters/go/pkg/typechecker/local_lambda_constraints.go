package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

func completeMonomorphicFunctionType(fn FunctionType) bool {
	return len(fn.TypeParams) == 0 &&
		len(fn.Where) == 0 &&
		exactTypeEquivalent(fn, fn)
}

func (c *Checker) constrainLocalLambdaArgument(
	env *Environment,
	identifier *ast.Identifier,
	expected FunctionType,
) ([]Diagnostic, Type, bool) {
	if env == nil || identifier == nil || identifier.Name == "" ||
		!completeMonomorphicFunctionType(expected) {
		return nil, nil, false
	}
	binding, ok := env.lookupLocalLambda(identifier.Name)
	if !ok || binding == nil || c.keepsLoadedTypes(binding.expression, c.context) {
		return nil, nil, false
	}
	diags, constrained := c.constrainLocalLambdaBinding(identifier.Name, binding, expected, identifier)
	return diags, constrained, true
}

func (c *Checker) inferLocalLambdaInvocation(
	env *Environment,
	identifier *ast.Identifier,
	arguments []ast.Expression,
	argumentTypes []Type,
	expectedReturn Type,
) ([]Diagnostic, Type, bool) {
	if env == nil || identifier == nil || identifier.Name == "" {
		return nil, nil, false
	}
	binding, ok := env.lookupLocalLambda(identifier.Name)
	if !ok || binding == nil || binding.expression == nil || c.keepsLoadedTypes(binding.expression, c.context) ||
		len(arguments) != len(binding.expression.Params) ||
		len(argumentTypes) != len(binding.expression.Params) {
		return nil, nil, false
	}
	for _, argumentType := range argumentTypes {
		if argumentType == nil || !exactTypeEquivalent(argumentType, argumentType) {
			return nil, nil, false
		}
	}
	c.openLambdaNumbers(binding, arguments, argumentTypes)
	provisional := FunctionType{
		Params: argumentTypes,
		Return: expectedReturn,
	}
	restore := c.withinTargets(binding.breakTargets)
	lambdaDiags, inferred := c.checkLambdaExpressionWithExpectedType(
		binding.declarationEnv,
		binding.expression,
		&provisional,
	)
	restore()
	inferredFunction, ok := inferred.(FunctionType)
	if !ok || !completeMonomorphicFunctionType(inferredFunction) {
		return lambdaDiags, nil, false
	}
	if binding.signature == nil {
		signature := inferredFunction
		c.decideLocalLambda(binding, &signature)
		binding.constraintNode = identifier
		binding.declarationEnv.Assign(identifier.Name, signature)
		return lambdaDiags, signature, true
	}
	constraintDiags, constrained := c.constrainLocalLambdaBinding(
		identifier.Name,
		binding,
		inferredFunction,
		identifier,
	)
	lambdaDiags = append(lambdaDiags, constraintDiags...)
	return lambdaDiags, constrained, true
}

func (c *Checker) constrainLocalLambdaBinding(
	name string,
	binding *localLambdaBinding,
	expected FunctionType,
	node ast.Node,
) ([]Diagnostic, Type) {
	if binding == nil {
		return nil, expected
	}
	if binding.signature != nil {
		if exactTypeEquivalent(*binding.signature, expected) {
			return nil, *binding.signature
		}
		diagnostic := Diagnostic{
			Severity: SeverityError,
			Code:     DiagnosticCodeCallableSignatureMismatch,
			Message: fmt.Sprintf(
				"typechecker: local lambda '%s' has conflicting callable constraints %s and %s",
				name,
				formatType(*binding.signature),
				formatType(expected),
			),
			Node: node,
		}
		if binding.constraintNode != nil {
			diagnostic.Notes = append(diagnostic.Notes, DiagnosticNote{
				Message: "first static callable constraint established here",
				Node:    binding.constraintNode,
			})
		}
		return []Diagnostic{diagnostic}, expected
	}

	restore := c.withinTargets(binding.breakTargets)
	lambdaDiags, inferred := c.checkLambdaExpressionWithExpectedType(
		binding.declarationEnv,
		binding.expression,
		&expected,
	)
	restore()
	inferredFunction, ok := inferred.(FunctionType)
	if !ok || !completeMonomorphicFunctionType(inferredFunction) {
		return lambdaDiags, inferred
	}
	signature := inferredFunction
	c.decideLocalLambda(binding, &signature)
	binding.constraintNode = node
	binding.declarationEnv.Assign(name, signature)
	return lambdaDiags, signature
}

// decideLocalLambda fixes the types of a local lambda. Those of its parameters
// are kept for the compiler, which sees the module without its imports and may
// not find the use that decided: `{ x => f(x, n) }` passed to an imported map.
func (c *Checker) decideLocalLambda(binding *localLambdaBinding, signature *FunctionType) {
	binding.signature = signature
	if c.literalTypes == nil || len(signature.Params) != len(binding.expression.Params) {
		return
	}
	for i, param := range binding.expression.Params {
		if param == nil || param.ParamType != nil {
			continue
		}
		if name, ok := param.Name.(*ast.Identifier); ok {
			if _, decided := c.literalTypes[name]; !decided {
				c.literalTypes[name] = LiteralType{File: c.nodeOrigins[name], Type: signature.Params[i]}
			}
		}
	}
}
