package graal

import (
	"fmt"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/derive"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/parser"
	"able/interpreter-go/pkg/typechecker"
)

const (
	programClass = "able/prog/Program"
	futureClass  = "java/util/concurrent/FutureTask"
	tempCount    = 8
)

type fnSig struct {
	importedProducer *producerFunction

	polyCaptures        []captured
	polyAmbient         map[string]valType
	exportedEntry       bool
	exportedTarget      *fnSig
	name                string
	jvm                 string
	params              []valType
	ret                 valType
	desc                string
	fn                  *ast.FunctionDefinition
	self                valType
	home                *pkgScope
	generic             bool
	onDemand            bool // compiled when first called, where the program keeps entries
	typeParams          []string
	constraints         map[string][]string
	dependentBounds     map[string][]*ast.InterfaceConstraint
	subst               map[string]valType
	captureNames        []string
	captureTypes        []valType
	undefinedCaptures   map[string]string
	inferReturn         bool
	inferredAbrupt      bool
	inferring           bool
	spawnCallable       *valType
	spawnTarget         *partialPlan
	spawnResult         ast.Expression
	spawnSafe           *safeSpawnCallPlan
	spawnOpen           bool
	spawnOpenMember     *openMemberSpawnPlan
	spawnDynamic        *dynamicSpawnPlan
	nativeNonSuspending bool
	defaultIface        *ifaceLayout
	defaultOwner        *ifaceLayout // the interface that wrote the default body
	whereEvidence       []*ifaceLayout
	namedMethod         *boundMethod
	overloads           []*fnSig
	dynImports          map[string]dynBinding
	extern              *javaExtern
	kernelDelegate      bool
	localReturns        *localReturnScope
	lexicalReturns      *localReturnScope
	formatting          *formattingPlan
	captureRoute        *captureRoute
	chunkLiterals       bool   // lowering again after the method grew past the JVM limit
	noExpansion         bool   // see expand_call.go
	localName           string // of a local function
	nextRound           *splitRound
	emittedAs           string // the method's name when it is not jvm (replacements.go)
	forCall             bool   // specialized for a call that may choose another function
	shared              *fnSig // the specialization this signature is a caller's view of
}

type binding struct {
	slot int
	typ  valType
}

type spawnSite struct {
	pure        bool
	target      *partialPlan
	result      bool
	wrapOption  bool
	openResult  bool
	bodyRet     valType
	inline      bool
	bounded     bool
	joined      bool
	calleeClass string
	className   string
	jvm         string
	desc        string
	argc        int
	params      []valType
	argSlots    []int
	ret         valType
	cells       []string
	cellSlots   []int
}

