package graal

import (
	"cmp"
	"maps"
	"slices"

	"able/interpreter-go/pkg/ast"
)

func (g *gen) initScanState(fn *ast.FunctionDefinition) {
	desugarSyntax(fn.Body)
	g.arrayReserves = nil
	g.boxed = map[int]int{}
	g.orBound = map[*ast.OrElseExpression]binding{}
	g.orScanned = map[*ast.OrElseExpression]bool{}
	g.orPlans = map[*ast.OrElseExpression]orPlan{}
	g.channelNews = map[*ast.MemberAccessExpression]valType{}
	g.dynNames = map[string]dynBinding{}
	g.initLocalVersions(fn)
	g.initSharedLocals(fn)
	g.generators = map[*ast.IteratorLiteral]*generatorPlan{}
	g.generatorFusions = generatorFusionCandidates(fn.Body)
	g.partials = map[ast.Expression]*partialPlan{}
	g.pipes = map[*ast.BinaryExpression]*pipePlan{}
	g.undefinedSlots = map[int]string{}
	g.patternAssignments = nil
	g.contextualLambdas = map[*ast.LambdaExpression]*ast.LambdaExpression{}
	g.awaitCollections = map[*ast.AwaitExpression]*ast.BlockExpression{}
	g.structLiteralTypes = map[*ast.StructLiteral]valType{}
	g.structLiteralSlots = map[*ast.StructLiteral][]binding{}
	g.spawnFns, g.spawnOrder = map[*ast.SpawnExpression]*fnSig{}, map[*ast.SpawnExpression]int{}
	g.spawnArgs = map[*ast.SpawnExpression][]binding{}
	if activeGlobals != nil {
		for id, field := range activeGlobals.byID {
			if field.ready && (g.inferringGlobal == nil || field.decl != g.inferringGlobal) {
				g.bindings[id] = field.binding()
			}
		}
	}
	g.scannedStmts = map[ast.Statement]bool{}
	g.patBind = map[ast.Pattern]binding{}
	g.structPatterns = nil
	g.clauseSubjects = nil
	g.arrayUnionPatterns = nil
	g.typedConversions = map[*ast.TypedPattern]binding{}
	g.typedStorePatterns = map[*ast.TypedPattern]*ast.TypedPattern{}
	g.typedWholes = map[*ast.TypedPattern]*typedDestructuring{}
	g.patternSubjects = map[*ast.AssignmentExpression]binding{}
	g.nestedSlots = map[ast.Pattern]binding{}
	g.narrowedSlots = map[ast.Pattern]binding{}
	g.unionFields = nil
	g.matchedPatterns = nil
	g.openArrayPatterns = nil
	g.matchSubject = map[*ast.MatchExpression]binding{}
	g.matchSeen = map[*ast.MatchExpression]bool{}
	g.rescues = map[*ast.RescueExpression]rescueState{}
	g.ensures = map[*ast.EnsureExpression]ensureState{}
	g.forLoops = map[*ast.ForLoop]forState{}
	g.convertedLoops, g.convertedFrom = nil, nil
	g.castMatches = map[*ast.TypeCastExpression]ast.Expression{}
	g.castFailures = map[*ast.StringLiteral]castFailure{}
	g.forPatternMismatches = map[ast.Expression]ast.Pattern{}
	g.whileResults = map[*ast.WhileLoop]binding{}
	g.whileAdditions = map[*ast.WhileLoop][]boundedAddition{}
	g.whileIndexRanges = map[*ast.WhileLoop]*indexRangeLoop{}
	g.whilePrimitiveChunks = map[*ast.WhileLoop]binding{}
	g.boundedAdditions = nil
	g.openIntegerSteps = nil
	g.openLoopBounds = map[*ast.WhileLoop]binding{}
	g.rangeState = rangeState{rangeParts: map[*ast.RangeExpression]rangeParts{}, rangeCalls: map[*ast.FunctionCall]*ast.RangeExpression{}}
	g.loops = map[*ast.LoopExpression]loopInfo{}
	g.bps = map[*ast.BreakpointExpression]bpInfo{}
	g.breakTypes = map[*ast.BreakStatement]valType{}
	g.numericUnions = map[*ast.BinaryExpression]*numericUnionPlan{}
	g.numericUnaryUnions = map[*ast.UnaryExpression]*numericUnaryUnionPlan{}
	g.initIndexState()
}

func (g *gen) noteSpawnFn(expr *ast.SpawnExpression, sig *fnSig) {
	g.spawnFns[expr] = sig
	if _, known := g.spawnOrder[expr]; !known {
		g.spawnOrder[expr] = len(g.spawnOrder)
	}
}

// orderedSpawns lists spawnFns in a fixed order, so that equal sources give
// equal code.
func (g *gen) orderedSpawns() []*ast.SpawnExpression {
	return slices.SortedFunc(maps.Keys(g.spawnFns), func(a, b *ast.SpawnExpression) int {
		return cmp.Compare(g.spawnOrder[a], g.spawnOrder[b])
	})
}
