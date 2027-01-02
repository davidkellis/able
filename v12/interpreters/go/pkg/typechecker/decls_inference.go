package typechecker

import (
	"slices"
	"strings"

	"able/interpreter-go/pkg/ast"
)

var reservedTypeNames = map[string]struct{}{
	"bool":        {},
	"string":      {},
	"String":      {},
	"IoHandle":    {},
	"ProcHandle":  {},
	"char":        {},
	"nil":         {},
	"void":        {},
	"Self":        {},
	"_":           {},
	"i8":          {},
	"i16":         {},
	"i32":         {},
	"i64":         {},
	"i128":        {},
	"u8":          {},
	"u16":         {},
	"u32":         {},
	"u64":         {},
	"u128":        {},
	"f32":         {},
	"f64":         {},
	"Array":       {},
	"Range":       {},
	"Iterator":    {},
	"IteratorEnd": {},
	"Result":      {},
	"Option":      {},
	"Future":      {},
	"Channel":     {},
	"Mutex":       {},
	"Error":       {},
}

type typeIdentifierOccurrence struct {
	name            string
	node            ast.Node
	fromWhereClause bool
}

type inferenceSkipReason int

const (
	skipNone inferenceSkipReason = iota
	skipAlreadyKnown
	skipReserved
	skipKnownType
)

func (c *declarationCollector) ensureFunctionGenericInference(def *ast.FunctionDefinition, scope map[string]Type) {
	if def == nil {
		return
	}
	occs := collectFunctionTypeOccurrences(def)
	inferred := c.selectInferredGenericParameters(occs, def.GenericParams, scope)
	c.showConstructorPlaces(slices.Concat(def.GenericParams, inferred), ast.SignatureTypes(def.Params, def.ReturnType), def.WhereClause)
	if len(inferred) == 0 {
		return
	}
	paramMap := make(map[string]*ast.GenericParameter, len(inferred))
	for _, param := range inferred {
		if param == nil || param.Name == nil {
			continue
		}
		param.IsInferred = true
		paramMap[param.Name.Name] = param
	}
	def.WhereClause = hoistWhereConstraints(def.WhereClause, paramMap)
	def.GenericParams = append(def.GenericParams, inferred...)
	def.InferredGenericParams = append(def.InferredGenericParams, inferred...)
}

func (c *declarationCollector) ensureSignatureGenericInference(sig *ast.FunctionSignature, scope map[string]Type) {
	if sig == nil {
		return
	}
	occs := collectSignatureTypeOccurrences(sig)
	inferred := c.selectInferredGenericParameters(occs, sig.GenericParams, scope)
	c.showConstructorPlaces(slices.Concat(sig.GenericParams, inferred), ast.SignatureTypes(sig.Params, sig.ReturnType), sig.WhereClause)
	if len(inferred) == 0 {
		return
	}
	paramMap := make(map[string]*ast.GenericParameter, len(inferred))
	for _, param := range inferred {
		if param == nil || param.Name == nil {
			continue
		}
		param.IsInferred = true
		paramMap[param.Name.Name] = param
	}
	sig.WhereClause = hoistWhereConstraints(sig.WhereClause, paramMap)
	sig.GenericParams = append(sig.GenericParams, inferred...)
	sig.InferredGenericParams = append(sig.InferredGenericParams, inferred...)
}

func (c *declarationCollector) selectInferredGenericParameters(
	occs []typeIdentifierOccurrence,
	existing []*ast.GenericParameter,
	scope map[string]Type,
) []*ast.GenericParameter {
	if len(occs) == 0 {
		return nil
	}
	known := make(map[string]struct{})
	for name := range scope {
		if name == "" {
			continue
		}
		known[name] = struct{}{}
	}
	for _, param := range existing {
		if param == nil || param.Name == nil {
			continue
		}
		known[param.Name.Name] = struct{}{}
	}
	var inferred []*ast.GenericParameter
	for _, occ := range occs {
		infer, _ := c.shouldInferGenericParameter(occ.name, known)
		if !infer {
			continue
		}
		param := newInferredGenericParameter(occ.name, occ.node)
		if param != nil && c.origins != nil && occ.node != nil {
			if origin, ok := c.origins[occ.node]; ok && origin != "" {
				c.origins[param] = origin
				if param.Name != nil {
					c.origins[param.Name] = origin
				}
			}
		}
		inferred = append(inferred, param)
		known[occ.name] = struct{}{}
	}
	return inferred
}

