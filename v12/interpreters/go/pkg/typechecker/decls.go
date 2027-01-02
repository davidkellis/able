package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
)

// declarationCollector walks statements to populate the global environment.
type declarationCollector struct {
	packageName      string
	env              *Environment
	origins          map[ast.Node]string
	declNodes        map[string]ast.Node
	diags            []Diagnostic
	impls            []ImplementationSpec
	methodSets       []MethodSetSpec
	obligations      []ConstraintObligation
	exports          []exportRecord
	duplicates       map[*ast.FunctionDefinition]struct{}
	functionDecls    map[*ast.FunctionDefinition]FunctionType
	functionBodies   map[string][]functionBodyDeclaration
	localTypeNames   map[string]struct{}
	importedBindings map[string]Type
	refreshingTypes  bool
	ownMethods       []methodFunction
	selectedNames    map[string]bool // that imports name
	methodFunctions  map[string]Type // functions of `methods` blocks, see combineMethodFunctions
	structShapes     map[*ast.StructDefinition]structShape
	importedName     func(name string) bool // set by CheckWithoutImports
	// hktSelfConstructor is the bare constructor target of the constructor
	// interface implementation being collected (`impl Mappable A for Opt`):
	// there `Self` is `Opt A`, and `Self B` applies the constructor to B.
	hktSelfConstructor Type
	unknownTypes       map[*ast.SimpleTypeExpression]bool // reported, unknown_type_names.go
	constraintNames    map[*ast.SimpleTypeExpression]bool // interfaces of constraints
	parameterOwner     typeParameterOwner
}

var primitiveNumericTypeNames = []string{"i8", "i16", "i32", "i64", "i128", "u8", "u16", "u32", "u64", "u128", "f32", "f64"}

func (c *Checker) collectDeclarations(module *ast.Module) []Diagnostic {
	builtinEnv := NewEnvironment(nil)
	builtinEnv.declaring = c.declaring
	registerBuiltins(builtinEnv)
	for name, typ := range builtinEnv.symbols {
		if _, _, ok := resolveInterfaceDecl(typ, nil); ok {
			builtinEnv.typeNamespaces[name] = true
		}
	}
	// Primitive type names are type namespaces for static calls
	// (`i32.default()`, `f64.zero()`, spec 10.3.2).
	for _, name := range primitiveNumericTypeNames {
		if _, exists := builtinEnv.symbols[name]; !exists {
			if name == "f32" || name == "f64" {
				builtinEnv.Define(name, FloatType{Suffix: name})
			} else {
				builtinEnv.Define(name, IntegerType{Suffix: name})
			}
			builtinEnv.typeNamespaces[name] = true
		}
	}
	for name, kind := range map[string]PrimitiveKind{"bool": PrimitiveBool, "char": PrimitiveChar, "String": PrimitiveString} {
		if _, exists := builtinEnv.symbols[name]; !exists {
			builtinEnv.Define(name, PrimitiveType{Kind: kind})
			builtinEnv.typeNamespaces[name] = true
		}
	}
	rootEnv := NewEnvironment(builtinEnv)
	importedBindings := make(map[string]Type)
	if c.preludeEnv != nil {
		c.preludeEnv.ForEach(func(name string, typ Type) {
			rootEnv.Define(name, typ)
			if c.preludeEnv.isTypeNamespace(name) {
				rootEnv.typeNamespaces[name] = true
			}
			importedBindings[name] = typ
		})
	}
	collector := &declarationCollector{
		methodFunctions:  map[string]Type{},
		packageName:      c.packageName,
		selectedNames:    c.nearNames,
		importedName:     c.importedName,
		env:              rootEnv,
		origins:          c.nodeOrigins,
		declNodes:        make(map[string]ast.Node),
		duplicates:       make(map[*ast.FunctionDefinition]struct{}),
		functionDecls:    make(map[*ast.FunctionDefinition]FunctionType),
		localTypeNames:   make(map[string]struct{}),
		importedBindings: importedBindings,
		unknownTypes:     map[*ast.SimpleTypeExpression]bool{},
	}
	c.unknownTypes = collector.unknownTypes
	// Register built-in primitives in the global scope for convenience.
	collector.env.Define("true", PrimitiveType{Kind: PrimitiveBool})
	collector.env.Define("false", PrimitiveType{Kind: PrimitiveBool})

	collector.predeclareTypeNames(module.Body)
	for _, stmt := range module.Body {
		collector.registerTypeDeclaration(stmt)
	}
	collector.refreshTypeDeclarations(module.Body)
	collector.validateCompositeInterfaceSelfPatterns(module.Body)
	for _, stmt := range module.Body {
		collector.visitStatement(stmt)
	}
	collector.bindMethodFunctions()

	// Store the global environment for later lookups.
	c.global = collector.env
	c.implementations = collector.impls
	c.methodSets = collector.methodSets
	c.obligations = collector.obligations
	c.publicDeclarations = collector.exports
	c.duplicateFunctions = collector.duplicates
	c.functionDecls = collector.functionDecls
	c.localTypeNames = collector.localTypeNames
	c.localNominalNames = localNominalNames(module)
	for name := range c.localTypeNames {
		collector.env.typeNamespaces[name] = true
	}
	// A declaration may take a name the prelude had bound, such as the
	// standard library's `type Add Rhs Output = KernelAdd Rhs Output`.
	for _, stmt := range module.Body {
		if name := declaredTypeName(stmt); name != "" {
			collector.env.typeNamespaces[name] = true
		}
	}
	return append(collector.diags, c.declarationDiagnostics(module)...)
}

