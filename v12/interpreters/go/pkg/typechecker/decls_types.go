package typechecker

import (
	"fmt"
	"maps"

	"able/interpreter-go/pkg/ast"
)

type typeResolutionOptions struct {
	allowTypeConstructors bool
	skipArityCheck        bool
}

func (c *declarationCollector) collectTypeAliasDefinition(def *ast.TypeAliasDefinition) {
	if def == nil || def.ID == nil || def.ID.Name == "" {
		return
	}
	if def.ID.Name == "_" {
		c.diags = append(c.diags, Diagnostic{Message: "typechecker: type alias name '_' is reserved", Node: def})
		return
	}
	params, paramScope := c.convertGenericParams(def.GenericParams)
	target := c.resolveTypeExpressionWithOptions(
		def.TargetType,
		paramScope,
		typeResolutionOptions{allowTypeConstructors: true},
	)
	if target == nil {
		target = UnknownType{}
	}
	where := c.convertWhereClause(def.WhereClause, paramScope)
	alias := AliasType{
		AliasName:   def.ID.Name,
		TypeParams:  params,
		Target:      target,
		Where:       where,
		Definition:  def,
		Obligations: obligationsFromSpecs(fmt.Sprintf("type alias %s", def.ID.Name), params, where, def),
	}
	c.declare(def.ID.Name, alias, def)
}

func (c *declarationCollector) resolveTypeExpression(expr ast.TypeExpression, typeParams map[string]Type) Type {
	return c.resolveTypeExpressionWithOptions(expr, typeParams, typeResolutionOptions{})
}