func (c *declarationCollector) shouldInferGenericParameter(name string, known map[string]struct{}) (bool, inferenceSkipReason) {
	if name == "" {
		return false, skipReserved
	}
	if _, exists := known[name]; exists {
		return false, skipAlreadyKnown
	}
	if strings.ContainsRune(name, '.') {
		return false, skipReserved
	}
	if _, reserved := reservedTypeNames[name]; reserved {
		return false, skipReserved
	}
	if c.importedName != nil && c.importedName(name) {
		return false, skipKnownType
	}
	if c.env != nil {
		if decl, exists := c.env.Lookup(name); exists {
			switch decl.(type) {
			case FunctionType, FunctionOverloadType:
			default:
				return false, skipKnownType
			}
		}
	}
	return ast.IsTypeParameterName(name), skipNone
}

func newInferredGenericParameter(name string, node ast.Node) *ast.GenericParameter {
	id := ast.NewIdentifier(name)
	if node != nil {
		ast.SetSpan(id, node.Span())
	}
	param := ast.NewGenericParameter(id, nil)
	param.IsInferred = true
	if node != nil {
		ast.SetSpan(param, node.Span())
	}
	return param
}

func (c *declarationCollector) ensureImplementationGenericInference(def *ast.ImplementationDefinition) {
	if def == nil {
		return
	}
	occs := collectImplementationTypeOccurrences(def)
	scope := map[string]Type{
		"Self": TypeParameterType{ParameterName: "Self"},
	}
	inferred := c.selectInferredGenericParameters(occs, def.GenericParams, scope)
	if len(inferred) == 0 {
		return
	}
	paramMap := make(map[string]*ast.GenericParameter, len(inferred))
	for _, param := range inferred {
		if param == nil || param.Name == nil {
			continue
		}
		param.IsInferred = true
		paramMap[param.Name.Name] = param
	}
	def.WhereClause = hoistWhereConstraints(def.WhereClause, paramMap)
	def.GenericParams = append(def.GenericParams, inferred...)
}

func (c *declarationCollector) ensureMethodsGenericInference(def *ast.MethodsDefinition) {
	if def == nil {
		return
	}
	occs := collectMethodsTypeOccurrences(def)
	scope := map[string]Type{
		"Self": TypeParameterType{ParameterName: "Self"},
	}
	inferred := c.selectInferredGenericParameters(occs, def.GenericParams, scope)
	if len(inferred) == 0 {
		return
	}
	paramMap := make(map[string]*ast.GenericParameter, len(inferred))
	for _, param := range inferred {
		if param == nil || param.Name == nil {
			continue
		}
		paramMap[param.Name.Name] = param
	}
	def.WhereClause = hoistWhereConstraints(def.WhereClause, paramMap)
	def.GenericParams = append(def.GenericParams, inferred...)
}

func (c *declarationCollector) addSelfPatternParamsToScope(def *ast.InterfaceDefinition, scope map[string]Type) {
	if def == nil || def.SelfTypePattern == nil || scope == nil {
		return
	}
	var occs []typeIdentifierOccurrence
	collectTypeExpressionOccurrences(def.SelfTypePattern, &occs)
	c.undeclaredSelfPatternNames(occs, scope)
	if len(occs) == 0 {
		return
	}
	known := make(map[string]struct{}, len(scope))
	for name := range scope {
		if name != "" {
			known[name] = struct{}{}
		}
	}
	for _, occ := range occs {
		if occ.name == "" {
			continue
		}
		infer, _ := c.shouldInferGenericParameter(occ.name, known)
		if !infer {
			continue
		}
		scope[occ.name] = TypeParameterType{ParameterName: occ.name}
		known[occ.name] = struct{}{}
		if _, bare := def.SelfTypePattern.(*ast.SimpleTypeExpression); bare {
			// `interface Labelled for T` names the implementing type T: a
			// signature may write it for Self.
			scope[occ.name] = TypeParameterType{ParameterName: "Self"}
		}
	}
}