func declaredMethodNames(def *ast.InterfaceDefinition) map[string]bool {
	names := make(map[string]bool, len(def.Signatures))
	for _, sig := range def.Signatures {
		if sig != nil && sig.Name != nil {
			names[sig.Name.Name] = true
		}
	}
	return names
}

func declaredTypeName(stmt ast.Statement) string {
	var id *ast.Identifier
	switch def := stmt.(type) {
	case *ast.StructDefinition:
		id = def.ID
	case *ast.UnionDefinition:
		id = def.ID
	case *ast.InterfaceDefinition:
		id = def.ID
	case *ast.TypeAliasDefinition:
		id = def.ID
	}
	if id == nil {
		return ""
	}
	return id.Name
}

// refreshTypeDeclarations resolves fields and variants once every local type
// has a complete declaration. The initial pass intentionally predeclares type
// names for recursion, but a forward field such as `first: Later` would
// otherwise retain the predeclaration's empty StructType when exported.
func (c *declarationCollector) refreshTypeDeclarations(stmts []ast.Statement) {
	if c == nil || c.env == nil {
		return
	}
	diagnosticCount := len(c.diags)
	c.refreshingTypes = true
	for _, stmt := range stmts {
		c.registerTypeDeclaration(stmt)
	}
	c.refreshingTypes = false
	// The first pass already reports declaration diagnostics. Refreshing only
	// hydrates type references, so it must not duplicate those diagnostics.
	c.diags = append(c.diags[:diagnosticCount], recursiveUnionDiagnostics(c.env, stmts)...)
}