func (c *declarationCollector) resolveTypeExpressionWithOptions(expr ast.TypeExpression, typeParams map[string]Type, opts typeResolutionOptions) Type {
	if expr == nil {
		return UnknownType{}
	}
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t.Name != nil {
			name := t.Name.Name
			if local, ok := typeParams[name]; ok {
				return local
			}
			if name == "Self" || name == "_" {
				return UnknownType{}
			}
			switch name {
			case "bool":
				return PrimitiveType{Kind: PrimitiveBool}
			case dynamicPackageName:
				return dynamicPackageType()
			case "IoHandle":
				return PrimitiveType{Kind: PrimitiveIoHandle}
			case "ProcHandle":
				return PrimitiveType{Kind: PrimitiveProcHandle}
			case "string":
				return PrimitiveType{Kind: PrimitiveString}
			case "String":
				return PrimitiveType{Kind: PrimitiveString}
			case "char":
				return PrimitiveType{Kind: PrimitiveChar}
			case "nil":
				return PrimitiveType{Kind: PrimitiveNil}
			case "i8", "i16", "i32", "i64", "i128", "u8", "u16", "u32", "u64", "u128":
				return IntegerType{Suffix: name}
			case "f32", "f64":
				return FloatType{Suffix: name}
			default:
				if !opts.skipArityCheck && !opts.allowTypeConstructors && !shouldSkipTypeArgumentCheck(name, c.localTypeNames, c.declNodes) {
					if decl, ok := lookupTypeNameIn(c.env, name); ok {
						if expected, ok := expectedTypeArgumentCount(name, decl); ok && expected > 0 {
							c.diags = append(c.diags, typeArgumentArityDiagnostic(name, expected, 0, t))
						}
					} else if expected, ok := builtinTypeArgumentArity[name]; ok && expected > 0 {
						c.diags = append(c.diags, typeArgumentArityDiagnostic(name, expected, 0, t))
					}
				}
				if decl, ok := lookupTypeNameIn(c.env, name); ok && declaresType(c.env, name, decl) {
					if alias, ok := decl.(AliasType); ok {
						if !opts.allowTypeConstructors && typeExpressionContainsUnboundParameter(alias.Definition.TargetType) {
							c.diags = append(c.diags, unboundValueTypeDiagnostic(t))
						}
						inst, _ := instantiateAlias(alias, nil)
						return inst
					}
					return decl
				}
				return c.unknownTypeName(t, typeParams)
			}
		}
	case *ast.GenericTypeExpression:
		if !opts.allowTypeConstructors && typeExpressionContainsUnboundParameter(t) {
			c.diags = append(c.diags, unboundValueTypeDiagnostic(t))
		}
		var baseName string
		if simple, ok := t.Base.(*ast.SimpleTypeExpression); ok && simple.Name != nil {
			baseName = simple.Name.Name
			if _, exists := typeParams[baseName]; !exists {
				if decl, ok := lookupTypeNameIn(c.env, baseName); ok {
					if alias, ok := decl.(AliasType); ok {
						args := make([]Type, len(t.Arguments))
						for i, arg := range t.Arguments {
							args[i] = c.resolveTypeExpressionWithOptions(arg, typeParams, opts)
						}
						if !opts.skipArityCheck && !shouldSkipTypeArgumentCheck(baseName, c.localTypeNames, c.declNodes) {
							if expected, ok := expectedTypeArgumentCount(baseName, alias); ok {
								if len(args) > expected || (!opts.allowTypeConstructors && len(args) < expected) {
									c.diags = append(c.diags, typeArgumentArityDiagnostic(baseName, expected, len(args), t))
								}
							}
						}
						inst, _ := instantiateAlias(alias, args)
						return inst
					}
				}
			}
		}
		baseOpts := opts
		baseOpts.skipArityCheck = true
		var base Type
		if baseName == "Self" && c.hktSelfConstructor != nil {
			base = c.hktSelfConstructor
		} else {
			base = c.resolveTypeExpressionWithOptions(t.Base, typeParams, baseOpts)
		}
		args := make([]Type, len(t.Arguments))
		argOpts := opts
		argOpts.allowTypeConstructors = true
		for i, arg := range t.Arguments {
			args[i] = c.resolveTypeExpressionWithOptions(arg, typeParams, argOpts)
		}
		if !opts.allowTypeConstructors && c.genericApplicationHasExpectedArity(baseName, base, len(args)) {
			for _, arg := range t.Arguments {
				if c.typeArgumentIsBareConstructor(arg, typeParams) {
					c.diags = append(c.diags, c.bareConstructorTypeArgumentDiagnostic(arg))
				}
			}
		}
		if baseName != "" && !opts.skipArityCheck && !shouldSkipTypeArgumentCheck(baseName, c.localTypeNames, c.declNodes) {
			if _, known := lookupTypeNameIn(c.env, baseName); known {
				if expected, ok := expectedTypeArgumentCount(baseName, base); ok {
					if len(args) > expected || (!opts.allowTypeConstructors && len(args) < expected) {
						c.diags = append(c.diags, typeArgumentArityDiagnostic(baseName, expected, len(args), t))
					}
				}
			} else if expected, ok := builtinTypeArgumentArity[baseName]; ok {
				if len(args) > expected || (!opts.allowTypeConstructors && len(args) < expected) {
					c.diags = append(c.diags, typeArgumentArityDiagnostic(baseName, expected, len(args), t))
				}
			}
		}
		if baseName == "Self" && c.hktSelfConstructor != nil {
			// Keep the application form the interface's `Self B` substitutes
			// to, so implementation signatures compare equal.
			return applyInterfaceArgsToTargetType(base, args)
		}
		if unionBase, ok := base.(UnionType); ok && len(args) >= len(unionBase.TypeParams) {
			return c.instantiateUnionType(unionBase, args)
		}
		if base == nil || isUnknownType(base) { // reported
			return UnknownType{}
		}
		return AppliedType{Base: base, Arguments: args}
	case *ast.FunctionTypeExpression:
		params := make([]Type, len(t.ParamTypes))
		for i, param := range t.ParamTypes {
			params[i] = c.resolveTypeExpressionWithOptions(param, typeParams, opts)
		}
		return FunctionType{Params: params, Return: c.resolveTypeExpressionWithOptions(t.ReturnType, typeParams, opts)}
	case *ast.NullableTypeExpression:
		return nullableOf(c.resolveTypeExpressionWithOptions(t.InnerType, typeParams, opts))
	case *ast.ResultTypeExpression:
		inner := c.resolveTypeExpressionWithOptions(t.InnerType, typeParams, opts)
		if decl, ok := c.env.Lookup("Result"); ok {
			if union, ok := decl.(UnionType); ok {
				return c.instantiateUnionType(union, []Type{inner})
			}
			if alias, ok := decl.(AliasType); ok {
				inst, _ := instantiateAlias(alias, []Type{inner})
				return inst
			}
		}
		return AppliedType{
			Base:      StructType{StructName: "Result"},
			Arguments: []Type{inner},
		}
	case *ast.UnionTypeExpression:
		entries := make([]unionMember, 0, len(t.Members))
		for _, member := range t.Members {
			entries = append(entries, unionMember{
				typ:  c.resolveTypeExpression(member, typeParams),
				node: member,
			})
		}
		union := normalizeUnionMembers(entries, unionNormalizationOptions{
			warnRedundant: c.warnRedundantUnionMember,
		})
		if success, ok := writtenResultSuccess(union); ok {
			return resultTypeOf(c.env, success)
		}
		return union
	}
	return UnknownType{}
}