// undeclaredSelfPatternNames reports the longer names in the pattern after
// `for` that no type has.
func (c *declarationCollector) undeclaredSelfPatternNames(occs []typeIdentifierOccurrence, scope map[string]Type) {
	for _, occ := range occs {
		_, bound := scope[occ.name]
		id, simple := occ.node.(*ast.Identifier)
		if _, declared := lookupTypeNameIn(c.env, occ.name); bound || declared || !simple || ast.IsTypeParameterName(occ.name) || c.typeNameKnown(occ.name) {
			continue
		}
		scope[occ.name] = UnknownType{}
		c.diags = append(c.diags, Diagnostic{Message: unknownTypeMessage(c.env, sortedNames(scope), occ.name, "for T (a capital letter, not %s)"), Node: id})
	}
}

func collectFunctionTypeOccurrences(def *ast.FunctionDefinition) []typeIdentifierOccurrence {
	var occs []typeIdentifierOccurrence
	if def == nil {
		return occs
	}
	for _, param := range def.Params {
		if param == nil {
			continue
		}
		collectTypeExpressionOccurrences(param.ParamType, &occs)
	}
	collectTypeExpressionOccurrences(def.ReturnType, &occs)
	collectWhereClauseOccurrences(def.WhereClause, &occs)
	return occs
}

func collectSignatureTypeOccurrences(sig *ast.FunctionSignature) []typeIdentifierOccurrence {
	var occs []typeIdentifierOccurrence
	if sig == nil {
		return occs
	}
	for _, param := range sig.Params {
		if param == nil {
			continue
		}
		collectTypeExpressionOccurrences(param.ParamType, &occs)
	}
	collectTypeExpressionOccurrences(sig.ReturnType, &occs)
	collectWhereClauseOccurrences(sig.WhereClause, &occs)
	return occs
}

func collectTypeExpressionOccurrences(expr ast.TypeExpression, occs *[]typeIdentifierOccurrence) {
	collectTypeExpressionOccurrencesWithFlag(expr, occs, false)
}

func collectTypeExpressionOccurrencesWithFlag(expr ast.TypeExpression, occs *[]typeIdentifierOccurrence, fromWhereClause bool) {
	if expr == nil {
		return
	}
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t.Name != nil {
			*occs = append(*occs, typeIdentifierOccurrence{name: t.Name.Name, node: t.Name, fromWhereClause: fromWhereClause})
		}
	case *ast.GenericTypeExpression:
		collectTypeExpressionOccurrencesWithFlag(t.Base, occs, fromWhereClause)
		for _, arg := range t.Arguments {
			collectTypeExpressionOccurrencesWithFlag(arg, occs, fromWhereClause)
		}
	case *ast.FunctionTypeExpression:
		for _, param := range t.ParamTypes {
			collectTypeExpressionOccurrencesWithFlag(param, occs, fromWhereClause)
		}
		collectTypeExpressionOccurrencesWithFlag(t.ReturnType, occs, fromWhereClause)
	case *ast.NullableTypeExpression:
		collectTypeExpressionOccurrencesWithFlag(t.InnerType, occs, fromWhereClause)
	case *ast.ResultTypeExpression:
		collectTypeExpressionOccurrencesWithFlag(t.InnerType, occs, fromWhereClause)
	case *ast.UnionTypeExpression:
		for _, member := range t.Members {
			collectTypeExpressionOccurrencesWithFlag(member, occs, fromWhereClause)
		}
	}
}