type gen struct {
	spawnSite              int                        // source site of the `spawn` being lowered
	completingIfs          map[*ast.IfExpression]bool // see noteCompletingIfs
	completingAssignments  map[*ast.AssignmentExpression]bool
	failed                 failedNode        // the last error and where it arose
	adaptingReturn         bool              // coercing a function result (mismatch wording)
	region                 *designationScope // designations in effect at the code being lowered
	staticSite             ast.Node          // the type-qualified call being lowered, for its designations
	arrayReserves          *privateArrayReserveState
	loopRemainders         map[*ast.BinaryExpression]binding
	preserveRuntimeCodec   bool
	nominalClass           string // class whose own methods are emitted: they name field views, never link them
	semanticTypeOwner      string
	dynamicGenericExpected *valType
	dynamicOutcomeFailure  bool
	callbackInputs         *callbackInputProbe
	lambdaBodies           lambdaAnswers // lambda_body_reuse.go
	file                   string
	fn                     *fnSig
	fns                    map[string]*fnSig
	bindings               map[string]binding
	patternAssignments     *patternAssignmentState
	conditionAssignment    *ast.AssignmentExpression
	finiteCallables        *finiteCallableState
	nativeMemberOrigins    *nativeMemberOriginState
	paramSlots             int
	nextSlot               int
	tempBase               int
	scratchInt             int
	scratchRef             int
	scratchObj             int
	totalSlots             int
	schedulerBudget        int
	euclidBase             int
	euclidReady            bool
	powBase                int
	powReady               bool
	holdBase               int
	floatBase              int
	holdReady              bool
	labelN                 int
	formatters             map[string]*fnSig
	a                      *assembler
	spawns                 *[]spawnSite
	structs                map[string]*structLayout
	ifaces                 map[string]*ifaceLayout
	generics               map[string]*fnSig
	specs                  map[string]*fnSig
	subst                  map[string]valType
	aliases                map[string]*pkgScope
	boxed                  map[int]int
	updateSlots            map[*ast.StructLiteral]map[string]binding
	channelElem            *valType
	channelNews            map[*ast.MemberAccessExpression]valType
	causes                 argumentCauses
	openAwaits             map[*ast.AwaitExpression]*openAwait
	appliedCalls           map[ast.Expression]ast.Expression
	awaitedValues          map[*ast.AwaitExpression]ast.Expression
	awaitCollections       map[*ast.AwaitExpression]*ast.BlockExpression
	dynNames               map[string]dynBinding
	arrays                 map[string]valType
	patBind                map[ast.Pattern]binding
	structPatterns         map[*ast.StructPattern]*structPatternPlan
	clauseSubjects         map[*ast.MatchClause]binding // what earlier clauses leave of the subject
	arrayUnionPatterns     map[*ast.ArrayPattern]*arrayUnionPattern
	wholePatterns          map[*ast.StructPatternField]*ast.TypedPattern
	singletonPatterns      map[*ast.Identifier]*ast.TypedPattern
	typedConversions       map[*ast.TypedPattern]binding
	openErrorPattern       bool // matching an Error that an open value holds, see errorsView
	openArrayPatterns      map[*ast.ArrayPattern]*openArrayPattern
	matchedPatterns        map[ast.Pattern][]*ast.Identifier // names of patterns tested as a clause (pattern_matched_assignment.go)
	typedStorePatterns     map[*ast.TypedPattern]*ast.TypedPattern
	typedWholes            map[*ast.TypedPattern]*typedDestructuring
	patternSubjects        map[*ast.AssignmentExpression]binding
	nestedSlots            map[ast.Pattern]binding
	narrowedSlots          map[ast.Pattern]binding
	unionFields            map[*ast.StructPattern]*unionFieldPlan
	arrayMembers           map[*ast.ArrayPattern]*arrayMemberPlan
	matchSubject           map[*ast.MatchExpression]binding
	matchSeen              map[*ast.MatchExpression]bool
	patternSlots           []binding
	overlay                map[string]binding
	orBound                map[*ast.OrElseExpression]binding
	orScanned              map[*ast.OrElseExpression]bool
	orPlans                map[*ast.OrElseExpression]orPlan
	undefinedSlots         map[int]string
	forLoops               map[*ast.ForLoop]forState
	convertedLoops         map[*ast.ForLoop]*ast.ForLoop // converting_for.go
	convertedFrom          map[*ast.ForLoop]bool
	castMatches            map[*ast.TypeCastExpression]ast.Expression // narrowing casts (lower_cast_narrowing.go)
	divergingLambdas       map[*ast.LambdaExpression]bool             // inferred to never return
	castFailures           map[*ast.StringLiteral]castFailure
	forPatternMismatches   map[ast.Expression]ast.Pattern // Protocol for-loop elements raised as a failed loop pattern.
	whileResults           map[*ast.WhileLoop]binding
	provenIntegerSteps     map[ast.Node]string
	openIntegerSteps       map[ast.Node]binding
	openLoopBounds         map[*ast.WhileLoop]binding
	whileAdditions         map[*ast.WhileLoop][]boundedAddition
	whileIndexRanges       map[*ast.WhileLoop]*indexRangeLoop
	whilePrimitiveChunks   map[*ast.WhileLoop]binding
	boundedAdditions       map[ast.Node]boundedAddition
	hint                   valType
	hinted                 bool
	openResultHint         bool           // The hinted function type gives only parameter types.
	functionPosition       ast.Expression // its position expects a function of unknown type
	openPlaceholder        bool           // nested placeholder lambdas stay generic
	followingStmts         []ast.Statement
	returnedBindings       map[string]valType
	localVersions          *localVersionState
	sharedLocals           *sharedLocalState
	writeProbe             *writeProbe // shared_scoped_write.go
	arrayInterfaceCalls    map[*ast.FunctionCall]ast.Expression
	mapLiterals            map[*ast.MapLiteral]*mapLiteralPlan
	receiverContexts       map[*ast.MemberAccessExpression]valType
	receiverFrames         []*memberReceiverFrame // member_receiver_reuse.go
	operandFrames          []*operandFrame        // operand_reuse.go
	matchContexts          map[*ast.MatchClause]valType
	hashTraversals         map[ast.Expression]hashTraversal
	hashHandleScratch      *binding
	patternDoomed          bool
	rangeState
	tailCalls
	rescues            map[*ast.RescueExpression]rescueState
	ensures            map[*ast.EnsureExpression]ensureState
	ensureStack        []*ensureScope
	returnLocal        binding
	handler            binding
	handling           bool
	successOperand     ast.Expression // The operand of `or` whose hint is only what it gives on success.
	spawnFns           map[*ast.SpawnExpression]*fnSig
	spawnOrder         map[*ast.SpawnExpression]int // when noteSpawnFn first had it
	immediateJoins     map[*ast.SpawnExpression]bool
	spawnArgs          map[*ast.SpawnExpression][]binding
	partials           map[ast.Expression]*partialPlan
	safeMemberCalls    map[ast.Expression]*safeMemberCallPlan
	wrappedFieldCalls  map[*ast.FunctionCall]*wrappedFieldCallPlan
	openMemberCalls    map[ast.Expression]*openMemberCallPlan
	calledMember       *ast.MemberAccessExpression // the open member whose value is called next
	wantedTypes        map[ast.Expression]valType  // see inWantedType
	typeChanges        int                         // writes to the maps that give literals and open calls a type
	wantedNoted        map[wantedContext]bool
	breakContexts      map[*ast.BreakStatement]valType // see noteBreakContext
	memberFallbacks    map[ast.Expression]bool
	openArgumentSearch bool // see openArguments
	liveMatchClauses   map[*ast.MatchExpression][]*ast.MatchClause
	comparedLiterals   map[ast.Expression]valType // see typeComparedLiteral
	mapLocals          int                        // map literals planned so far
	adoptedLiterals    map[ast.Expression]valType // unsuffixed literals with the type of their siblings
	pipes              map[*ast.BinaryExpression]*pipePlan
	generators         map[*ast.IteratorLiteral]*generatorPlan
	generatorFusions   map[*ast.IteratorLiteral]*ast.ForLoop
	loopStack          []loopTarget
	loops              map[*ast.LoopExpression]loopInfo
	bpStack            []bpTarget
	leavesBreakpoints  bool // a nested function leaves one of this frame's breakpoints
	bps                map[*ast.BreakpointExpression]bpInfo
	breakTypes         map[*ast.BreakStatement]valType
	numericUnions      map[*ast.BinaryExpression]*numericUnionPlan
	numericUnaryUnions map[*ast.UnaryExpression]*numericUnaryUnionPlan
	scalarArrays       *scalarArrayState
	utf8Snapshots      *utf8SnapshotState
	scannedStmts       map[ast.Statement]bool
	indexState
	resultFlow
	contextualLambdas           map[*ast.LambdaExpression]*ast.LambdaExpression
	structLiteralTypes          map[*ast.StructLiteral]valType
	structLiteralSlots          map[*ast.StructLiteral][]binding
	inferringGlobal             *ast.AssignmentExpression
	returnInference             *returnInference
	checkingUnreachableOperands bool
}

