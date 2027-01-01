package typechecker

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"able/interpreter-go/pkg/ast"
)

func (c *declarationCollector) functionTypeFromDefinition(def *ast.FunctionDefinition, parentScope map[string]Type, owner string, node ast.Node) FunctionType {
	return c.functionTypeFromDefinitionWithOptions(def, parentScope, owner, node, typeResolutionOptions{})
}

func (c *declarationCollector) functionTypeFromDefinitionWithOptions(
	def *ast.FunctionDefinition,
	parentScope map[string]Type,
	owner string,
	node ast.Node,
	typeOpts typeResolutionOptions,
) FunctionType {
	scope := copyTypeScope(parentScope)
	c.ensureFunctionGenericInference(def, scope)
	outer := c.parameterOwner
	c.parameterOwner = functionParameterOwner(def.ID)
	defer func() { c.parameterOwner = outer }()
	typeParams, localScope := c.convertGenericParams(def.GenericParams, scope)
	for name, typ := range localScope {
		scope[name] = typ
	}
	if !typeOpts.allowTypeConstructors {
		for _, param := range def.Params {
			if param == nil {
				continue
			}
			if node := appliedOrdinaryTypeParameter(param.ParamType, scope); node != nil {
				c.diags = append(c.diags, unsupportedHigherKindedParameterDiagnostic(node))
			}
		}
		if node := appliedOrdinaryTypeParameter(def.ReturnType, scope); node != nil {
			c.diags = append(c.diags, unsupportedHigherKindedParameterDiagnostic(node))
		}
	}

	paramTypes := make([]Type, len(def.Params))
	for idx, param := range def.Params {
		if param == nil {
			paramTypes[idx] = UnknownType{}
			continue
		}
		paramTypes[idx] = c.resolveTypeExpressionWithOptions(param.ParamType, scope, typeOpts)
	}
	hasSelfParam := len(def.Params) > 0 && functionParameterName(def.Params[0]) == "self"
	if def.IsMethodShorthand && !hasSelfParam {
		paramTypes = append([]Type{UnknownType{}}, paramTypes...)
	}

	var returnType Type = UnknownType{}
	if def.ReturnType != nil {
		returnType = c.resolveTypeExpressionWithOptions(def.ReturnType, scope, typeOpts)
	}

	where := c.convertWhereClause(def.WhereClause, scope)
	signature := make([]ast.TypeExpression, 0, len(def.Params)+1)
	for _, param := range def.Params {
		if param != nil {
			signature = append(signature, param.ParamType)
		}
	}
	signature = append(signature, def.ReturnType)
	implied, concrete := c.impliedStructBounds(signature, typeParams, scope)
	where = append(where, implied...)
	c.obligations = append(c.obligations, concrete...)
	fnType := FunctionType{
		Params:     paramTypes,
		Return:     returnType,
		TypeParams: typeParams,
		Where:      where,
		Definition: def,
	}
	fnType.Obligations = obligationsFromSpecs(owner, typeParams, where, node)
	c.obligations = append(c.obligations, fnType.Obligations...)
	return fnType
}

func appliedOrdinaryTypeParameter(expr ast.TypeExpression, scope map[string]Type) ast.Node {
	switch t := expr.(type) {
	case *ast.GenericTypeExpression:
		if simple, ok := t.Base.(*ast.SimpleTypeExpression); ok && simple != nil && simple.Name != nil {
			name := simple.Name.Name
			if name != "Self" {
				if _, ok := scope[name].(TypeParameterType); ok {
					return t.Base
				}
			}
		}
		if node := appliedOrdinaryTypeParameter(t.Base, scope); node != nil {
			return node
		}
		for _, arg := range t.Arguments {
			if node := appliedOrdinaryTypeParameter(arg, scope); node != nil {
				return node
			}
		}
	case *ast.FunctionTypeExpression:
		for _, param := range t.ParamTypes {
			if node := appliedOrdinaryTypeParameter(param, scope); node != nil {
				return node
			}
		}
		return appliedOrdinaryTypeParameter(t.ReturnType, scope)
	case *ast.NullableTypeExpression:
		return appliedOrdinaryTypeParameter(t.InnerType, scope)
	case *ast.ResultTypeExpression:
		return appliedOrdinaryTypeParameter(t.InnerType, scope)
	case *ast.UnionTypeExpression:
		for _, member := range t.Members {
			if node := appliedOrdinaryTypeParameter(member, scope); node != nil {
				return node
			}
		}
	}
	return nil
}

