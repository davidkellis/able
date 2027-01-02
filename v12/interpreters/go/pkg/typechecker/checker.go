package typechecker

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
)

// Checker traverses Able AST nodes and records diagnostics.
type Checker struct {
	unknownTypes           map[*ast.SimpleTypeExpression]bool // reported, unknown_type_names.go
	constraintNames        map[*ast.SimpleTypeExpression]bool // interfaces of constraints
	parameterOwner         typeParameterOwner
	foreignTypes           bool                               // see resolveForeignType
	conditionAssignments   map[*ast.AssignmentExpression]bool // refutable_patterns.go
	negatedLiterals        map[*ast.IntegerLiteral]bool       // suffixed_integer_literals.go
	infer                  InferenceMap
	global                 *Environment
	moduleEnv              *Environment
	nodeOrigins            map[ast.Node]string
	returnTypeStack        []Type
	receiverless           string                             // the method being checked (advice.go)
	voidBindings           map[string]ast.Expression          // names declared with a void value (advice.go)
	propagatedFailureStack []failureFrame                     // context.go
	taskBodyDepth          int                                // spawn and iterator bodies
	generatorFrame         int                                // len(returnTypeStack)+1 directly inside a generator body
	deferredDepth          int                                // lambda and spawn bodies
	completing             map[*ast.IfExpression]bool         // see noteCompletingIfs
	completingAssignments  map[*ast.AssignmentExpression]Type // the result expected there, completing_assignments.go
	openLambdas            int                                // lambda bodies checked before their parameter types are known
	typeNameReceiver       ast.Expression                     // where a type's name is allowed
	functionGenericStack   []*ast.FunctionDefinition
	boundParams            *boundParameters // generic_callers.go
	rescueDepth            int
	breakTargets           []*breakTarget
	implementations        []ImplementationSpec
	hiddenImplementations  []ImplementationSpec // loaded, but not visible in this module
	hiddenMethodSets       []MethodSetSpec      // the same for method sets
	packageName            string
	genericLiterals        *genericLiteralRegistry
	pendingGenericLiterals []pendingGenericLiteralCall
	methodSets             []MethodSetSpec
	obligations            []ConstraintObligation
	constraintStack        []map[string][]Type
	allowDynamicLookups    bool
	preludeEnv             *Environment
	declaring              func(name string) []string  // package_hints.go
	declaration            func(pkg, name string) Type // its type; both nil outside a program
	preludeImpls           []ImplementationSpec
	preludeMethodSets      []MethodSetSpec
	preludeImplCount       int
	preludeMethodCount     int
	publicDeclarations     []exportRecord
	localTypeNames         map[string]struct{}
	localNominalNames      map[string]struct{} // own structs/unions; they shadow foreign same-named types
	functionDecls          map[*ast.FunctionDefinition]FunctionType
	methodSelections       MethodSelectionMap
	callableSelections     CallableSelectionMap
	patternCoverage        PatternCoverageMap
	activeMemberAccess     *ast.MemberAccessExpression
	activeMemberCall       *ast.MemberAccessExpression
	memberCallArguments    int                                            // of activeMemberCall
	memberCallUsing        []*ast.Identifier                              // of activeMemberCall
	callSelections         map[*ast.FunctionCall][]designation            // of its `using` clause
	usingFunctions         map[*ast.MemberAccessExpression][]FunctionType // see proveCallItself
	replacements           []Replacement                                  // see replace.go
	kernelDefines          func(ast.Node) bool
	usingReceivers         map[*ast.MemberAccessExpression]Type   // see call_using_call.go
	memberFunctionUsed     bool                                   // see checkNamedMember
	hiddenMethods          map[*ast.MemberAccessExpression]string // see noteHiddenMethod
	pipeCalls              map[ast.Node]*ast.FunctionCall
	nearNames              map[string]bool // namesNearby
	memberAccessEnv        *Environment    // where activeMemberAccess is written
	lastMethodSelection    MethodSelection
	// typeQualifiedSelfLookup selects Self methods unbound for Type.m(receiver).
	typeQualifiedSelfLookup bool
	typeQualifiedSelfValue  bool // The method is a value, not the callee of a call.
	// expectedWideningSuppressed is non-zero while overload candidates are
	// instantiated; widening to the expected type applies only to the selected
	// candidate (§7.1.4, §7.7).
	expectedWideningSuppressed int
	structBoundsChecked        map[ast.TypeExpression]bool
	structBoundFailures        map[string]bool
	pendingLocals              []pendingLocal
	indexTrials                map[indexTrial]Type // trialIndex, of the current statement
	openCallTrials             map[openCallTrial]bool
	openCallScopes             map[ast.Expression]*Environment    // see noteOpenExpression
	openLiteralLocals          map[*ast.Identifier]ast.Expression // arguments, see openCollectionArgument
	openValues                 []ast.Expression                   // open_values.go
	// laterUseTypes maps a pending declaration's name to the type a later
	// use determined for it (spec §5.1.2), for compilers lowering the source.
	laterUseTypes InferenceMap
	// openStaticOwners are the names that noteStaticOwner waits for.
	openStaticOwners map[*ast.Identifier]bool
	declaredCall     *ast.FunctionCall // later_use_using.go
	callUsingLater   *deferredUsing
	importsMissing   bool                   // open_call_parameters.go
	importedName     func(name string) bool // with importsMissing
	// boundReceivers says which bounds supply members of type parameters.
	boundReceivers     BoundReceiverMap
	literalTypes       LiteralTypeMap                       // binding_types.go
	wideLiterals       bool                                 // default_literal_types.go
	failures           map[ast.Node]DeclaredFailure         // failure_operands.go
	droppedAssignments map[*ast.AssignmentExpression]string // completing_assignments.go
	// blockImports records method sets and impls added by imports inside the
	// block currently being checked, so they can be removed when it ends.
	blockImports []blockImportFrame
	// Wildcard imports in blocks: whether two packages bring different things
	// under one name, and the names where they do.
	wildcardsDisagree func(name, left, right string) bool
	ambiguousImports  map[string][]string
	// importBinder resolves block-scoped imports; set by ProgramChecker.
	importBinder         func(env *Environment, imp *ast.ImportStatement) ([]ImplementationSpec, []MethodSetSpec, []Diagnostic)
	boundMethodReceiver  Type // lookupMethod took the method from a where clause for this type
	constraintProofs     map[string]*constraintProof
	constraintProofStack []string
	callUsing            *callUsingContext
	placeholderArguments map[*ast.PlaceholderExpression]bool
	// openUsing holds what is wrong with the `using` clause of a partial
	// application while the types of its placeholders are unknown.
	openUsing map[ast.Expression][]Diagnostic
	// functionPositions has the expressions with placeholders whose position
	// expects a function.
	functionPositions map[ast.Expression]bool
	// placeholderTypes has the placeholders of the lambda bodies under check.
	placeholderTypes map[*ast.PlaceholderExpression]Type
	retyping         map[*ast.MemberAccessExpression]bool // see retypeReceiver
	receiverChecks   map[ast.Expression]receiverCheck
	// designations holds the `using` designations in effect (§10.3.5).
	designations       *designationSet
	provingParameters  int // depth of the proof that a type parameter's bounds imply others
	inferredTypeLabels map[ast.TypeExpression]Type

	builtinImplementations []ImplementationSpec
	pendingDiagnostics     []Diagnostic
	duplicateFunctions     map[*ast.FunctionDefinition]struct{}
	// module_return_inference.go: functions and methods whose omitted
	// return type was inferred, the block owning each inferred method, the
	// body results a speculative check records, and whether the module is
	// the program's entry package.
	inferredReturns  map[*ast.FunctionDefinition]struct{}
	ownResults       map[*ast.FunctionDefinition]bool // completed by ownOpenArguments
	returnTypes      LiteralTypeMap                   // InferredReturns
	packageVariables *packageVariables                // package_variables.go
	methodOwners     map[*ast.FunctionDefinition]ast.Statement
	// implicitMembers holds the member access each `#name` stands for
	// (implicit_members.go).
	implicitMembers  map[*ast.ImplicitMemberExpression]*ast.MemberAccessExpression
	bodyResults      map[*ast.FunctionDefinition]Type
	untyped          *untypedFunctions // untyped_calls.go
	fileDesignations map[string]*designationSet
	unusedFunctions  map[ast.Expression]string // unused_functions.go
	oneCallsBody     bool                      // untyped_calls.go: checks a body for one call\'s types
	entryModule      bool
	later            *laterTypes           // later_types.go
	evaluated        *evaluatedExpressions // nil outside an evaluation
	openBody         bool                  // the body of a function with parameters whose types only calls give
	openParamTypes   map[int]foundParam    // later_use_places.go
	context          string                // of the instance whose body is checked; empty outside one
	siteContext      string                // the same for the call, while types of the instance were open
	tentative        bool                  // the check may assume types that do not hold
	bodySelf         *bodySelfTypes        // interface_default_bodies.go
}