func compileSource(filename string, source []byte, dynamicSource ...bool) ([]byte, error) {
	modParser, err := parser.NewModuleParser()
	if err != nil {
		return nil, err
	}
	defer modParser.Close()
	module, err := modParser.ParseModule(source)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	ast.ResolveOutcomeNames(module)
	if err := checkSourceImports(module); err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	desugarSyntax(module)
	resetCompileState()
	scopedProgram = &scopedProgramSource{Version: 1, Entry: filename, Dir: currentSourceDirectory(), Single: true, Dynamic: runtimeSourceFlag(dynamicSource), Context: captureScopedCompilerContext(),
		Modules: []scopedModuleSource{{Name: filename, Files: []scopedSourceFile{{Path: filename, Source: string(source)}}}}}
	if !runtimeSourceFlag(dynamicSource) {
		if name, err := driver.FilePackage(filename); err == nil {
			scopedProgram.packageName = name
		}
	}
	if len(incomingScopedProgram) != 0 {
		if err := restoreScopedProgramMetadata(); err != nil {
			return nil, err
		}
	}
	if body, handled, err := compileDynamicImportedSource(filename, module, dynamicSource...); handled || err != nil {
		return body, err
	}
	if err := expandDerives(filename, module); err != nil {
		return nil, err
	}
	derive.DropRules(module)
	var sourcePlan *deadCodePlan
	if !runtimeSourceFlag(dynamicSource) {
		sourcePlan = planDeadCode([]deadCodeModule{{full: filename, ast: module}}, nil)
	}
	if runtimeSourceFlag(dynamicSource) {
		if err := rejectUnusableFunctions(filename, module); err != nil {
			return nil, err
		}
	}
	if err := prepareModuleGlobals(filename, module, nil); err != nil {
		return nil, err
	}
	if err := resolveModuleBindings(filename, module); err != nil {
		return nil, err
	}
	if err := collectAliases(filename, module); err != nil {
		return nil, err
	}
	ifaces, err := declareInterfaces(filename, module, "")
	if err != nil {
		return nil, err
	}
	structs, structOrder, err := collectStructs(filename, module, ifaces, "")
	if err != nil {
		return nil, err
	}
	nameClauseTypes(module, structs, ifaces)
	if runtimeSourceFlag(dynamicSource) {
		if err := rejectUndeclaredTypeNames(filename, module, structs, ifaces); err != nil {
			return nil, err
		}
	}
	if err := defineInterfaceMethods(filename, module, ifaces, structs); err != nil {
		return nil, err
	}
	fns, generics, err := collectFunctions(filename, module, structs, ifaces, "")
	if err != nil {
		return nil, err
	}
	if err := checkDesignations(filename, nil, structs, ifaces); err != nil {
		return nil, err
	}
	home := &pkgScope{types: currentTypes(), full: filename, ast: module, structs: structs, ifaces: ifaces,
		fns: fns, fnByName: map[string]*fnSig{}, generics: generics, specs: map[string]*fnSig{}}
	for _, fn := range fns {
		setFunctionHome(fn, home)
		home.fnByName[fn.name] = fn
		if fn.subst != nil {
			home.specs[fn.jvm] = fn
		}
	}
	for _, fn := range generics {
		setFunctionHome(fn, home)
	}
	if activeGlobals != nil {
		activeGlobals.home = home
	}
	home.dynamicSource = runtimeSourceFlag(dynamicSource)
	setTemplateHomes(home)
	if sourcePlan != nil {
		activeDeadCode = planDeadCode([]deadCodeModule{{full: filename, ast: module}}, sourcePlan)
		defer func() { activeDeadCode = nil }()
	}
	return finishProgram(filename, fns, generics, structs, structOrder, ifaces)
}