func unsupportedHigherKindedParameterDiagnostic(node ast.Node) Diagnostic {
	return Diagnostic{
		Message: "typechecker: ordinary generic parameters cannot be applied as type constructors; higher-kinded parameters are limited to interface self patterns such as 'for F _'",
		Node:    node,
	}
}

func (c *declarationCollector) collectImplementationDefinition(def *ast.ImplementationDefinition) (*ImplementationSpec, []Diagnostic) {
	if def == nil {
		return nil, nil
	}

	c.parameterOwner = "impl<%s> ..."
	if def.Derived {
		c.parameterOwner = "derive ... T (a capital letter, not %s)"
	}
	c.ensureImplementationGenericInference(def)
	separateMethodParameters(def.GenericParams, def.Definitions)

	var diags []Diagnostic
	if def.InterfaceName == nil {
		diags = append(diags, Diagnostic{
			Message: "typechecker: implementation requires an interface name",
			Node:    def,
		})
		return nil, diags
	}
	interfaceName := identifierName(def.InterfaceName)

	params, paramScope := c.convertGenericParams(def.GenericParams)
	scope := copyTypeScope(paramScope)

	targetType := c.resolveTypeExpressionWithOptions(def.TargetType, scope, typeResolutionOptions{allowTypeConstructors: true})
	if targetType == nil {
		targetType = UnknownType{}
	}
	if c.writtenAsUnion(def.TargetType) && !isTypeConstructorTarget(def.TargetType, nil, c.env) {
		targetType = resultAsUnion(targetType)
	}
	targetLabel := nonEmpty(typeName(targetType))

	interfaceArgs := make([]Type, len(def.InterfaceArgs))
	for i, arg := range def.InterfaceArgs {
		interfaceArgs[i] = c.resolveTypeExpression(arg, scope)
	}

	var ifaceType InterfaceType
	if interfaceName != "" {
		if decl, ok := lookupTypeNameIn(c.env, interfaceName); ok {
			if typed, resolvedArgs, ok := resolveInterfaceDecl(decl, interfaceArgs); ok {
				ifaceType = typed
				if resolvedArgs != nil {
					interfaceArgs = resolvedArgs
				}
			} else {
				c.diags = append(c.diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: impl references '%s' which is not an interface", interfaceName),
					Node:    def,
				})
			}
		} else {
			c.diags = append(c.diags, Diagnostic{
				Message: "typechecker: " + unknownInterfaceMessage(c.env, interfaceName),
				Node:    def,
			})
		}
	}

	expectedParams := len(ifaceType.TypeParams)
	explicitParams := expectedParams
	if interfaceName != "" {
		explicitParams = c.interfaceExplicitParamCount(interfaceName, ifaceType)
	}

	if ifaceType.InterfaceName != "" {
		providedArgs := len(def.InterfaceArgs)
		if explicitParams == 0 && providedArgs > 0 {
			c.diags = append(c.diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: impl %s does not accept type arguments", interfaceName),
				Node:    def,
			})
		}
		if explicitParams > 0 {
			if providedArgs == 0 {
				c.diags = append(c.diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: impl %s for %s requires %d interface type argument(s): impl %s for %s, with a type for %s", interfaceName, typeName(targetType), explicitParams,
						interfaceName+" "+strings.Join(interfaceParameterNames(ifaceType, explicitParams), " "), typeName(targetType), strings.Join(interfaceParameterNames(ifaceType, explicitParams), " and ")),
					Node: def,
				})
				for range explicitParams { // the methods are checked as far as they can be
					interfaceArgs = append(interfaceArgs, UnknownType{})
				}
			} else if providedArgs != explicitParams {
				c.diags = append(c.diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: impl %s for %s expected %d interface type argument(s), got %d", interfaceName, typeName(targetType), explicitParams, providedArgs),
					Node:    def,
				})
			}
		}
	}
	if interfaceName != "" && len(def.InterfaceArgs) == 0 && explicitParams == 0 {
		inferred := c.inferInterfaceArgsFromSelfPattern(ifaceType, def.TargetType, scope)
		if len(inferred) > 0 {
			interfaceArgs = inferred
		}
	}

	selfType := targetType
	if ifaceType.SelfTypePattern != nil && len(interfaceArgs) > 0 && explicitParams > 0 {
		implGenericNames := collectGenericParamNameSet(params)
		if isTypeConstructorTarget(def.TargetType, implGenericNames, c.env) {
			targetType = c.structuralConstructorTarget(targetType)
			selfType = applyInterfaceArgsToTargetType(targetType, constructorHoleArguments(ifaceType, interfaceArgs))
			previous := c.hktSelfConstructor
			c.hktSelfConstructor = targetType
			defer func() { c.hktSelfConstructor = previous }()
		}
	}
	scope["Self"] = selfType

	implGenericNames := collectGenericParamNameSet(params)
	if ifaceType.InterfaceName != "" {
		targetValid := c.validateImplementationSelfTypePattern(def, ifaceType, interfaceName, targetLabel, implGenericNames)
		if !targetValid {
			return nil, diags
		}
	}

	where := c.convertWhereClause(def.WhereClause, scope)
	implLabel := fmt.Sprintf("impl %s for %s", nonEmpty(interfaceName), targetLabel)

	methods := make(map[string]FunctionType, len(def.Definitions))
	methodWhereCounts := make(map[string]int, len(def.Definitions))
	diags = append(diags, untypedSelfDiagnostics(def.Definitions)...)
	for _, fn := range def.Definitions {
		if fn == nil || fn.ID == nil {
			diags = append(diags, Diagnostic{
				Message: "typechecker: implementation method requires a name",
				Node:    fn,
			})
			continue
		}
		if _, exists := methods[fn.ID.Name]; exists {
			// Allow overload-like duplicates by keeping the first declaration.
			continue
		}
		methodOwner := fmt.Sprintf("%s::%s", implLabel, functionName(fn))
		fnType := c.functionTypeFromDefinition(fn, scope, methodOwner, fn)
		fnType = applyImplicitSelfParam(fn, fnType, selfType)
		methods[fn.ID.Name] = fnType
		methodWhereCounts[fn.ID.Name] = len(fn.WhereClause)
	}

	canonicalInterfaceName := interfaceName
	if ifaceType.InterfaceName != "" {
		canonicalInterfaceName = ifaceType.InterfaceName
	}
	spec := &ImplementationSpec{
		ImplName:                identifierName(def.ImplName),
		InterfaceName:           canonicalInterfaceName,
		Interface:               ifaceType,
		TypeParams:              params,
		Target:                  targetType,
		InterfaceArgs:           interfaceArgs,
		Methods:                 methods,
		Where:                   where,
		MethodWhereClauseCounts: methodWhereCounts,
		UnionVariants:           collectUnionVariantLabelsFromType(targetType),
		Definition:              def,
	}
	if spec.ImplName != "" && def.I32Range {
		spec.ImplName += " for Range i32" // only its bodies are checked
	} else if spec.ImplName != "" && c.importedNamedImplementationBindingConflicts(spec.ImplName, ImplementationNamespaceType{Impl: spec}) {
		diags = append(diags, namedImplementationBindingCollisionDiagnostic(spec.ImplName, "an imported binding", def))
		return nil, diags
	}
	spec.Obligations = obligationsFromSpecs(implLabel, params, where, def)
	interfaceObligations := obligationsFromSpecs(implLabel+" interface requirements", nil, ifaceType.Where, def)
	if len(interfaceObligations) > 0 {
		selfObligations := interfaceObligations[:0]
		for _, obligation := range interfaceObligations {
			if typeContainsSelf(obligation.Subject) || typeContainsSelf(obligation.Constraint) {
				selfObligations = append(selfObligations, obligation)
			}
		}
		subst := map[string]Type{"Self": selfType}
		for index, param := range ifaceType.TypeParams {
			if param.Name == "" || index >= len(interfaceArgs) {
				continue
			}
			subst[param.Name] = interfaceArgs[index]
		}
		selfObligations = substituteObligations(selfObligations, subst)
		spec.Obligations = append(spec.Obligations, selfObligations...)
	}
	c.obligations = append(c.obligations, spec.Obligations...)

	if spec.ImplName != "" && !def.I32Range {
		if element, ok := integerRangeElement(spec.Target); ok {
			spec.Target = RangeType{Element: element} // ranges of i32 too
		}
		ns := ImplementationNamespaceType{Impl: spec}
		c.declare(spec.ImplName, ns, def)
	}

	return spec, diags
}