func (c *declarationCollector) predeclareTypeNames(stmts []ast.Statement) {
	if c == nil || c.env == nil {
		return
	}
	for _, stmt := range stmts {
		switch def := stmt.(type) {
		case *ast.StructDefinition:
			if def.ID == nil || def.ID.Name == "" || !c.predeclares(def.ID.Name) {
				continue
			}
			shape := c.structShapeOf(def)
			c.env.Define(def.ID.Name, StructType{StructName: def.ID.Name, Package: c.packageName, Fields: shape.fields, Positional: shape.positional})
		case *ast.UnionDefinition:
			if def.ID == nil || def.ID.Name == "" || !c.predeclares(def.ID.Name) {
				continue
			}
			c.env.Define(def.ID.Name, UnionType{UnionName: def.ID.Name, declared: &UnionType{}})
		case *ast.InterfaceDefinition:
			if def.ID == nil || def.ID.Name == "" || !c.predeclares(def.ID.Name) {
				continue
			}
			c.env.Define(def.ID.Name, InterfaceType{InterfaceName: def.ID.Name})
		case *ast.TypeAliasDefinition:
			if def.ID == nil || def.ID.Name == "" || !c.predeclares(def.ID.Name) {
				continue
			}
			// Keep the declaration on the placeholder: a type declared earlier
			// in the module (another file of the package) may name the alias
			// before its target is resolved; the refresh pass hydrates it.
			c.env.Define(def.ID.Name, AliasType{AliasName: def.ID.Name, Definition: def})
		}
	}
}

// predeclares records name as a type this module declares. The declaration
// shadows a kernel name in scope without an import (spec 6.12.0).
func (c *declarationCollector) predeclares(name string) bool {
	if _, local := c.localTypeNames[name]; local {
		return false
	}
	if _, imported := c.importedBindings[name]; c.env.HasInCurrentScope(name) && !imported {
		return false
	}
	if c.localTypeNames != nil {
		c.localTypeNames[name] = struct{}{}
	}
	return true
}

func (c *declarationCollector) warnRedundantUnionMember(t Type, node ast.Node) {
	if c == nil {
		return
	}
	message := fmt.Sprintf("typechecker: redundant union member %s", typeName(t))
	c.diags = append(c.diags, Diagnostic{
		Severity: SeverityWarning,
		Message:  message,
		Node:     node,
	})
}

func (c *declarationCollector) registerExternFunction(def *ast.ExternFunctionBody) {
	if def == nil || def.Signature == nil || def.Signature.ID == nil {
		return
	}
	sig := def.Signature
	name := sig.ID.Name
	owner := fmt.Sprintf("extern fn %s", functionName(sig))
	fnType := c.functionTypeFromDefinitionWithOptions(
		sig,
		nil,
		owner,
		sig,
		typeResolutionOptions{allowTypeConstructors: true},
	)
	// Extern signatures are capability/builtin declarations, not executable
	// Able function bodies with program-image function IDs.
	fnType.Definition, fnType.external = nil, sig
	if c.coalesceFunctionBody(name, fnType, sig, def.Target) {
		return
	}
	c.declare(name, fnType, sig)
}