func (g *gen) prescan(fn *ast.FunctionDefinition) error {
	if g.fn != nil {
		if err := validateImportedProducerBody(g.fn.home, fn.Body); err != nil {
			return g.fail(fn, "%v", err)
		}
	}
	g.initScanState(fn)
	slot := g.bindCaptureParams()
	if g.expansion != nil {
		slot = g.expansion.base
	}
	for _, param := range fn.Params {
		name, typ, err := paramType(param, g.structs, g.fn.self, g.ifaces, g.subst)
		if err != nil {
			return placeError(g.file, param, err)
		}
		if _, ok := g.bindings[name]; ok && name != "_" {
			return g.fail(param, "parameter '%s' is declared twice", lexicalSourceName(name))
		}
		g.bindings[name] = binding{slot: slot, typ: typ}
		slot += typ.slots()
	}
	g.paramSlots = slot
	g.nextSlot = slot
	g.bindPolymorphicCaptures()
	if err := g.bindModuleDynImports(); err != nil {
		return err
	}
	savedHint, hadHint := g.hint, g.hinted
	if fn.ReturnType != nil && g.fn.ret.kind != kindVoid {
		g.hint, g.hinted = g.fn.ret, true
	}
	g.noteCompletingIfs(fn.Body)
	g.noteCompletingAssignments(fn.Body)
	g.noteReturnedBindingContexts(fn.Body)
	err := g.scanStmts(fn.Body.Body)
	g.hint, g.hinted = savedHint, hadHint
	if tail := resultExpression(fn.Body); err == nil && fn.ReturnType == nil && !g.fn.inferReturn && g.openEmptyLiteral(tail) {
		err = g.adoptSiblingType(tail, siblingTypes{g.fn.ret}) // the other results gave the type
	}
	if err != nil {
		return err
	}
	if (len(g.ensures) != 0 || g.leavesBreakpoints) && g.fn.ret.kind != kindVoid {
		g.returnLocal = g.allocSlot(g.fn.ret)
	}
	for _, expr := range g.orderedSpawns() {
		sig := g.spawnFns[expr]
		if _, block := expr.Expression.(*ast.BlockExpression); block {
			continue
		}
		for _, typ := range sig.params {
			g.spawnArgs[expr] = append(g.spawnArgs[expr], g.allocSlot(typ))
		}
	}
	g.finishLocals()
	return nil
}

func paramType(param *ast.FunctionParameter, structs map[string]*structLayout, self valType, ifaces map[string]*ifaceLayout, subst map[string]valType) (string, valType, error) {
	if param == nil || param.Name == nil {
		return "", valType{}, fmt.Errorf("missing parameter name")
	}
	switch name := param.Name.(type) {
	case *ast.Identifier:
		if param.ParamType == nil {
			return "", valType{}, fmt.Errorf("parameter %[1]s needs a type: nothing here says what it takes, write `%[1]s: Type`", sourceVariableName(name.Name))
		}
		typ, err := resolveParamType(param.ParamType, structs, self, ifaces, subst)
		if err != nil {
			return "", valType{}, err
		}
		return name.Name, valueType(typ), nil
	case *ast.TypedPattern:
		id, ok := name.Pattern.(*ast.Identifier)
		if !ok {
			return "", valType{}, fmt.Errorf("parameter must be a plain name")
		}
		typ, err := resolveParamType(name.TypeAnnotation, structs, self, ifaces, subst)
		if err != nil {
			return "", valType{}, err
		}
		return id.Name, valueType(typ), nil
	default:
		return "", valType{}, fmt.Errorf("parameter must be a plain name")
	}
}