func (c *declarationCollector) inferInterfaceArgsFromSelfPattern(
	iface InterfaceType,
	target ast.TypeExpression,
	scope map[string]Type,
) []Type {
	if iface.SelfTypePattern == nil || target == nil || len(iface.TypeParams) == 0 {
		return nil
	}
	if isTrivialSelfPattern(iface.SelfTypePattern) {
		return nil
	}
	interfaceGenerics := collectGenericParamNameSet(iface.TypeParams)
	bindings := make(map[string]ast.TypeExpression)
	if !c.matchSelfTypePattern(iface.SelfTypePattern, target, interfaceGenerics, bindings) {
		return nil
	}
	args := make([]Type, len(iface.TypeParams))
	for idx, param := range iface.TypeParams {
		if param.Name == "" {
			args[idx] = UnknownType{}
			continue
		}
		if bound, ok := bindings[param.Name]; ok {
			args[idx] = c.resolveTypeExpressionWithOptions(bound, scope, typeResolutionOptions{allowTypeConstructors: true})
		} else {
			args[idx] = UnknownType{}
		}
	}
	return args
}

func (c *declarationCollector) interfaceExplicitParamCount(name string, iface InterfaceType) int {
	if name == "" {
		return interfaceExplicitParamCountFromType(iface)
	}
	if c != nil && c.declNodes != nil {
		if node, ok := c.declNodes[name]; ok {
			if def, ok := node.(*ast.InterfaceDefinition); ok {
				count := 0
				for _, param := range def.GenericParams {
					if param == nil || param.IsInferred {
						continue
					}
					count++
				}
				return count
			}
		}
	}
	return interfaceExplicitParamCountFromType(iface)
}