// DiagnosticSeverity conveys the diagnostic level.
type DiagnosticSeverity string

const (
	SeverityError   DiagnosticSeverity = "error"
	SeverityWarning DiagnosticSeverity = "warning"
)

// DiagnosticCode identifies diagnostics that downstream tools must handle
// semantically rather than by matching their human-readable message.
type DiagnosticCode string

const (
	DiagnosticCodeStaticOnlyInterfaceMethod DiagnosticCode = "static-only-interface-method"
	DiagnosticCodeInvariantTypeArgument     DiagnosticCode = "invariant-type-argument"
	DiagnosticCodeCallableSignatureMismatch DiagnosticCode = "callable-signature-mismatch"
)

// DiagnosticNote captures secondary context for a diagnostic.
type DiagnosticNote struct {
	Message string
	Node    ast.Node
	// Path is the node's file when it may be in another package.
	Path string
}

// Diagnostic represents a type-checking error or warning.
type Diagnostic struct {
	Severity DiagnosticSeverity
	Code     DiagnosticCode
	Message  string
	Node     ast.Node
	Notes    []DiagnosticNote
	// cause is the message without the call that it is reported at.
	cause string
	// thisType marks what holds for the value's type alone, such as a clause
	// that no value of it reaches: no fault of a body that other types use too.
	thisType bool
}