func (g *gen) emitFunctionBody(block *ast.BlockExpression) (bool, error) {
	if block == nil {
		return false, g.fail(nil, "function %s is missing a body", g.fn.name)
	}
	if handled, err := g.emitConditionalNominalTail(block); handled || err != nil {
		return handled, err
	}
	stmts := block.Body
	if len(stmts) == 0 && g.fn.ret.kind == kindResult && g.fn.ret.elem != nil && (g.fn.ret.elem.kind == kindUnit || g.fn.ret.elem.kind == kindVoid) {
		g.emitUnit() // an empty body of a `!void` function succeeds with void
		if err := g.adaptReturn(unitType(), block); err != nil {
			return false, err
		}
		return true, nil
	}
	for i, stmt := range stmts {
		last := i == len(stmts)-1
		if last && g.fn.ret.kind != kindVoid && g.fn.ret.kind != kindUnit && !g.statementTerminates(stmt) {
			var typ valType
			var err error
			if expr, ok := stmt.(ast.Expression); ok && isValueStmt(stmt) {
				if g.flowNever(expr) {
					_, err := g.emitTransferExpr(expr)
					return true, err
				}
				if err := g.noteExpectedLambda(expr, g.fn.ret); err != nil {
					return false, err
				}
				leave := g.offerReturn(expr)
				typ, err = g.emitExpected(expr, g.fn.ret)
				leave()
			} else {
				typ, err = g.emitStatementValue(stmt)
			}
			if err == transferredOperand || err == nil && typ.kind == kindNever {
				return true, nil // `[1, fail()]` never has a value to return.
			}
			if err != nil {
				return false, err
			}
			if err := g.adaptReturn(typ, stmt); err != nil {
				return false, err
			}
			return true, nil
		}
		g.emitTestFileEntry(stmts, i)
		leave := g.enterAccessStepProof(stmts, i)
		terminated, err := g.emitStmt(stmt)
		leave()
		if err != nil || terminated {
			return terminated, err
		}
	}
	return false, nil
}