func (c *declarationCollector) registerTypeDeclaration(stmt ast.Statement) {
	switch s := stmt.(type) {
	case *ast.StructDefinition:
		if s.ID != nil {
			c.parameterOwner = nominalParameterOwner("struct", s.ID, s.GenericParams, "{ ... }")
			c.ensureStructGenericInference(s)
			params, paramScope := c.convertGenericParams(s.GenericParams)
			where := c.convertWhereClause(s.WhereClause, paramScope)
			fields, positional := c.collectStructFields(s, paramScope)
			structType := StructType{
				StructName: s.ID.Name,
				Package:    c.packageName,
				TypeParams: params,
				Fields:     fields,
				Positional: positional,
				Where:      where,
			}
			c.declare(s.ID.Name, structType, s)
		}
	case *ast.UnionDefinition:
		if s.ID != nil {
			c.parameterOwner = nominalParameterOwner("union", s.ID, s.GenericParams, "= ...")
			params, paramScope := c.convertGenericParams(s.GenericParams)
			where := c.convertWhereClause(s.WhereClause, paramScope)
			unionType := UnionType{
				UnionName:  s.ID.Name,
				TypeParams: params,
				Where:      where,
				Variants:   make([]Type, 0, len(s.Variants)),
			}
			if len(s.Variants) > 0 {
				if paramScope == nil {
					paramScope = make(map[string]Type)
				}
				entries := make([]unionMember, 0, len(s.Variants))
				for _, variant := range writtenUnionMembers(s.Variants) {
					if variant == nil {
						continue
					}
					entries = append(entries, unionMember{
						typ:  c.resolveTypeExpression(variant, paramScope),
						node: variant,
					})
				}
				normalized := normalizeUnionMembers(entries, unionNormalizationOptions{
					warnRedundant: c.warnRedundantUnionMember,
				})
				unionType.Variants = unionVariantsFromType(normalized)
			}
			if known, ok := c.env.Lookup(s.ID.Name); ok {
				if union, ok := known.(UnionType); ok && union.UnionName == s.ID.Name && union.declared != nil {
					unionType.declared = union.declared
					*union.declared = unionType
				}
			}
			c.declare(s.ID.Name, unionType, s)
		}
	case *ast.InterfaceDefinition:
		if s.ID != nil {
			c.parameterOwner = nominalParameterOwner("interface", s.ID, s.GenericParams, "{ ... }")
			params, paramScope := c.convertGenericParams(s.GenericParams)
			if paramScope == nil {
				paramScope = make(map[string]Type)
			}
			if _, exists := paramScope[s.ID.Name]; !exists {
				paramScope[s.ID.Name] = InterfaceType{InterfaceName: s.ID.Name}
			}
			if _, exists := paramScope["Self"]; !exists {
				paramScope["Self"] = TypeParameterType{ParameterName: "Self"}
			}
			c.addSelfPatternParamsToScope(s, paramScope)
			where := c.convertWhereClause(s.WhereClause, c.interfaceWhereScope(s, params, paramScope))
			methods, defaults := c.collectInterfaceMethods(s, paramScope)
			ifaceType := InterfaceType{
				InterfaceName:   s.ID.Name,
				TypeParams:      params,
				Where:           where,
				Methods:         methods,
				DefaultMethods:  defaults,
				ownMethods:      declaredMethodNames(s),
				SelfTypePattern: s.SelfTypePattern,
				Composite:       len(s.Signatures) == 0 && len(s.BaseInterfaces) > 0,
			}
			c.parameterOwner = "" // a base is no place for a parameter
			for _, base := range s.BaseInterfaces {
				ifaceType.Bases = append(ifaceType.Bases, c.resolveTypeExpression(base, paramScope))
			}
			c.declare(s.ID.Name, ifaceType, s)
		}
	case *ast.TypeAliasDefinition:
		if s.ID != nil {
			c.parameterOwner = nominalParameterOwner("type", s.ID, s.GenericParams, "= ...")
		}
		c.collectTypeAliasDefinition(s)
	}
}

func (c *declarationCollector) visitStatement(stmt ast.Statement) {
	switch s := stmt.(type) {
	case *ast.FunctionDefinition:
		if s.ID != nil {
			owner := fmt.Sprintf("fn %s", functionName(s))
			sig := c.functionTypeFromDefinition(s, nil, owner, s)
			if c.functionDecls != nil {
				c.functionDecls[s] = sig
			}
			if !c.coalesceFunctionBody(s.ID.Name, sig, s, "") {
				c.declare(s.ID.Name, sig, s)
			}
		}
	case *ast.ExternFunctionBody:
		c.registerExternFunction(s)
	case *ast.ImplementationDefinition:
		spec, diags := c.collectImplementationDefinition(s)
		c.diags = append(c.diags, diags...)
		if spec != nil {
			c.impls = append(c.impls, *spec)
		}
	case *ast.MethodsDefinition:
		spec, diags := c.collectMethodsDefinition(s)
		c.diags = append(c.diags, diags...)
		if spec != nil {
			c.methodSets = append(c.methodSets, *spec)
		}
	}
}