type exportRecord struct {
	name string
	node ast.Node
}

// ExportedSymbol describes a public binding produced by a module.
type ExportedSymbol struct {
	Name string
	Type Type
	Node ast.Node
}

// New returns a checker instance.
func New() *Checker {
	c := &Checker{
		infer:              make(InferenceMap),
		methodSelections:   make(MethodSelectionMap),
		callableSelections: make(CallableSelectionMap),
		patternCoverage:    make(PatternCoverageMap),
		inferredTypeLabels: make(map[ast.TypeExpression]Type),
		global:             NewEnvironment(nil),
		nodeOrigins:        nil,
		returnTypeStack:    nil,
		rescueDepth:        0,
		genericLiterals:    newGenericLiteralRegistry(),
		entryModule:        true,
		implicitMembers:    map[*ast.ImplicitMemberExpression]*ast.MemberAccessExpression{},
	}
	c.initBuiltinInterfaces()
	return c
}

// SetNodeOrigins attaches origin metadata for diagnostics.
func (c *Checker) SetNodeOrigins(origins map[ast.Node]string) {
	c.nodeOrigins = origins
}

// SetPrelude seeds the checker with bindings and implementation metadata that
// should be visible before processing the next module.
func (c *Checker) SetPrelude(env *Environment, impls []ImplementationSpec, methods []MethodSetSpec) {
	if env != nil {
		c.preludeEnv = env.Clone()
	} else {
		c.preludeEnv = nil
	}
	c.preludeImpls = impls[:len(impls):len(impls)]
	c.preludeMethodSets = append(c.preludeMethodSets[:0], methods...)
}

// Inference exposes the last inferred types for the checked module.
func (c *Checker) Inference() InferenceMap {
	if c == nil {
		return nil
	}
	return c.infer.Clone()
}

// MethodSelections exposes the exact declarations selected for member access
// during the last checked module.
func (c *Checker) MethodSelections() MethodSelectionMap {
	if c == nil {
		return nil
	}
	return c.methodSelections.Clone()
}

// PatternCoverage exposes positive exhaustiveness facts from the last checked
// module.
func (c *Checker) PatternCoverage() PatternCoverageMap {
	if c == nil {
		return nil
	}
	return c.patternCoverage.Clone()
}