func (g *gen) emitStmt(stmt ast.Statement) (terminated bool, err error) {
	defer func() {
		g.locateFailure(err, stmt)
		if err == transferredOperand {
			terminated, err = true, nil
		}
	}()
	defer g.source(stmt)()
	defer g.inRegion(stmt)()
	defer g.enterTail(stmt)()
	// A statement's value is discarded: what the enclosing block is expected to
	// yield says nothing about it.
	hint, hinted := g.hint, g.hinted
	g.hinted = false
	defer func() { g.hint, g.hinted = hint, hinted }()
	if message, failed := g.evaluationFailureOf(stmt); failed {
		_, err := g.emitEvaluationFailure(stmt, message)
		return true, err
	}
	if expr, ok := stmt.(ast.Expression); ok {
		if spawn := discardedSpawn(expr); spawn != nil {
			return false, g.emitDetachedSpawn(spawn)
		}
		if err := g.checkUnusedError(expr); err != nil {
			return false, err
		}
		if native, err := g.nativeArrayInterfaceCall(expr); native != nil || err != nil {
			if err != nil {
				return false, err
			}
			return g.emitStmt(native)
		}
		if _, call := expr.(*ast.FunctionCall); call && containsPlaceholder(expr) {
			// `add(@, 2)` alone makes a function that nothing uses.
			if typ, made, err := g.emitPlaceholder(expr); made || err != nil {
				if err == nil {
					g.discard(typ)
				}
				return false, err
			}
		}
		if done, err := g.emitPlannedCallStatement(expr); done || err != nil {
			return false, err
		}
	}
	if g.indexFailures[stmt] {
		return true, g.emitRaise(stmt.(ast.Expression))
	}
	switch n := stmt.(type) {
	case *ast.PropagationExpression, *ast.UnwrapExpression:
		typ, err := g.emitTransferExpr(n.(ast.Expression))
		if err != nil || typ.kind == kindNever {
			return typ.kind == kindNever, err
		}
		g.discard(typ)
		return false, nil
	case *ast.ReplaceStatement:
		return false, g.fail(n, "%v", errReplaceOutsideTest)
	case *ast.ReturnStatement:
		return g.emitReturn(n)
	case *ast.EnsureExpression, *ast.RescueExpression, *ast.OrElseExpression:
		typ, err := g.emitTransferExpr(n.(ast.Expression))
		if err != nil || typ.kind == kindNever {
			return typ.kind == kindNever, err
		}
		g.discard(typ)
		return false, nil
	case *ast.IfExpression:
		if done, err := g.emitConditionalStep(n); done || err != nil {
			return false, err
		}
		return g.emitIf(n, false)
	case *ast.WhileLoop:
		typ, err := g.emitWhileValue(n, false)
		return typ.kind == kindNever, err
	case *ast.ForLoop:
		return false, g.emitFor(n)
	case *ast.MatchExpression:
		return g.emitMatchStmt(n)
	case *ast.LoopExpression:
		typ, err := g.emitLoop(n, false)
		return typ.kind == kindNever, err
	case *ast.BreakpointExpression:
		typ, err := g.emitBreakpoint(n, false)
		return typ.kind == kindNever, err
	case *ast.BreakStatement:
		return true, g.emitBreak(n)
	case *ast.ContinueStatement:
		return true, g.emitContinue(n)
	case *ast.AssignmentExpression:
		return g.flowNever(n), g.emitAssign(n)
	case *ast.BlockExpression:
		return g.emitPlannedBlock(n)
	case *ast.FunctionCall:
		if done, err := g.emitDiscardedCall(n); done || err != nil {
			return false, err
		}
		if typ, found, err := g.emitArrayFactory(n); found || err != nil {
			if err != nil {
				return false, err
			}
			g.discard(typ)
			return false, nil
		}
		if plan, err := g.openMemberCall(n); plan != nil || err != nil {
			if err != nil {
				return false, err
			}
			typ, err := g.emitExpr(n)
			if err == nil {
				g.discard(typ)
			}
			return false, err
		}
		if member, ok := n.Callee.(*ast.MemberAccessExpression); ok && (member.Safe || g.rangeCall(n) != nil || g.awaited(n) != nil) || g.applied(n) != nil {
			typ, err := g.emitExpr(n)
			if err == nil {
				g.discard(typ)
			}
			return false, err
		}
		if typ, found, err := g.emitKernelBridge(n, false); found || err != nil {
			if err != nil {
				return false, err
			}
			g.discard(typ)
			return false, nil
		}
		if typ, ok, err := g.emitFutureHelper(n); ok || err != nil {
			if err != nil {
				return false, err
			}
			g.discard(typ)
			return false, nil
		}
		if typ, ok, err := g.emitFuncCall(n); ok || err != nil {
			if err != nil {
				return false, err
			}
			g.discard(typ)
			return false, nil
		}
		if rewritten := selfCall(n); rewritten != nil {
			n = rewritten
		}
		if typ, ok, err := g.emitDynScalarCall(n, "discard"); ok || err != nil {
			if err != nil {
				return false, err
			}
			g.discard(typ)
			return false, nil
		}
		if typ, ok, err := g.emitPackageCall(n); ok || err != nil {
			if err != nil {
				return false, err
			}
			g.discard(typ)
			return false, nil
		}
		if mem, ok := n.Callee.(*ast.MemberAccessExpression); ok {
			typ, err := g.emitArrayCall(mem, n, false)
			if err != nil {
				return false, err
			}
			g.discard(typ)
			return false, nil
		}
		if isPrint(n) {
			return false, g.emitPrint(n)
		}
		sig, err := g.prepareCall(n)
		if err != nil {
			return false, err
		}
		sig, err = g.discardedResultMethod(sig)
		if err != nil {
			return false, err
		}
		return false, g.callDiscarded(sig)
	case *ast.SpawnExpression:
		return false, g.emitDetachedSpawn(n)
	case *ast.DynImportStatement:
		return false, g.emitDynImport(n)
	case *ast.RaiseStatement:
		if err := g.emitRaise(n.Expression); err != nil {
			return false, err
		}
		return true, nil
	case *ast.RethrowStatement:
		if !g.handling {
			return false, g.fail(n, "rethrow is only valid inside rescue")
		}
		g.a.aload(g.handler.slot)
		g.a.athrow()
		return true, nil
	default:
		if expr, ok := stmt.(ast.Expression); ok && isValueStmt(stmt) {
			typ, err := g.emitExpr(expr)
			if err != nil {
				return false, err
			}
			g.discard(typ)
			return false, nil
		}
		if message := typechecker.LocalDeclarationMessage(stmt); message != "" {
			return false, g.fail(stmt, "%s", message)
		}
		return false, g.fail(stmt, "unsupported statement")
	}
}