func (c *declarationCollector) declare(name string, typ Type, node ast.Node) {
	if name == "" || node == nil {
		return
	}
	if c.refreshingTypes {
		if c.importedNamedImplementationBindingConflicts(name, typ) {
			return
		}
		c.env.Define(name, typ)
		return
	}
	if c.importedNamedImplementationBindingConflicts(name, typ) {
		c.diags = append(c.diags, namedImplementationBindingCollisionDiagnostic(name, "an imported binding", node))
		return
	}
	if prev, exists := c.declNodes[name]; exists {
		if fn, ok := typ.(FunctionType); ok {
			switch prev.(type) {
			case *ast.FunctionDefinition, *ast.FunctionSignature:
				if existing, ok := c.env.Lookup(name); ok {
					if merged, okMerge, duplicate := mergeFunctionOverload(existing, fn, sameDeclaration); okMerge {
						if duplicate {
							location := formatNodeLocation(prev, c.origins)
							msg := fmt.Sprintf("typechecker: duplicate declaration '%s' (previous declaration at %s)", name, location)
							c.diags = append(c.diags, Diagnostic{Message: msg, Node: node})
							if fnNode, ok := node.(*ast.FunctionDefinition); ok {
								if c.duplicates != nil {
									c.duplicates[fnNode] = struct{}{}
								}
							}
						} else {
							c.env.Define(name, merged)
							if shouldExportTopLevel(node) {
								c.recordExport(name, node)
							}
						}
						return
					}
				}
			}
		}
		location := formatNodeLocation(prev, c.origins)
		msg := fmt.Sprintf("typechecker: duplicate declaration '%s' (previous declaration at %s)", name, location)
		c.diags = append(c.diags, Diagnostic{Message: msg, Node: node})
		if fn, ok := node.(*ast.FunctionDefinition); ok {
			if c.duplicates != nil {
				c.duplicates[fn] = struct{}{}
			}
		}
		return
	}
	c.env.Define(name, typ)
	c.declNodes[name] = node
	if shouldExportTopLevel(node) {
		c.recordExport(name, node)
	}
}

func (c *declarationCollector) importedNamedImplementationBindingConflicts(name string, typ Type) bool {
	if c == nil || name == "" || c.importedBindings == nil {
		return false
	}
	imported, ok := c.importedBindings[name]
	return ok && (isNamedImplementationNamespaceType(imported) || isNamedImplementationNamespaceType(typ))
}

func namedImplementationBindingCollisionDiagnostic(name, other string, node ast.Node) Diagnostic {
	return Diagnostic{
		Message: fmt.Sprintf("typechecker: named implementation binding '%s' conflicts with %s; use a selector alias", name, other),
		Node:    node,
	}
}

func shouldExportTopLevel(node ast.Node) bool {
	switch def := node.(type) {
	case *ast.StructDefinition:
		return def != nil && def.ID != nil && !def.IsPrivate
	case *ast.UnionDefinition:
		return def != nil && def.ID != nil && !def.IsPrivate
	case *ast.InterfaceDefinition:
		return def != nil && def.ID != nil && !def.IsPrivate
	case *ast.FunctionDefinition:
		if def == nil || def.ID == nil {
			return false
		}
		return !def.IsPrivate
	case *ast.TypeAliasDefinition:
		return def != nil && def.ID != nil && !def.IsPrivate
	case *ast.ImplementationDefinition:
		return def != nil && def.ImplName != nil && def.ImplName.Name != "" && !def.IsPrivate
	default:
		return false
	}
}

func formatNodeLocation(node ast.Node, origins map[ast.Node]string) string {
	if node == nil {
		return "<unknown location>"
	}
	path := "<unknown file>"
	if origins != nil {
		if origin, ok := origins[node]; ok && origin != "" {
			path = normalizeDiagnosticPath(origin)
		}
	}
	span := node.Span()
	line := span.Start.Line
	column := span.Start.Column
	if line <= 0 {
		line = 0
	}
	if column <= 0 {
		column = 0
	}
	return fmt.Sprintf("%s:%d:%d", path, line, column)
}