// writtenUnionMembers lists a union's members, whether its declaration holds
// them one by one or as a single `A | B`.
func writtenUnionMembers(variants []ast.TypeExpression) []ast.TypeExpression {
	var members []ast.TypeExpression
	for _, variant := range variants {
		if union, ok := variant.(*ast.UnionTypeExpression); ok {
			members = append(members, writtenUnionMembers(union.Members)...)
		} else {
			members = append(members, variant)
		}
	}
	return members
}

// writtenResultSuccess is T of a written `Error | T`, which is the type `!T`
// (§11.2.1).
func writtenResultSuccess(t Type) (Type, bool) {
	literal, ok := t.(UnionLiteralType)
	if !ok {
		return nil, false
	}
	var successes []Type
	for _, member := range literal.Members {
		if !isResultErrorVariant(member) {
			successes = append(successes, member)
		}
	}
	if len(successes) == 0 || len(successes) != len(literal.Members)-1 {
		return nil, false
	}
	return normalizeUnionTypes(successes), true
}

func resultTypeOf(env *Environment, success Type) Type {
	if env != nil {
		if decl, ok := env.Lookup("Result"); ok {
			if union, ok := decl.(UnionType); ok {
				return instantiateUnionTypeArgs(union, []Type{success})
			}
		}
	}
	return AppliedType{Base: StructType{StructName: "Result"}, Arguments: []Type{success}}
}

func (c *declarationCollector) genericApplicationHasExpectedArity(baseName string, base Type, actual int) bool {
	if baseName == "" {
		return true
	}
	if _, known := lookupTypeNameIn(c.env, baseName); known {
		expected, ok := expectedTypeArgumentCount(baseName, base)
		return !ok || expected == actual
	}
	expected, ok := builtinTypeArgumentArity[baseName]
	return !ok || expected == actual
}

func (c *declarationCollector) typeArgumentIsBareConstructor(expr ast.TypeExpression, typeParams map[string]Type) bool {
	simple, ok := expr.(*ast.SimpleTypeExpression)
	if !ok || simple == nil || simple.Name == nil {
		return false
	}
	name := simple.Name.Name
	if _, bound := typeParams[name]; bound {
		return false
	}
	if decl, ok := lookupTypeNameIn(c.env, name); ok {
		if alias, ok := decl.(AliasType); ok {
			return typeExpressionContainsUnboundParameter(alias.Definition.TargetType)
		}
		expected, known := expectedTypeArgumentCount(name, decl)
		return known && expected > 0
	}
	expected, known := builtinTypeArgumentArity[name]
	return known && expected > 0
}

func (c *declarationCollector) bareConstructorTypeArgumentDiagnostic(expr ast.TypeExpression) Diagnostic {
	simple, ok := expr.(*ast.SimpleTypeExpression)
	if !ok || simple == nil || simple.Name == nil {
		return unboundValueTypeDiagnostic(expr)
	}
	name := simple.Name.Name
	if decl, ok := lookupTypeNameIn(c.env, name); ok {
		if _, alias := decl.(AliasType); alias {
			return unboundValueTypeDiagnostic(expr)
		}
		if expected, known := expectedTypeArgumentCount(name, decl); known {
			return typeArgumentArityDiagnostic(name, expected, 0, expr)
		}
	}
	if expected, known := builtinTypeArgumentArity[name]; known {
		return typeArgumentArityDiagnostic(name, expected, 0, expr)
	}
	return unboundValueTypeDiagnostic(expr)
}