func (g *gen) emitRawExpr(expr ast.Expression) (_ valType, err error) {
	defer func() { g.locateFailure(err, expr) }()
	if binding, found := g.importedCallableValue(expr); found {
		g.emitDynamicConsumer(binding, "()"+fieldValueType().descriptor(), "reference")
		return dynamicValueType(), nil
	}
	if typ, ok, err := g.emitPlaceholder(expr); ok || err != nil {
		return typ, err
	}
	if typ, found, err := g.emitAbruptOperation(expr); found || err != nil {
		return typ, err
	}
	switch n := expr.(type) {
	case *ast.IntegerLiteral:
		return g.emitIntegerLiteral(n, false)
	case *ast.FloatLiteral:
		return g.emitFloatLiteral(n)
	case *ast.CharLiteral:
		return g.emitCharLiteral(n)
	case *ast.BooleanLiteral:
		if n.Value {
			g.a.iconst(1)
		} else {
			g.a.iconst(0)
		}
		return boolType(), nil
	case *ast.StringLiteral:
		if failure, ok := g.castFailures[n]; ok {
			return g.emitCastFailureMessage(n, failure)
		}
		g.a.ldcString(n.Value)
		if g.a.err != nil {
			return valType{}, g.fail(n, "%v", g.a.err)
		}
		return stringType(), nil
	case *ast.StringInterpolation:
		return g.emitInterpolation(n)
	case *ast.RangeExpression:
		return g.emitRange(n)
	case *ast.LoopExpression:
		return g.emitLoop(n, true)
	case *ast.BreakpointExpression:
		return g.emitBreakpoint(n, true)
	case *ast.ImplicitMemberExpression:
		return g.emitImplicitMember(n)
	case *ast.Identifier:
		if n.Name == "void" {
			g.emitUnit()
			return unitType(), nil
		}
		if typ, found, err := g.emitFiniteCallableValue(n); found || err != nil {
			return typ, err
		}
		if g.overlay != nil {
			if b, ok := g.overlay[n.Name]; ok {
				g.load(b.slot, b.typ)
				return g.emitNilChecked(n, b.typ)
			}
		}
		b, ok := g.bindings[n.Name]
		if !ok {
			if typ, ok := g.singletonByName(n.Name); ok {
				g.emitSingleton(typ)
				return typ, nil
			}
			if typ, ok := g.definitionValue(n.Name); ok {
				g.a.newObject(typ.class)
				g.a.dup()
				g.a.invoke(0xb7, typ.class, "<init>", "()V", true)
				return typ, nil
			}
			return g.emitNamedFunc(n)
		}
		g.load(b.slot, b.typ)
		return g.emitNilChecked(n, b.typ)
	case *ast.UnaryExpression:
		if result, handled, err := g.emitDynamicUnary(n); handled || err != nil {
			return result, err
		}
		if n.Operator == ast.UnaryOperatorNegate || n.Operator == ast.UnaryOperatorBitNot {
			if typ, err := g.inferType(n.Operand); err == nil && numericUnaryUnion(typ, n.Operator) {
				return g.emitNumericUnaryUnion(n, typ)
			}
		}
		if candidate, value, found, err := g.protocolUnary(n); found || err != nil {
			if err != nil {
				return valType{}, err
			}
			if _, err := g.emitExpr(n.Operand); err != nil {
				return valType{}, err
			}
			return g.emitProtocolMethod(candidate, value, n)
		}
		if n.Operator == ast.UnaryOperatorNegate {
			if lit, ok := n.Operand.(*ast.IntegerLiteral); ok {
				return g.emitIntegerLiteral(lit, true)
			}
		}
		if n.Operator == ast.UnaryOperatorNot {
			return g.emitNot(n.Operand)
		}
		if n.Operator == ast.UnaryOperatorBitNot {
			typ, err := g.emitDynamicOperandExpr(n.Operand)
			if err != nil {
				return valType{}, err
			}
			if typ.kind == kindWide {
				g.a.invoke(0xb8, wideClass, "not", "("+typ.descriptor()+")"+typ.descriptor(), false)
				return typ, nil
			}
			if typ.kind != kindLong || typ.character {
				return valType{}, g.fail(n, "bitwise complement requires an i64")
			}
			g.a.lconst(-1)
			g.a.lxor()
			if typ.unsigned && typ.bits() < 64 {
				g.a.lconst(int64((uint64(1) << typ.bits()) - 1))
				g.a.land()
			}
			return typ, nil
		}
		if n.Operator != ast.UnaryOperatorNegate {
			return valType{}, g.fail(n, "operator %s is not lowered yet", n.Operator)
		}
		typ, err := g.emitDynamicOperandExpr(n.Operand)
		if err != nil {
			return valType{}, err
		}
		if typ.floating() {
			g.a.floatNeg(typ.vinfo())
			return typ, nil
		}
		if typ.kind == kindWide {
			g.a.iconst(boolInt(typ.unsigned))
			g.a.invoke(0xb8, wideClass, "negate", "("+typ.descriptor()+"Z)"+typ.descriptor(), false)
			return typ, nil
		}
		if typ.kind != kindLong || typ.character {
			return valType{}, g.fail(n, "negation requires a numeric operand")
		}
		g.integerShape(typ)
		g.a.invoke(0xb8, "able/prog/Numerics", "negate", "(JIZ)J", false)
		return typ, nil
	case *ast.TypeCastExpression:
		return g.emitCast(n)
	case *ast.BinaryExpression:
		if n.Operator == "&&" || n.Operator == "||" {
			return g.emitLogic(n.Operator, n.Left, n.Right)
		}
		return g.emitBinary(n)
	case *ast.FunctionCall:
		defer g.atStaticSite(n)()
		if typ, found, err := g.emitKernelBridge(n, false); found || err != nil {
			return typ, err
		}
		if typ, ok, err := g.emitFutureHelper(n); ok || err != nil {
			return typ, err
		}
		if rewritten := selfCall(n); rewritten != nil {
			n = rewritten
		}
		if typ, ok, err := g.emitArrayFactory(n); ok || err != nil {
			return typ, err
		}
		if typ, ok, err := g.emitFuncCall(n); ok || err != nil {
			return typ, err
		}
		if typ, ok, err := g.emitDynFunc(n); ok || err != nil {
			return typ, err
		}
		if typ, ok, err := g.emitPackageCall(n); ok || err != nil {
			return typ, err
		}
		if mem, ok := n.Callee.(*ast.MemberAccessExpression); ok {
			return g.emitArrayCall(mem, n, true)
		}
		if isPrint(n) {
			return valType{kind: kindVoid}, g.emitPrint(n)
		}
		sig, err := g.prepareCall(n)
		if err != nil {
			return valType{}, err
		}
		return g.callStatic(sig)
	case *ast.IfExpression:
		return g.emitIfValue(n)
	case *ast.BlockExpression:
		return g.emitBlockValue(n)
	case *ast.StructLiteral:
		return g.emitStructLiteral(n)
	case *ast.MapLiteral:
		return g.emitMapLiteral(n)
	case *ast.ArrayLiteral:
		return g.emitArrayLiteral(n)
	case *ast.IndexExpression:
		return g.emitIndex(n)
	case *ast.MatchExpression:
		return g.emitMatch(n)
	case *ast.RescueExpression:
		return g.emitRescue(n)
	case *ast.EnsureExpression:
		return g.emitEnsure(n)
	case *ast.NilLiteral:
		g.a.aconstNull()
		g.a.checkcast("java/lang/Object")
		return nilType(), nil
	case *ast.LambdaExpression:
		return g.emitLambda(n)
	case *ast.IteratorLiteral:
		return g.emitGenerator(n)
	case *ast.PropagationExpression:
		return g.emitPropagate(n)
	case *ast.UnwrapExpression:
		return g.emitUnwrap(n)
	case *ast.OrElseExpression:
		return g.emitOrElse(n)
	case *ast.MemberAccessExpression:
		return g.emitMember(n)
	case *ast.SpawnExpression:
		typ, err := g.spawnType(n)
		if err != nil {
			return valType{}, err
		}
		if err := g.emitSpawnRef(n); err != nil {
			return valType{}, err
		}
		return typ, nil
	case *ast.AwaitExpression:
		return g.emitAwait(n)
	case *ast.AssignmentExpression:
		return g.emitAssignmentValue(n)
	default:
		return valType{}, g.fail(expr, "unsupported expression")
	}
}

func (g *gen) prepareCall(call *ast.FunctionCall) (*fnSig, error) {
	if sig, ok, err := g.preparePackageCall(call); ok || err != nil {
		return sig, err
	}
	id, ok := call.Callee.(*ast.Identifier)
	if !ok {
		return nil, g.fail(call, "call target must be a function name")
	}
	sig, normalized, err := g.namedFunction(g.fns[id.Name], g.generics[id.Name], call)
	if err != nil {
		return nil, err
	}
	if sig == nil {
		if method, found, err := g.methodFunctionSig(activeGlobals, id.Name, call); found || err != nil {
			if err != nil {
				return nil, err
			}
			return method, g.emitCallArguments(method, call)
		}
		return nil, g.fail(call, "%s", unknownName("unknown function "+id.Name, id.Name))
	}
	if err := g.emitCallArguments(sig, normalized); err != nil {
		return nil, err
	}
	return sig, nil
}