// interfaceExplicitParamCountFromType counts the declared parameters, which an
// application must supply. A parameter may also occur in the self pattern
// (`interface Readable A for Array A`); a bare self variable that repeats a
// parameter (`interface Show T for T`) is the implementing type instead.
func interfaceExplicitParamCountFromType(iface InterfaceType) int {
	self, _ := iface.SelfTypePattern.(*ast.SimpleTypeExpression)
	count := 0
	for _, param := range iface.TypeParams {
		if param.Name == "" || param.IsInferred || self != nil && self.Name != nil && self.Name.Name == param.Name {
			continue
		}
		count++
	}
	return count
}

func collectSelfPatternNames(pattern ast.TypeExpression) map[string]struct{} {
	if pattern == nil {
		return nil
	}
	names := map[string]struct{}{}
	var walk func(ast.TypeExpression)
	walk = func(expr ast.TypeExpression) {
		if expr == nil {
			return
		}
		switch t := expr.(type) {
		case *ast.SimpleTypeExpression:
			if t.Name == nil || t.Name.Name == "" || t.Name.Name == "_" {
				return
			}
			names[t.Name.Name] = struct{}{}
		case *ast.GenericTypeExpression:
			walk(t.Base)
			for _, arg := range t.Arguments {
				walk(arg)
			}
		case *ast.FunctionTypeExpression:
			for _, param := range t.ParamTypes {
				walk(param)
			}
			walk(t.ReturnType)
		case *ast.NullableTypeExpression:
			walk(t.InnerType)
		case *ast.ResultTypeExpression:
			walk(t.InnerType)
		case *ast.UnionTypeExpression:
			for _, member := range t.Members {
				walk(member)
			}
		}
	}
	walk(pattern)
	return names
}