func typeExpressionContainsUnboundParameter(expr ast.TypeExpression) bool {
	switch t := expr.(type) {
	case *ast.WildcardTypeExpression:
		return true
	case *ast.SimpleTypeExpression:
		return t != nil && t.Name != nil && t.Name.Name == "_"
	case *ast.GenericTypeExpression:
		if typeExpressionContainsUnboundParameter(t.Base) {
			return true
		}
		for _, arg := range t.Arguments {
			if typeExpressionContainsUnboundParameter(arg) {
				return true
			}
		}
	case *ast.FunctionTypeExpression:
		for _, param := range t.ParamTypes {
			if typeExpressionContainsUnboundParameter(param) {
				return true
			}
		}
		return typeExpressionContainsUnboundParameter(t.ReturnType)
	case *ast.NullableTypeExpression:
		return typeExpressionContainsUnboundParameter(t.InnerType)
	case *ast.ResultTypeExpression:
		return typeExpressionContainsUnboundParameter(t.InnerType)
	case *ast.UnionTypeExpression:
		for _, member := range t.Members {
			if typeExpressionContainsUnboundParameter(member) {
				return true
			}
		}
	}
	return false
}

func unboundValueTypeDiagnostic(node ast.Node) Diagnostic {
	return Diagnostic{
		Message: "typechecker: runtime value types must bind every type argument; type constructors are limited to interface self patterns, implementation targets, and type aliases",
		Node:    node,
	}
}

func (c *declarationCollector) instantiateUnionType(union UnionType, args []Type) UnionType {
	return instantiateUnionTypeArgs(union, args)
}

// convertGenericParams returns params and the scope that they make. Their bounds
// may also name what is in enclosing, the parameters of a methods block.
func (c *declarationCollector) convertGenericParams(params []*ast.GenericParameter, enclosing ...map[string]Type) ([]GenericParamSpec, map[string]Type) {
	if len(params) == 0 {
		return nil, map[string]Type{}
	}
	specs := make([]GenericParamSpec, 0, len(params))
	typeScope := make(map[string]Type, len(params))
	// Every binder is in scope throughout the parameter list, including bounds
	// on earlier parameters that mention a later one.
	for _, param := range params {
		if param != nil && param.Name != nil {
			typeScope[param.Name.Name] = TypeParameterType{ParameterName: param.Name.Name}
		}
	}
	boundScope := typeScope
	for _, outer := range enclosing {
		boundScope = copyTypeScope(outer)
		maps.Copy(boundScope, typeScope)
	}
	for _, param := range params {
		if param == nil || param.Name == nil {
			continue
		}
		name := param.Name.Name

		constraints := make([]Type, 0, len(param.Constraints))
		constraintNodes := make([]ast.TypeExpression, 0, len(param.Constraints))
		for _, constraint := range param.Constraints {
			if constraint == nil {
				continue
			}
			if constraint.InterfaceType == nil {
				continue
			}
			constraints = append(constraints, c.resolveConstraint(constraint.InterfaceType, boundScope))
			constraintNodes = append(constraintNodes, constraint.InterfaceType)
		}
		specs = append(specs, GenericParamSpec{
			Name:            name,
			Constraints:     constraints,
			ConstraintNodes: constraintNodes,
			IsInferred:      param.IsInferred,
			Places:          param.Places,
		})
	}
	return specs, typeScope
}