func (c *Checker) checkModuleOnce(module *ast.Module) ([]Diagnostic, error) {
	if module == nil {
		return nil, fmt.Errorf("typechecker: module is nil")
	}
	if err := derive.Expand(module, nil, c.nodeOrigins); err != nil {
		return nil, err
	}
	ast.MarkNilChecks(module)
	// Reset inference map between runs.
	c.infer = make(InferenceMap)
	c.laterUseTypes = make(InferenceMap)
	c.openStaticOwners = nil
	c.boundReceivers = make(BoundReceiverMap)
	c.literalTypes = make(LiteralTypeMap)
	c.wideLiterals = false
	c.openCallTrials = map[openCallTrial]bool{}
	c.failures = make(map[ast.Node]DeclaredFailure)
	c.functionPositions = map[ast.Expression]bool{}
	c.droppedAssignments = make(map[*ast.AssignmentExpression]string)
	c.methodSelections = make(MethodSelectionMap)
	c.callableSelections = make(CallableSelectionMap)
	c.patternCoverage = make(PatternCoverageMap)
	c.activeMemberAccess = nil
	c.activeMemberCall, c.memberCallUsing, c.usingReceivers, c.callSelections, c.usingFunctions, c.replacements = nil, nil, nil, nil, nil, nil
	c.lastMethodSelection = MethodSelection{}
	c.constraintProofs = make(map[string]*constraintProof)
	c.constraintProofStack = nil
	c.returnTypeStack = nil
	c.propagatedFailureStack = nil
	c.taskBodyDepth = 0
	c.generatorFrame = 0
	c.deferredDepth = 0
	c.functionGenericStack = nil
	c.rescueDepth = 0
	c.breakTargets = nil
	c.implementations = nil
	c.methodSets = nil
	c.obligations = nil
	c.pendingGenericLiterals = nil
	c.openValues = nil
	c.openUsing = nil
	c.constraintStack = nil
	c.bodySelf = nil
	c.allowDynamicLookups = false
	c.publicDeclarations = nil
	c.moduleEnv = nil
	c.preludeImplCount = 0
	c.preludeMethodCount = 0
	c.pendingDiagnostics = nil
	c.duplicateFunctions = nil
	c.functionDecls = nil
	c.inferredReturns = nil
	c.ownResults = nil
	c.returnTypes = nil
	c.methodOwners = nil
	c.bodyResults = nil
	c.unusedFunctions = map[ast.Expression]string{}
	c.nearNames, c.hiddenMethods = namesNearby(module), nil
	c.pipeCalls = map[ast.Node]*ast.FunctionCall{}
	declDiags := c.collectDeclarations(module)
	var diagnostics []Diagnostic
	diagnostics = append(diagnostics, declDiags...)
	for _, member := range ast.UnboundImplicitMembers(module) {
		message := fmt.Sprintf("typechecker: implicit member '#%s' requires an enclosing function with a first parameter", member.Member.Name)
		if member.Outer != "" {
			message += lambdaMemberAdvice(member)
		}
		diagnostics = append(diagnostics, Diagnostic{Message: message, Node: member.ImplicitMemberExpression})
	}
	for _, function := range ast.MisplacedMethodShorthands(module) {
		diagnostics = append(diagnostics, Diagnostic{
			Message: fmt.Sprintf("typechecker: 'fn #%s' is only allowed in a methods or impl block", function.ID.Name),
			Node:    function,
		})
	}

	activeBuiltins := c.builtinImplsForModule(module)
	implementations := make([]ImplementationSpec, 0, len(c.preludeImpls)+len(activeBuiltins)+len(c.implementations))
	for i := range c.preludeImpls {
		if !c.shadowedForeignImplementation(c.preludeImpls[i]) {
			implementations = append(implementations, c.preludeImpls[i])
		}
	}
	implementations = append(implementations, activeBuiltins...)
	c.preludeImplCount = len(implementations)
	c.implementations = append(implementations, c.implementations...)
	diagnostics = append(diagnostics, c.secondEqualityDiagnostics()...)
	if len(c.preludeMethodSets) > 0 {
		base := make([]MethodSetSpec, len(c.preludeMethodSets))
		copy(base, c.preludeMethodSets)
		c.methodSets = append(base, c.methodSets...)
		c.preludeMethodCount = len(base)
	} else {
		c.preludeMethodCount = 0
	}

	c.packageVariables = declarePackageVariables(c.global, module)
	env := c.packageVariables.env.Extend()
	c.moduleEnv = env
	c.applyImports(env, module.Imports)
	c.designations = nil
	fileDesignations, designationDiags := c.topLevelDesignations(env, module)
	diagnostics = append(diagnostics, designationDiags...)
	c.fileDesignations = fileDesignations
	if c.untyped == nil {
		c.untyped = newUntypedFunctions()
	}
	c.noteUntypedFunctions(module)
	c.noteGenericFunctions(module)
	c.untyped.trial = true
	diagnostics = append(diagnostics, c.inferModuleReturns(env, module, fileDesignations)...)
	c.untyped.trial = false
	// What runs at start-up comes first: functions and methods see the
	// package's variables wherever they stand (package_variables.go).
	found := make([][]Diagnostic, len(module.Body))
	for _, declarations := range []bool{false, true} {
		for i, stmt := range module.Body {
			if _, ok := stmt.(*ast.UsingDeclaration); ok || packageDeclaration(stmt) != declarations {
				continue
			}
			c.designations = c.topLevelDesignationsFor(fileDesignations, stmt)
			c.packageVariables.begin(stmt)
			c.evaluated.beginTop(stmt)
			found[i] = c.checkStatement(env, stmt)
			if value, ok := stmt.(ast.Expression); ok {
				found[i] = append(found[i], c.unusedError(value)...)
			}
			if len(found[i]) == 0 && !declarations {
				found[i] = c.openValueDiagnostics(0, stmt, StructType{StructName: "void"})
			}
			c.openValues = c.openValues[:0]
			c.recordModuleBindings(env, stmt)
		}
	}
	for _, stDiags := range found {
		diagnostics = append(diagnostics, stDiags...)
	}
	c.designations = nil

	diagnostics = append(diagnostics, c.checkMainSignatures(module)...)
	diagnostics = append(diagnostics, packageLevelPropagation(module)...)
	diagnostics = append(diagnostics, c.endlessRecursion(module)...)

	constraintDiags := c.resolveObligations()
	diagnostics = append(diagnostics, constraintDiags...)
	diagnostics = append(diagnostics, c.resolveGenericLiteralCalls()...)

	diagnostics = append(diagnostics, c.validateInheritedMethods(module)...)
	diagnostics = append(diagnostics, c.genericCallDiagnostics()...)
	implDiags := c.validateImplementations()
	diagnostics = append(diagnostics, implDiags...)
	diagnostics = append(diagnostics, c.reservedPrimitiveOperatorImpls()...)
	diagnostics = append(diagnostics, c.reservedErrorImpls()...)
	diagnostics = append(diagnostics, c.unusedTextMethods()...)
	diagnostics = append(diagnostics, c.unusedOpenUsing(module)...)
	diagnostics = append(diagnostics, c.nilEqualityDiagnostics(module)...)

	if len(c.pendingDiagnostics) > 0 {
		diagnostics = append(diagnostics, c.pendingDiagnostics...)
	}
	diagnostics = append(diagnostics, c.defaultLiteralMisfits(module, diagnostics)...)
	diagnostics = append(diagnostics, c.unknownBounds(module, diagnostics)...)
	diagnostics = append(diagnostics, c.constructorMisuse(module)...)
	diagnostics = append(diagnostics, c.undecidedOverloads(module, diagnostics)...)
	diagnostics = append(diagnostics, c.emptyIterators(diagnostics)...)
	diagnostics = append(diagnostics, methodParameterTypes(module)...)
	diagnostics = append(diagnostics, c.untypedParameters(module, diagnostics)...)
	diagnostics = append(diagnostics, c.unusedFunctionWarnings(diagnostics)...)
	c.explainLambdaMembers(module, diagnostics)
	return c.withoutRepeatedRangeDiagnostics(module, diagnostics), nil
}