func (c *declarationCollector) collectMethodsDefinition(def *ast.MethodsDefinition) (*MethodSetSpec, []Diagnostic) {
	if def == nil {
		return nil, nil
	}

	c.parameterOwner = "methods<%s> ..."
	c.ensureMethodsGenericInference(def)
	separateMethodParameters(def.GenericParams, def.Definitions)

	params, paramScope := c.convertGenericParams(def.GenericParams)
	scope := copyTypeScope(paramScope)

	targetType := c.resolveTypeExpressionWithOptions(def.TargetType, scope, typeResolutionOptions{allowTypeConstructors: true})
	if targetType == nil {
		targetType = UnknownType{}
	}
	scope["Self"] = targetType

	where := c.convertWhereClause(def.WhereClause, scope)
	implied, concrete := c.impliedStructBounds([]ast.TypeExpression{def.TargetType}, params, scope)
	where = append(where, implied...)
	c.obligations = append(c.obligations, concrete...)
	methodsLabel := fmt.Sprintf("methods for %s", nonEmpty(typeName(targetType)))
	obligations := obligationsFromSpecs(methodsLabel, params, where, def)
	functionObligations := obligations
	if targetType != nil && !isUnknownType(targetType) {
		functionObligations = substituteObligations(obligations, map[string]Type{"Self": targetType})
	}
	if len(functionObligations) > 0 {
		if len(functionObligations) == len(obligations) && &functionObligations[0] == &obligations[0] {
			functionObligations = append([]ConstraintObligation{}, obligations...)
		}
		for idx := range functionObligations {
			if functionObligations[idx].Context == "" {
				functionObligations[idx].Context = "via method set"
			}
		}
	}

	var diags []Diagnostic
	methods := make(map[string]FunctionType, len(def.Definitions))
	overloads := make(map[string][]MethodOverloadSpec, len(def.Definitions))
	typeQualified := make(map[string]bool)
	baseName := typeName(targetType)
	diags = append(diags, untypedSelfDiagnostics(def.Definitions)...)
	for _, fn := range def.Definitions {
		if fn == nil || fn.ID == nil {
			diags = append(diags, Diagnostic{
				Message: "typechecker: method definition requires a name",
				Node:    fn,
			})
			continue
		}
		name := fn.ID.Name
		methodOwner := fmt.Sprintf("%s::%s", methodsLabel, functionName(fn))
		fnType := c.functionTypeFromDefinition(fn, scope, methodOwner, fn)
		fnType = applyImplicitSelfParam(fn, fnType, targetType)
		if len(functionObligations) > 0 {
			fnType.Obligations = append(fnType.Obligations, functionObligations...)
		}
		isSelfMethod := firstParamIsSelf(fn, fnType, targetType, def.TargetType)
		if !isSelfMethod {
			fnType.TypeParams = withBlockParams(params, fnType.TypeParams)
			typeQualified[name] = true
		}
		own := methodFunction{name: name, typ: fnType, node: fn}
		if own.typ.TypeParams = withBlockParams(params, fnType.TypeParams); !isSelfMethod {
			own.name = baseName + "." + name
		}
		own.typ.Where = append(slices.Clone(where), fnType.Where...)
		c.ownMethods = append(c.ownMethods, own)
		overloads[name] = append(overloads[name], MethodOverloadSpec{
			Function:      fnType,
			TypeQualified: !isSelfMethod,
		})
		if existing, exists := methods[name]; !exists {
			methods[name] = fnType
		} else if !isUnknownFunctionSignature(existing) {
			// Member access records the complete overload set below; the legacy
			// single-signature view stays unknown until call arguments select one.
			methods[name] = FunctionType{Return: UnknownType{}}
		}
	}

	exported := make(map[string]struct{})
	for _, fn := range def.Definitions {
		if fn == nil || fn.ID == nil {
			continue
		}
		name := fn.ID.Name
		fnType, ok := methods[name]
		if !ok {
			continue
		}
		exportName := name
		if typeQualified[name] && baseName != "" {
			exportName = fmt.Sprintf("%s.%s", baseName, name)
		}
		general := fnType
		general.TypeParams = withBlockParams(params, fnType.TypeParams)
		if existing := c.methodFunctions[exportName]; existing != nil {
			if combined, ok := combineMethodFunctions(existing, general); ok {
				c.env.Define(exportName, combined)
				c.methodFunctions[exportName] = combined
			}
		} else if _, exists := c.env.Lookup(exportName); !exists {
			c.env.Define(exportName, fnType)
			if !typeQualified[name] {
				c.methodFunctions[exportName] = general
			}
		}
		if !fn.IsPrivate {
			if _, exists := exported[exportName]; !exists {
				c.exports = append(c.exports, exportRecord{name: exportName, node: fn})
				exported[exportName] = struct{}{}
			}
		}
	}

	spec := &MethodSetSpec{
		TypeParams:    params,
		Target:        targetType,
		Methods:       methods,
		Overloads:     overloads,
		TypeQualified: typeQualified,
		Where:         where,
		Definition:    def,
	}
	spec.Obligations = obligations
	return spec, diags
}