func (c *declarationCollector) convertWhereClause(where []*ast.WhereClauseConstraint, typeParams map[string]Type) []WhereConstraintSpec {
	if len(where) == 0 {
		return nil
	}
	specs := make([]WhereConstraintSpec, 0, len(where))
	for _, clause := range where {
		if clause == nil || clause.TypeParam == nil {
			continue
		}
		label := formatTypeExpressionNode(clause.TypeParam)
		subject := c.resolveTypeExpression(clause.TypeParam, typeParams)
		constraints := make([]Type, 0, len(clause.Constraints))
		constraintNodes := make([]ast.TypeExpression, 0, len(clause.Constraints))
		for _, constraint := range clause.Constraints {
			if constraint == nil {
				continue
			}
			if constraint.InterfaceType == nil {
				continue
			}
			constraints = append(constraints, c.resolveConstraint(constraint.InterfaceType, typeParams))
			constraintNodes = append(constraintNodes, constraint.InterfaceType)
		}
		specs = append(specs, WhereConstraintSpec{
			TypeParam:       label,
			Subject:         subject,
			Constraints:     constraints,
			ConstraintNodes: constraintNodes,
		})
	}
	return specs
}

// structShape holds the field types of a declared struct. Every copy of its
// StructType shares them, those made before its declaration was resolved
// included, so mutually recursive structs know each other's fields at any
// depth. Only member lookups follow the cycle.
type structShape struct {
	fields     map[string]Type
	positional []Type
}

func (c *declarationCollector) structShapeOf(def *ast.StructDefinition) structShape {
	shape, known := c.structShapes[def]
	if !known && len(def.Fields) != 0 {
		shape.fields = make(map[string]Type, len(def.Fields))
		if def.Kind == ast.StructKindPositional {
			shape.positional = make([]Type, len(def.Fields))
			for i := range shape.positional {
				shape.positional[i] = UnknownType{}
			}
		}
		if c.structShapes == nil {
			c.structShapes = map[*ast.StructDefinition]structShape{}
		}
		c.structShapes[def] = shape
	}
	return shape
}

func (c *declarationCollector) collectStructFields(def *ast.StructDefinition, scope map[string]Type) (map[string]Type, []Type) {
	if def == nil || len(def.Fields) == 0 {
		return nil, nil
	}
	shape := c.structShapeOf(def)
	fields, positional := shape.fields, shape.positional
	for idx, field := range def.Fields {
		if field == nil || field.FieldType == nil {
			continue
		}
		typ := c.resolveTypeExpression(field.FieldType, scope)
		if positional != nil {
			positional[idx] = typ
		}
		if field.Name != nil {
			fields[field.Name.Name] = typ
		}
	}
	return fields, positional
}

func (c *declarationCollector) collectInterfaceMethods(def *ast.InterfaceDefinition, baseScope map[string]Type) (map[string]FunctionType, map[string]bool) {
	if def == nil {
		return nil, nil
	}
	methods := make(map[string]FunctionType)
	defaults := make(map[string]bool)
	for _, sig := range def.Signatures {
		if sig == nil || sig.Name == nil {
			continue
		}
		name := sig.Name.Name
		if _, exists := methods[name]; exists {
			c.diags = append(c.diags, Diagnostic{
				Message: fmt.Sprintf("typechecker: duplicate interface method '%s'", name),
				Node:    sig,
			})
			continue
		}
		fnType, diags := c.convertFunctionSignature(sig, baseScope)
		c.diags = append(c.diags, diags...)
		methods[name] = fnType
		if sig.DefaultImpl != nil {
			defaults[name] = true
		}
	}
	if len(def.BaseInterfaces) > 0 {
		inheritedFrom := map[string]InterfaceType{}
		for _, baseExpr := range def.BaseInterfaces {
			if baseExpr == nil {
				continue
			}
			baseType := c.resolveTypeExpression(baseExpr, baseScope)
			iface, args, ok := resolveInterfaceDecl(baseType, nil)
			if !ok {
				if baseName := interfaceBaseName(baseExpr); baseName != "" && c.shouldSkipUnknownInterfaceBase(baseName, baseScope) {
					continue
				}
				c.diags = append(c.diags, Diagnostic{
					Message: fmt.Sprintf("typechecker: interface base must be an interface (got %s)", typeName(baseType)),
					Node:    def,
				})
				continue
			}
			substitution := make(map[string]Type)
			for idx, param := range iface.TypeParams {
				if param.Name == "" {
					continue
				}
				var arg Type = UnknownType{}
				if idx < len(args) && args[idx] != nil {
					arg = args[idx]
				}
				substitution[param.Name] = arg
			}
			// The base's name for the constructor is this interface's own here.
			if own, base := c.patternConstructor(def.SelfTypePattern), c.patternConstructor(iface.SelfTypePattern); own != "" && base != "" {
				substitution[base] = TypeParameterType{ParameterName: own}
			}
			for name, method := range iface.Methods {
				if _, exists := methods[name]; exists {
					declared, by := inheritedFrom[name]
					if !by || !interfaceHasBase(methodDeclarer(iface, name), declared.InterfaceName, 0) {
						continue
					}
					delete(defaults, name)
				}
				inheritedFrom[name] = methodDeclarer(iface, name)
				if len(substitution) > 0 {
					method = substituteFunctionScope(method, substitution)
				}
				methods[name] = method
				if iface.DefaultMethods != nil && iface.DefaultMethods[name] {
					defaults[name] = true
				}
			}
		}
	}
	if len(methods) == 0 {
		return nil, nil
	}
	if len(defaults) == 0 {
		defaults = nil
	}
	return methods, defaults
}