func (c *Checker) applyImports(env *Environment, imports []*ast.ImportStatement) {
	if env == nil || len(imports) == 0 {
		return
	}
	placeholder := Type(UnknownType{})
	for _, imp := range imports {
		if imp == nil {
			continue
		}
		if imp.Alias != nil && imp.Alias.Name != "" {
			if _, exists := env.Lookup(imp.Alias.Name); exists {
				continue
			}
			env.Define(imp.Alias.Name, placeholder)
			continue
		}
		if !imp.IsWildcard && len(imp.Selectors) == 0 {
			if alias := lastImportSegment(imp.PackagePath); alias != "" {
				if _, exists := env.Lookup(alias); !exists {
					env.Define(alias, placeholder)
				}
			}
			continue
		}
		for _, sel := range imp.Selectors {
			if sel == nil {
				continue
			}
			if sel.Alias != nil && sel.Alias.Name != "" {
				if _, exists := env.Lookup(sel.Alias.Name); exists {
					continue
				}
				env.Define(sel.Alias.Name, placeholder)
				continue
			}
			if sel.Name != nil && sel.Name.Name != "" {
				if _, exists := env.Lookup(sel.Name.Name); exists {
					continue
				}
				env.Define(sel.Name.Name, placeholder)
			}
		}
	}
}

