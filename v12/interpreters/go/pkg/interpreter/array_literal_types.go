package interpreter

import (
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/runtime"
)

func (i *Interpreter) noteDynamicArrayLiteralType(expression ast.Expression, annotation ast.TypeExpression) {
	literal, ok := expression.(*ast.ArrayLiteral)
	if !ok {
		return
	}
	if annotation != nil {
		i.dynamicArrayLiteralTypes.Store(literal, annotation)
	}
}

func (i *Interpreter) newArrayLiteralValue(node *ast.ArrayLiteral, elements []runtime.Value, env *runtime.Environment) *runtime.ArrayValue {
	value := i.newArrayValue(elements, len(elements))
	if node == nil || value.State == nil {
		return value
	}
	element := i.checkedArrayUnionElementType(node)
	if element == nil {
		if annotation, found := i.dynamicArrayLiteralTypes.Load(node); found {
			typ := annotation.(ast.TypeExpression)
			typ = i.canonicalizeTypeExpressionCached(typ, env, i.typeExpressionReferencesAliasCached(typ))
			if generic, ok := typ.(*ast.GenericTypeExpression); ok && len(generic.Arguments) == 1 &&
				normalizeKernelAliasName(cachedSimpleTypeName(generic.Base)) == "Array" {
				element = generic.Arguments[0]
			}
		}
	}
	if element == nil {
		return value
	}
	element = resolveRuntimeTypeBindings(element, env, make(map[string]struct{}))
	if !assignmentTypeIsConcrete(element) {
		return value
	}
	members := i.assignmentUnionMembers(element)
	if len(members) == 0 {
		return value
	}
	for _, actual := range elements {
		if !i.matchesType(element, actual) {
			return value
		}
	}
	switch element.(type) {
	case *ast.SimpleTypeExpression, *ast.GenericTypeExpression:
		element = ast.NewUnionTypeExpression(i.flattenAssignmentUnionMembers(members, make(map[string]bool), nil))
	}
	value.State.DeclaredElementType = element
	return value
}