// patternConstructor is the name that `for F _` gives the constructor.
func (c *declarationCollector) patternConstructor(pattern ast.TypeExpression) string {
	if applied, ok := pattern.(*ast.GenericTypeExpression); ok {
		if base, ok := applied.Base.(*ast.SimpleTypeExpression); ok && c.isPatternPlaceholderName(identifierName(base.Name), nil) {
			return base.Name.Name
		}
	}
	return ""
}

func interfaceBaseName(expr ast.TypeExpression) string {
	if expr == nil {
		return ""
	}
	switch t := expr.(type) {
	case *ast.SimpleTypeExpression:
		if t.Name != nil {
			return t.Name.Name
		}
	case *ast.GenericTypeExpression:
		if simple, ok := t.Base.(*ast.SimpleTypeExpression); ok && simple != nil && simple.Name != nil {
			return simple.Name.Name
		}
	}
	return ""
}

func (c *declarationCollector) shouldSkipUnknownInterfaceBase(name string, scope map[string]Type) bool {
	if name == "" {
		return false
	}
	if scope != nil {
		if _, ok := scope[name]; ok {
			return true
		}
	}
	if c == nil || c.env == nil {
		return false
	}
	if _, ok := lookupTypeNameIn(c.env, name); ok {
		return false
	}
	return true
}

func (c *declarationCollector) convertFunctionSignature(sig *ast.FunctionSignature, baseScope map[string]Type) (FunctionType, []Diagnostic) {
	scope := copyTypeScope(baseScope)
	c.ensureSignatureGenericInference(sig, scope)
	outer := c.parameterOwner
	c.parameterOwner = functionParameterOwner(sig.Name)
	defer func() { c.parameterOwner = outer }()
	typeParams, localScope := c.convertGenericParams(sig.GenericParams, scope)
	for name, typ := range localScope {
		scope[name] = typ
	}
	paramTypes := make([]Type, len(sig.Params))
	for idx, param := range sig.Params {
		if param == nil {
			paramTypes[idx] = UnknownType{}
			continue
		}
		paramTypes[idx] = c.resolveTypeExpression(param.ParamType, scope)
	}
	var returnType Type = StructType{StructName: "void"}
	if sig.ReturnType != nil {
		returnType = c.resolveTypeExpression(sig.ReturnType, scope)
	}
	where := c.convertWhereClause(sig.WhereClause, scope)
	completeConstructorBounds(typeParams, where)
	owner := "fn <signature>"
	if sig.Name != nil {
		owner = "fn " + sig.Name.Name
	}
	return FunctionType{
		Params:     paramTypes,
		Return:     returnType,
		TypeParams: typeParams,
		Where:      where,
		// A where-clause may constrain the interface's own parameters
		// (`fn max(self: Self) -> ?T where T: Ord`); each call checks it
		// once the receiver's bindings are known.
		Obligations: obligationsFromSpecs(owner, typeParams, where, sig),
	}, nil
}

func copyTypeScope(scope map[string]Type) map[string]Type {
	if scope == nil {
		return make(map[string]Type)
	}
	clone := make(map[string]Type, len(scope))
	for name, typ := range scope {
		clone[name] = typ
	}
	return clone
}