func lastImportSegment(parts []*ast.Identifier) string {
	if len(parts) == 0 {
		return ""
	}
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != nil && parts[i].Name != "" {
			return parts[i].Name
		}
	}
	return ""
}

func (c *Checker) addDiagnostic(diag Diagnostic) {
	if diag.Message == "" {
		return
	}
	c.pendingDiagnostics = append(c.pendingDiagnostics, diag)
}

func (c *Checker) verifyAliasConstraints(alias AliasType, subst map[string]Type, node ast.Node) {
	if len(alias.Obligations) == 0 {
		return
	}
	obligations := alias.Obligations
	if len(subst) > 0 {
		obligations = substituteObligations(obligations, subst)
	}
	ok, detail, _ := c.obligationSetSatisfied(obligations)
	if ok {
		return
	}
	message := detail
	if message == "" {
		message = fmt.Sprintf("type alias '%s' constraints not satisfied", alias.AliasName)
	} else {
		message = fmt.Sprintf("type alias '%s': %s", alias.AliasName, detail)
	}
	diagNode := node
	if diagNode == nil {
		diagNode = alias.Definition
	}
	c.addDiagnostic(Diagnostic{
		Message: message,
		Node:    diagNode,
	})
}

// ExportedSymbols returns the public bindings declared in the last module that was checked.
func (c *Checker) ExportedSymbols() []ExportedSymbol {
	if len(c.publicDeclarations) == 0 || c.global == nil {
		return nil
	}
	out := make([]ExportedSymbol, 0, len(c.publicDeclarations))
	for _, rec := range c.publicDeclarations {
		if rec.name == "" {
			continue
		}
		exportEnv := c.moduleEnv
		if exportEnv == nil {
			exportEnv = c.global
		}
		typ, ok := exportEnv.Lookup(rec.name)
		if !ok || typ == nil {
			continue
		}
		if _, declaration := rec.node.(*ast.FunctionDefinition); declaration {
			typ = publicFunctionOverloads(typ)
		}
		out = append(out, ExportedSymbol{
			Name: rec.name,
			Type: typ,
			Node: rec.node,
		})
	}
	return out
}

// ModuleImplementations returns the implementation specs declared in the last module, excluding prelude entries.
func (c *Checker) ModuleImplementations() []ImplementationSpec {
	total := len(c.implementations)
	if total == 0 || c.preludeImplCount >= total {
		return nil
	}
	count := total - c.preludeImplCount
	out := make([]ImplementationSpec, count)
	copy(out, c.implementations[c.preludeImplCount:])
	return out
}

func (c *Checker) builtinImplsForModule(module *ast.Module) []ImplementationSpec {
	if len(c.builtinImplementations) == 0 {
		return nil
	}
	disableDisplay := moduleDefinesInterface(module, "Display")
	disableClone := moduleDefinesInterface(module, "Clone")
	disableOrd := moduleDefinesInterface(module, "Ord")
	disableError := moduleDefinesInterface(module, "Error")
	if !disableDisplay && !disableClone && !disableOrd && !disableError {
		return c.builtinImplementations
	}
	filtered := make([]ImplementationSpec, 0, len(c.builtinImplementations))
	for _, impl := range c.builtinImplementations {
		switch impl.InterfaceName {
		case "Display":
			if disableDisplay {
				continue
			}
		case "Clone":
			if disableClone {
				continue
			}
		case "Ord":
			if disableOrd {
				continue
			}
		case "Error":
			if disableError {
				continue
			}
		}
		filtered = append(filtered, impl)
	}
	return filtered
}

func moduleDefinesInterface(module *ast.Module, name string) bool {
	if module == nil || name == "" {
		return false
	}
	for _, stmt := range module.Body {
		if iface, ok := stmt.(*ast.InterfaceDefinition); ok && iface != nil && iface.ID != nil && iface.ID.Name == name {
			return true
		}
	}
	return false
}

// ModuleMethodSets returns the method-set specs declared in the last module, excluding prelude entries.
func (c *Checker) ModuleMethodSets() []MethodSetSpec {
	total := len(c.methodSets)
	if total == 0 || c.preludeMethodCount >= total {
		return nil
	}
	count := total - c.preludeMethodCount
	out := make([]MethodSetSpec, count)
	copy(out, c.methodSets[c.preludeMethodCount:])
	return out
}

// GlobalEnvironment exposes the checker’s global environment (read-only).
func (c *Checker) GlobalEnvironment() *Environment {
	return c.global
}
