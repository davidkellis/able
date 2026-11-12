package typechecker

import (
	"fmt"
	"math/big"
	"strconv"

	"able/interpreter-go/pkg/ast"
)

// Spec 6.1.1 rule 4: inside generic code an unsuffixed literal next to a
// value of a type parameter `T` bounded by Numeric (or expected as a `T`)
// adopts `T`. Whether it fits is an obligation of each instantiation, checked
// where `T` is bound.

// genericLiteralRegistry records, per generic function, the literals that
// adopt each of its type parameters. A program checker shares one registry
// across modules so callers in other packages see a callee's literals.
type genericLiteralRegistry struct {
	fits map[*ast.FunctionDefinition]map[string][]genericLiteralFit
}

type genericLiteralFit struct {
	integer *big.Int
	float   float64
	isFloat bool
	node    ast.Node
}

type pendingGenericLiteralCall struct {
	definition *ast.FunctionDefinition
	param      string
	subject    Type
	node       ast.Node
}

func newGenericLiteralRegistry() *genericLiteralRegistry {
	return &genericLiteralRegistry{fits: map[*ast.FunctionDefinition]map[string][]genericLiteralFit{}}
}

// numericTypeParameter reports a type parameter in scope whose bounds include
// Numeric or an interface derived from it.
func (c *Checker) numericTypeParameter(t Type) (TypeParameterType, bool) {
	param, ok := normalizeSpecialType(t).(TypeParameterType)
	if !ok || param.ParameterName == "" {
		return TypeParameterType{}, false
	}
	for _, bound := range c.typeParamConstraints(param.ParameterName) {
		iface, _, ok := resolveInterfaceDecl(bound, nil)
		if !ok {
			continue
		}
		if iface.InterfaceName == "Numeric" || interfaceDeclInheritsFrom(iface, "Numeric", map[string]bool{}) {
			return param, true
		}
	}
	return TypeParameterType{}, false
}

// adoptGenericLiteral lets every literal in a literal-only expression adopt
// the numeric type parameter `param` and records the fit obligations for the
// enclosing generic function.
func (c *Checker) adoptGenericLiteral(expr ast.Expression, param TypeParameterType) Type {
	var definition *ast.FunctionDefinition
	if n := len(c.functionGenericStack); n > 0 {
		definition = c.functionGenericStack[n-1].def
	}
	c.walkGenericLiteral(expr, param, definition, false)
	return param
}

func (c *Checker) walkGenericLiteral(expr ast.Expression, param TypeParameterType, definition *ast.FunctionDefinition, negative bool) {
	switch e := expr.(type) {
	case *ast.IntegerLiteral:
		c.infer.set(e, param)
		if e.Value != nil {
			value := new(big.Int).Set(e.Value)
			if negative {
				value.Neg(value)
			}
			c.recordGenericLiteral(definition, param, genericLiteralFit{integer: value, node: e})
		}
	case *ast.FloatLiteral:
		c.infer.set(e, param)
		c.recordGenericLiteral(definition, param, genericLiteralFit{float: e.Value, isFloat: true, node: e})
	case *ast.UnaryExpression:
		c.walkGenericLiteral(e.Operand, param, definition, !negative)
		c.infer.set(e, param)
	case *ast.BinaryExpression:
		c.walkGenericLiteral(e.Left, param, definition, false)
		if untypedValueOperators[e.Operator] {
			c.walkGenericLiteral(e.Right, param, definition, false)
		}
		c.infer.set(e, param)
	}
}

func (c *Checker) recordGenericLiteral(definition *ast.FunctionDefinition, param TypeParameterType, fit genericLiteralFit) {
	if definition == nil || c.genericLiterals == nil {
		return
	}
	byParam := c.genericLiterals.fits[definition]
	if byParam == nil {
		byParam = map[string][]genericLiteralFit{}
		c.genericLiterals.fits[definition] = byParam
	}
	byParam[param.ParameterName] = append(byParam[param.ParameterName], fit)
}

// noteGenericLiteralCall remembers, for a call of a generic function, the
// concrete type each constrained parameter takes, to check the callee's
// literals once every body in the module has been checked.
func (c *Checker) noteGenericLiteralCall(definition *ast.FunctionDefinition, obligations []ConstraintObligation) {
	if definition == nil {
		return
	}
	for _, ob := range obligations {
		if ob.TypeParam == "" || ob.Subject == nil {
			continue
		}
		c.pendingGenericLiterals = append(c.pendingGenericLiterals, pendingGenericLiteralCall{
			definition: definition,
			param:      ob.TypeParam,
			subject:    ob.Subject,
			node:       ob.Node,
		})
	}
}

func (c *Checker) resolveGenericLiteralCalls() []Diagnostic {
	if c.genericLiterals == nil {
		return nil
	}
	var diags []Diagnostic
	reported := map[ast.Node]map[string]bool{}
	for _, call := range c.pendingGenericLiterals {
		fits := c.genericLiterals.fits[call.definition][call.param]
		target, ok := primitiveNumericTarget(call.subject)
		if len(fits) == 0 || !ok {
			continue
		}
		for _, fit := range fits {
			msg := genericLiteralMisfit(fit, target)
			if msg == "" {
				continue
			}
			if reported[call.node] == nil {
				reported[call.node] = map[string]bool{}
			}
			if reported[call.node][msg] {
				continue
			}
			reported[call.node][msg] = true
			name := "function"
			if call.definition.ID != nil {
				name = call.definition.ID.Name
			}
			diags = append(diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: %s (%s = %s in %s)", msg, call.param, typeName(target), name),
				Node:    call.node,
			})
		}
	}
	return diags
}

func genericLiteralMisfit(fit genericLiteralFit, target Type) string {
	switch t := target.(type) {
	case FloatType:
		if fit.isFloat && t.Suffix == "f32" && !floatLiteralFitsF32(fit.float) {
			return fmt.Sprintf("literal %s does not fit in f32", strconv.FormatFloat(fit.float, 'g', -1, 64))
		}
		return ""
	case IntegerType:
		if fit.isFloat {
			return fmt.Sprintf("literal %s does not fit in %s", strconv.FormatFloat(fit.float, 'g', -1, 64), t.Suffix)
		}
		if _, msg := integerLiteralFit(fit.node, fit.integer, t); msg != "" {
			return msg
		}
	}
	return ""
}