// withBlockParams adds the type parameters of a `methods` block to those of
// its function.
func withBlockParams(block, own []GenericParamSpec) []GenericParamSpec {
	merged := slices.Clone(block)
	for _, param := range own {
		if param.Name == "" || !slices.ContainsFunc(block, func(outer GenericParamSpec) bool { return outer.Name == param.Name }) {
			merged = append(merged, param)
		}
	}
	return merged
}

func functionName(def *ast.FunctionDefinition) string {
	if def != nil && def.ID != nil && def.ID.Name != "" {
		return def.ID.Name
	}
	return "<anonymous>"
}

func collectUnionVariantLabelsFromType(t Type) []string {
	literal, ok := t.(UnionLiteralType)
	if !ok {
		return nil
	}
	seen := make(map[string]struct{}, len(literal.Members))
	labels := make([]string, 0, len(literal.Members))
	for _, member := range literal.Members {
		label := formatType(member)
		if label == "" || label == "<unknown>" {
			label = typeName(member)
		}
		if label == "" {
			label = "<unknown>"
		}
		if _, exists := seen[label]; exists {
			continue
		}
		seen[label] = struct{}{}
		labels = append(labels, label)
	}
	sort.Strings(labels)
	return labels
}

func identifierName(id *ast.Identifier) string {
	if id == nil {
		return ""
	}
	return id.Name
}

func nonEmpty(value string) string {
	if value == "" {
		return "<unknown>"
	}
	return value
}

func obligationsFromSpecs(owner string, params []GenericParamSpec, where []WhereConstraintSpec, node ast.Node) []ConstraintObligation {
	if owner == "" {
		owner = "<unknown>"
	}
	var obligations []ConstraintObligation
	for _, param := range params {
		if param.Name == "" {
			continue
		}
		for idx, constraint := range param.Constraints {
			if constraint == nil || isUnknownType(constraint) {
				continue
			}
			var constraintNode ast.Node = node
			if idx >= 0 && idx < len(param.ConstraintNodes) && param.ConstraintNodes[idx] != nil {
				if n, ok := param.ConstraintNodes[idx].(ast.Node); ok {
					constraintNode = n
				}
			}
			obligations = append(obligations, ConstraintObligation{
				Owner:      owner,
				TypeParam:  param.Name,
				Constraint: constraint,
				Subject:    TypeParameterType{ParameterName: param.Name},
				Node:       constraintNode,
			})
		}
	}
	for _, clause := range where {
		if clause.TypeParam == "" {
			continue
		}
		for idx, constraint := range clause.Constraints {
			if constraint == nil || isUnknownType(constraint) {
				continue
			}
			var constraintNode ast.Node = node
			if idx >= 0 && idx < len(clause.ConstraintNodes) && clause.ConstraintNodes[idx] != nil {
				if n, ok := clause.ConstraintNodes[idx].(ast.Node); ok {
					constraintNode = n
				}
			}
			subject := clause.Subject
			if subject == nil {
				subject = UnknownType{}
			}
			obligations = append(obligations, ConstraintObligation{
				Owner:      owner,
				TypeParam:  clause.TypeParam,
				Constraint: constraint,
				Subject:    subject,
				Node:       constraintNode,
			})
		}
	}
	return obligations
}

func applyImplicitSelfParam(def *ast.FunctionDefinition, fnType FunctionType, target Type) FunctionType {
	if def == nil || len(fnType.Params) == 0 {
		return fnType
	}
	if def.IsMethodShorthand {
		if target == nil || isUnknownType(target) {
			fnType.Params[0] = TypeParameterType{ParameterName: "Self"}
		} else {
			fnType.Params[0] = target
		}
		return fnType
	}
	if len(def.Params) == 0 {
		return fnType
	}
	firstParam := def.Params[0]
	if firstParam == nil {
		return fnType
	}
	if firstParam.ParamType != nil && !isUnknownType(fnType.Params[0]) {
		if simple, ok := firstParam.ParamType.(*ast.SimpleTypeExpression); ok && simple != nil && simple.Name != nil && simple.Name.Name == "Self" {
			if target == nil || isUnknownType(target) {
				fnType.Params[0] = TypeParameterType{ParameterName: "Self"}
			} else {
				fnType.Params[0] = target
			}
		}
		return fnType
	}
	if functionParameterName(firstParam) != "self" {
		return fnType
	}
	if !isUnknownType(fnType.Params[0]) {
		return fnType
	}
	if target == nil || isUnknownType(target) {
		fnType.Params[0] = TypeParameterType{ParameterName: "Self"}
	} else {
		fnType.Params[0] = target
	}
	return fnType
}