func collectImplementationTypeOccurrences(def *ast.ImplementationDefinition) []typeIdentifierOccurrence {
	var occs []typeIdentifierOccurrence
	if def == nil {
		return occs
	}
	collectTypeExpressionOccurrences(def.TargetType, &occs)
	for _, arg := range def.InterfaceArgs {
		collectTypeExpressionOccurrences(arg, &occs)
	}
	collectWhereClauseOccurrences(def.WhereClause, &occs)
	return occs
}

func collectMethodsTypeOccurrences(def *ast.MethodsDefinition) []typeIdentifierOccurrence {
	var occs []typeIdentifierOccurrence
	if def == nil {
		return occs
	}
	collectTypeExpressionOccurrences(def.TargetType, &occs)
	collectWhereClauseOccurrences(def.WhereClause, &occs)
	return occs
}

func collectWhereClauseOccurrences(where []*ast.WhereClauseConstraint, occs *[]typeIdentifierOccurrence) {
	if len(where) == 0 {
		return
	}
	for _, clause := range where {
		if clause == nil {
			continue
		}
		if clause.TypeParam != nil {
			collectTypeExpressionOccurrencesWithFlag(clause.TypeParam, occs, true)
		}
		for _, constraint := range clause.Constraints {
			if constraint == nil || constraint.InterfaceType == nil {
				continue
			}
			if applied, ok := constraint.InterfaceType.(*ast.GenericTypeExpression); ok {
				for _, arg := range applied.Arguments { // the interface is no parameter
					collectTypeExpressionOccurrences(arg, occs)
				}
			}
		}
	}
}

func hoistWhereConstraints(where []*ast.WhereClauseConstraint, inferred map[string]*ast.GenericParameter) []*ast.WhereClauseConstraint {
	if len(where) == 0 || len(inferred) == 0 {
		return where
	}
	kept := make([]*ast.WhereClauseConstraint, 0, len(where))
	for _, clause := range where {
		if clause == nil || clause.TypeParam == nil {
			kept = append(kept, clause)
			continue
		}
		simple, ok := clause.TypeParam.(*ast.SimpleTypeExpression)
		if !ok || simple.Name == nil {
			kept = append(kept, clause)
			continue
		}
		name := simple.Name.Name
		param := inferred[name]
		if param == nil {
			kept = append(kept, clause)
			continue
		}
		if len(clause.Constraints) > 0 {
			param.Constraints = append(param.Constraints, clause.Constraints...)
		}
	}
	return kept
}

// ensureStructGenericInference gives a struct declared without a generic
// parameter list one parameter per free type name in its field types and
// where clause, in order of first appearance (spec 4.5.2, 7.1.5):
// `struct Box { value: T }` declares `struct Box T { value: T }`. The
// parameters are ordinary declared parameters, so `Box String` is valid.
func (c *declarationCollector) ensureStructGenericInference(def *ast.StructDefinition) {
	if def == nil || len(def.GenericParams) > 0 {
		return
	}
	var occs []typeIdentifierOccurrence
	for _, field := range def.Fields {
		if field != nil {
			collectTypeExpressionOccurrences(field.FieldType, &occs)
		}
	}
	collectWhereClauseOccurrences(def.WhereClause, &occs)
	scope := map[string]Type{}
	if def.ID != nil {
		scope[def.ID.Name] = UnknownType{}
	}
	inferred := c.selectInferredGenericParameters(occs, nil, scope)
	if len(inferred) == 0 {
		return
	}
	paramMap := make(map[string]*ast.GenericParameter, len(inferred))
	for _, param := range inferred {
		if param == nil || param.Name == nil {
			continue
		}
		param.IsInferred = false
		paramMap[param.Name.Name] = param
	}
	def.WhereClause = hoistWhereConstraints(def.WhereClause, paramMap)
	def.GenericParams = inferred
}
