package typechecker

import (
	"fmt"
	"strings"

	"able/interpreter-go/pkg/ast"
)

// hostInteropDiagnostics checks a module's preludes and extern bodies for the
// compilation target (spec 16.1, 16.2, 16.6). Without a target only the
// placement rules apply.
func (c *Checker) hostInteropDiagnostics(module *ast.Module, target ast.HostTarget) []Diagnostic {
	var diags []Diagnostic
	add := func(node ast.Node, format string, args ...any) {
		diags = append(diags, Diagnostic{Message: "typechecker: " + fmt.Sprintf(format, args...), Node: node})
	}
	topLevel := map[ast.Node]bool{}
	hosted := false
	for _, stmt := range module.Body {
		topLevel[stmt] = true
	}
	ast.Walk(module, func(node ast.Node) bool {
		switch node := node.(type) {
		case *ast.PreludeStatement:
			if !topLevel[node] {
				add(node, "a prelude is only allowed at package scope (spec 16.1.1)")
			}
		case *ast.ExternFunctionBody:
			hosted = true
			if !topLevel[node] {
				add(node, "an extern function is only allowed at package scope (spec 16.5)")
			}
		}
		return true
	})
	if !hosted || target == "" {
		return diags
	}
	provided := map[string]bool{}
	for _, stmt := range module.Body {
		switch def := stmt.(type) {
		case *ast.FunctionDefinition:
			provided[c.hostSignature(def)] = true
		case *ast.ExternFunctionBody:
			if def.Target != target || def.Signature == nil {
				continue
			}
			provided[c.hostSignature(def.Signature)] = true
			c.checkHostSignature(def, target, add)
		}
	}
	for _, stmt := range module.Body {
		if def, ok := stmt.(*ast.ExternFunctionBody); ok && def.Signature != nil && def.Signature.ID != nil && !provided[c.hostSignature(def.Signature)] {
			provided[c.hostSignature(def.Signature)] = true
			add(def, "extern function '%s' has no %s body and no Able body to fall back on (spec 16.6)", def.Signature.ID.Name, target)
		}
	}
	return diags
}

// hostSignature identifies the function whose bodies for several targets
// belong together: overloads differ in their parameter types.
func (c *Checker) hostSignature(fn *ast.FunctionDefinition) string {
	if fn == nil || fn.ID == nil {
		return ""
	}
	parts := []string{fn.ID.Name}
	for _, param := range fn.Params {
		parts = append(parts, formatType(expandAliasForUnion(c.resolveTypeReference(hostParameterType(param)))))
	}
	return strings.Join(parts, "\x00")
}

func hostParameterType(param *ast.FunctionParameter) ast.TypeExpression {
	if param == nil {
		return nil
	}
	if typed, ok := param.Name.(*ast.TypedPattern); ok && param.ParamType == nil {
		return typed.TypeAnnotation
	}
	return param.ParamType
}

func (c *Checker) checkHostSignature(def *ast.ExternFunctionBody, target ast.HostTarget, add func(ast.Node, string, ...any)) {
	fn := def.Signature
	if len(fn.GenericParams) != 0 || len(fn.InferredGenericParams) != 0 || len(fn.WhereClause) != 0 {
		add(def, "extern function '%s' cannot have type parameters: host bodies take the types spec 16.2 maps", functionName(fn))
		return
	}
	check := func(expr ast.TypeExpression, result bool) {
		if expr == nil {
			return
		}
		typ := c.resolveTypeReference(expr)
		if success, ok := resultSuccessType(expandAliasForUnion(typ)); ok && result {
			typ = success
		}
		if !hostMappedType(typ) {
			position := "parameter"
			if result {
				position = "result"
			}
			add(expr, "extern function '%s' has a %s of type %s, which has no %s mapping (spec 16.2); convert it in an Able wrapper", functionName(fn), position, formatType(typ), target)
		}
	}
	for _, param := range fn.Params {
		check(hostParameterType(param), false)
	}
	check(fn.ReturnType, true)
}

// hostMappedType reports the core types spec 16.2 maps to host types.
func hostMappedType(typ Type) bool {
	switch t := normalizeSpecialType(expandAliasForUnion(typ)).(type) {
	case nil, UnknownType:
		return true // reported where it is written
	case PrimitiveType, IntegerType, FloatType:
		return true
	case ArrayType:
		return hostMappedType(t.Element)
	case NullableType:
		return hostMappedType(t.Inner)
	default:
		return isVoidType(t)
	}
}