// firstParamIsSelf reports whether a methods-block function takes a receiver:
// `fn #name`, or a first parameter whose type is Self, written Self or as a
// type that resolves to the block's target (spec §9.3). An untyped self is
// reported separately and kept as a receiver.
func firstParamIsSelf(def *ast.FunctionDefinition, fnType FunctionType, target Type, targetExpr ast.TypeExpression) bool {
	if def == nil {
		return false
	}
	if def.IsMethodShorthand {
		return true
	}
	if len(def.Params) == 0 || def.Params[0] == nil {
		return false
	}
	first := def.Params[0]
	if first.ParamType == nil {
		return functionParameterName(first) == "self"
	}
	if typeExpressionBaseName(first.ParamType) == "Self" {
		return true
	}
	if len(fnType.Params) == 0 || target == nil || isUnknownType(target) || isUnknownType(fnType.Params[0]) {
		return false
	}
	return sameType(fnType.Params[0], target) || appliesConstructorTarget(first.ParamType, targetExpr)
}

// appliesConstructorTarget reports a parameter type written as the target
// with omitted arguments, or as a constructor target applied to further
// arguments (`Array T` in `methods Array`).
func appliesConstructorTarget(param, target ast.TypeExpression) bool {
	if generic, ok := target.(*ast.GenericTypeExpression); ok && generic != nil {
		if simple, bare := param.(*ast.SimpleTypeExpression); bare && simple.Name != nil && simple.Name.Name == typeExpressionBaseName(generic.Base) {
			// Omitted type arguments are inferred: `Wrap` for `Wrap T`.
			return true
		}
	}
	applied, ok := param.(*ast.GenericTypeExpression)
	if !ok || applied == nil || target == nil {
		return false
	}
	base, prefix := target, []ast.TypeExpression(nil)
	if generic, ok := target.(*ast.GenericTypeExpression); ok && generic != nil {
		base, prefix = generic.Base, generic.Arguments
	}
	if typeExpressionBaseName(applied.Base) == "" || typeExpressionBaseName(applied.Base) != typeExpressionBaseName(base) || len(applied.Arguments) <= len(prefix) {
		return false
	}
	for idx, arg := range prefix {
		if formatTypeExpressionNode(applied.Arguments[idx]) != formatTypeExpressionNode(arg) {
			return false
		}
	}
	return true
}

func functionParameterName(param *ast.FunctionParameter) string {
	if param == nil || param.Name == nil {
		return ""
	}
	switch name := param.Name.(type) {
	case *ast.Identifier:
		return name.Name
	default:
		return ""
	}
}

// untypedSelfDiagnostics reports a first parameter named self without a type
// in a methods or impl block (spec §9.2): `fn close(self)` would otherwise be
// a type-qualified function with an untyped parameter.
func untypedSelfDiagnostics(definitions []*ast.FunctionDefinition) []Diagnostic {
	var diags []Diagnostic
	for _, fn := range definitions {
		if fn == nil || fn.ID == nil || fn.IsMethodShorthand || len(fn.Params) == 0 || fn.Params[0] == nil {
			continue
		}
		param := fn.Params[0]
		if param.ParamType != nil || functionParameterName(param) != "self" {
			continue
		}
		diags = append(diags, Diagnostic{
			Message: fmt.Sprintf("typechecker: `self` needs a type: write `fn %s(self: Self, ...)` or `fn #%s(...)`", fn.ID.Name, fn.ID.Name),
			Node:    param,
		})
	}
	return diags
}

func interfaceParameterNames(iface InterfaceType, count int) []string {
	names := make([]string, 0, count)
	for _, param := range iface.TypeParams[:min(count, len(iface.TypeParams))] {
		names = append(names, param.Name)
	}
	return names
}
