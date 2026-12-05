package semanticruntime

import (
	"fmt"
	"testing"
	"time"

	"able/interpreter-go/internal/semanticabi"
)

var patternBindingBufferSink []executionValue

type patternBindingBufferFixture struct {
	executor            *Executor
	code                *executableCode
	oneSubject          executionValue
	sixSubject          executionValue
	nestedSubject       executionValue
	nestedSecond        executionValue
	nestedLeaf          executionValue
	nestedTail          executionValue
	nestedSecondPattern uint32
}

func TestPatternBindingBufferFeasibility(t *testing.T) {
	fixture := newPatternBindingBufferFixture(t)

	t.Run("allocation_and_repeated_cpu_model", func(t *testing.T) {
		for _, model := range []struct {
			name    string
			site    uint32
			subject executionValue
			width   int
		}{
			{name: "one_binding", site: 0, subject: fixture.oneSubject, width: 1},
			{name: "six_bindings", site: 1, subject: fixture.sixSubject, width: 6},
		} {
			t.Run(model.name, func(t *testing.T) {
				baselineAllocs := testing.AllocsPerRun(1_000, func() {
					values, matched, err := matchClausePatternAllocatingModel(
						fixture.executor, fixture.code, model.site, 0, model.subject,
					)
					if err != nil || !matched {
						panic(fmt.Sprintf("allocating model: matched=%t err=%v", matched, err))
					}
					patternBindingBufferSink = values
				})
				reused := make([]executionValue, 0, model.width)
				candidateAllocs := testing.AllocsPerRun(1_000, func() {
					var matched bool
					var err error
					reused, matched, err = matchClausePatternReusingModel(
						fixture.executor, fixture.code, model.site, 0, model.subject, reused,
					)
					if err != nil || !matched {
						panic(fmt.Sprintf("reuse model: matched=%t err=%v", matched, err))
					}
					patternBindingBufferSink = reused
				})
				production := make([]executionValue, 0, model.width)
				productionAllocs := testing.AllocsPerRun(1_000, func() {
					var matched bool
					var err error
					production, matched, err = fixture.executor.matchClausePattern(
						fixture.code, model.site, 0, model.subject, production,
					)
					if err != nil || !matched {
						panic(fmt.Sprintf("production reuse: matched=%t err=%v", matched, err))
					}
					patternBindingBufferSink = production
				})
				if baselineAllocs < 1 || candidateAllocs != 0 || productionAllocs != 0 {
					t.Fatalf(
						"allocations/run: baseline=%.2f model=%.2f production=%.2f",
						baselineAllocs, candidateAllocs, productionAllocs,
					)
				}

				baseline, candidate := patternBindingRepeatedCPU(
					t, &fixture, model.site, model.subject, model.width,
				)
				if averageDuration(candidate) >= averageDuration(baseline) {
					t.Fatalf(
						"reused buffer did not clear CPU model: baseline=%v candidate=%v",
						baseline, candidate,
					)
				}
				t.Logf(
					"width=%d allocations/run %.2f -> model %.2f / production %.2f; repeated ns/op %v -> %v",
					model.width,
					baselineAllocs,
					candidateAllocs,
					productionAllocs,
					durationsPerOperation(baseline, patternBindingModelIterations),
					durationsPerOperation(candidate, patternBindingModelIterations),
				)
			})
		}
	})

	t.Run("nested_struct_array_rest_order_and_identity", func(t *testing.T) {
		baseline, matched, err := matchClausePatternAllocatingModel(
			fixture.executor, fixture.code, 2, 0, fixture.nestedSubject,
		)
		if err != nil || !matched {
			t.Fatalf("allocating nested model: matched=%t err=%v", matched, err)
		}
		candidate, matched, err := matchClausePatternReusingModel(
			fixture.executor,
			fixture.code,
			2,
			0,
			fixture.nestedSubject,
			make([]executionValue, 0, 5),
		)
		if err != nil || !matched {
			t.Fatalf("reuse nested model: matched=%t err=%v", matched, err)
		}
		if len(candidate) != 5 || len(baseline) != len(candidate) {
			t.Fatalf("nested binding widths = %d and %d", len(baseline), len(candidate))
		}
		for _, index := range []int{0, 1, 2, 4} {
			if baseline[index] != candidate[index] {
				t.Fatalf("binding %d changed identity", index)
			}
		}
		if candidate[0] != fixture.nestedLeaf ||
			candidate[1] != fixture.nestedLeaf ||
			candidate[2] != fixture.nestedSecond {
			t.Fatalf("nested bindings are out of order: %#v", candidate)
		}
		outer, err := fixture.executor.patternStructSubject(fixture.nestedSubject)
		if err != nil {
			t.Fatal(err)
		}
		outerSlot, err := fixture.executor.instance.Heap().resolveSlot(
			semanticabi.ObjectID(outer.payload()),
		)
		if err != nil {
			t.Fatal(err)
		}
		if candidate[4] != executionCell(outerSlot.object.Fields[1].Cells[0]) {
			t.Fatal("whole nested Array binding lost source identity")
		}
		rest, err := fixture.executor.arrayObject(candidate[3:4], 1)
		if err != nil {
			t.Fatal(err)
		}
		if cells := rest.object.Fields[0].Cells; len(cells) != 1 ||
			executionCell(cells[0]) != fixture.nestedTail {
			t.Fatalf("rest binding = %#v", cells)
		}
	})

	t.Run("failed_pattern_and_guard_rejection_discard_tentative_cells", func(t *testing.T) {
		original := fixture.code.image.Patterns[fixture.nestedSecondPattern]
		failed := original
		failed.Kind = semanticabi.PatternLiteral
		failed.Binding = semanticabi.NoIndex
		failed.Constant = 0
		fixture.code.image.Patterns[fixture.nestedSecondPattern] = failed
		t.Cleanup(func() {
			fixture.code.image.Patterns[fixture.nestedSecondPattern] = original
		})

		reused := make([]executionValue, 5)
		for index := range reused {
			reused[index] = fixture.nestedLeaf
		}
		reused, matched, err := matchClausePatternReusingModel(
			fixture.executor, fixture.code, 2, 0, fixture.nestedSubject, reused,
		)
		if err != nil || matched || len(reused) != 0 || cap(reused) < 5 {
			t.Fatalf(
				"failed model = len %d cap %d matched=%t err=%v",
				len(reused), cap(reused), matched, err,
			)
		}
		for index, value := range reused[:cap(reused)] {
			if value != (executionValue{}) {
				t.Fatalf("failed tentative binding %d retained %#v", index, value)
			}
		}
		production := make([]executionValue, 5)
		for index := range production {
			production[index] = fixture.nestedLeaf
		}
		production, matched, err = fixture.executor.matchClausePattern(
			fixture.code, 2, 0, fixture.nestedSubject, production,
		)
		if err != nil || matched || len(production) != 0 {
			t.Fatalf(
				"failed production match = len %d matched=%t err=%v",
				len(production), matched, err,
			)
		}
		for index, value := range production[:cap(production)] {
			if value != (executionValue{}) {
				t.Fatalf("production failure retained binding %d", index)
			}
		}

		fixture.code.image.Patterns[fixture.nestedSecondPattern] = original
		reused, matched, err = matchClausePatternReusingModel(
			fixture.executor, fixture.code, 2, 0, fixture.nestedSubject, reused,
		)
		if err != nil || !matched {
			t.Fatalf("guard setup match: matched=%t err=%v", matched, err)
		}
		frame := &executionFrame{
			patternValues: reused,
			patternSite:   2,
			patternClause: 0,
			patternReady:  true,
		}
		guardBinding := frame.patternValues[0]
		if guardBinding != fixture.nestedLeaf {
			t.Fatal("guard did not observe tentative binding")
		}
		frame.clearPatternState()
		if frame.patternReady || len(frame.patternValues) != 0 {
			t.Fatal("guard rejection left frame pattern state visible")
		}
		for index, value := range frame.patternValues[:cap(frame.patternValues)] {
			if value != (executionValue{}) {
				t.Fatalf("guard rejection retained binding %d", index)
			}
		}
	})

	t.Run("recursive_frames_do_not_alias_and_release_clears", func(t *testing.T) {
		code := &executableCode{image: &semanticabi.Image{
			Functions: []semanticabi.FunctionRecord{{RegisterCount: 1}},
		}}
		caller := fixture.executor.acquireFrame(code)
		caller.patternValues = append(caller.patternValues, fixture.nestedLeaf)
		caller.patternReady = true
		callee := fixture.executor.acquireFrame(code)
		if caller == callee {
			t.Fatal("recursive call reused its active caller frame")
		}
		callee.patternValues = append(callee.patternValues, fixture.nestedTail)
		if caller.patternValues[0] != fixture.nestedLeaf {
			t.Fatal("callee pattern buffer overwrote caller")
		}
		fixture.executor.releaseFrame(callee)
		assertClearedPatternCapacity(t, callee)
		fixture.executor.releaseFrame(caller)
		assertClearedPatternCapacity(t, caller)
	})

	t.Run("tentative_cells_are_roots_until_clear", func(t *testing.T) {
		heap := NewHeap()
		leaf, err := newMatchModelString(heap, "tentative-root")
		if err != nil {
			t.Fatal(err)
		}
		executor := &Executor{instance: &Instance{heap: heap}}
		frame := &executionFrame{patternValues: []executionValue{executionCell(leaf)}}
		executor.frames = []*executionFrame{frame}
		executor.frameRoot = heap.OpenRootFrame()
		defer func() { _ = heap.CloseRootFrame(executor.frameRoot) }()
		executor.allocations = semanticCollectionPeriod
		if err := executor.maybeCollect(); err != nil {
			t.Fatal(err)
		}
		if _, err := heap.Resolve(semanticabi.ObjectID(leaf.Payload)); err != nil {
			t.Fatalf("tentative binding was not rooted: %v", err)
		}
		frame.clearPatternState()
		if err := executor.maybeCollect(); err != nil {
			t.Fatal(err)
		}
		if _, err := heap.Resolve(semanticabi.ObjectID(leaf.Payload)); err == nil {
			t.Fatal("cleared tentative binding remained rooted")
		}
	})
}

const patternBindingModelIterations = 250_000

func patternBindingRepeatedCPU(
	t *testing.T,
	fixture *patternBindingBufferFixture,
	site uint32,
	subject executionValue,
	width int,
) ([]time.Duration, []time.Duration) {
	t.Helper()
	baseline := make([]time.Duration, 5)
	candidate := make([]time.Duration, 5)
	for repetition := range baseline {
		runBaseline := func() time.Duration {
			started := time.Now()
			for iteration := 0; iteration < patternBindingModelIterations; iteration++ {
				values, matched, err := matchClausePatternAllocatingModel(
					fixture.executor, fixture.code, site, 0, subject,
				)
				if err != nil || !matched {
					t.Fatalf("baseline CPU model: matched=%t err=%v", matched, err)
				}
				patternBindingBufferSink = values
			}
			return time.Since(started)
		}
		runCandidate := func() time.Duration {
			reused := make([]executionValue, 0, width)
			started := time.Now()
			for iteration := 0; iteration < patternBindingModelIterations; iteration++ {
				var matched bool
				var err error
				reused, matched, err = matchClausePatternReusingModel(
					fixture.executor, fixture.code, site, 0, subject, reused,
				)
				if err != nil || !matched {
					t.Fatalf("candidate CPU model: matched=%t err=%v", matched, err)
				}
				patternBindingBufferSink = reused
			}
			return time.Since(started)
		}
		if repetition%2 == 0 {
			baseline[repetition] = runBaseline()
			candidate[repetition] = runCandidate()
		} else {
			candidate[repetition] = runCandidate()
			baseline[repetition] = runBaseline()
		}
	}
	return baseline, candidate
}

func matchClausePatternAllocatingModel(
	executor *Executor,
	code *executableCode,
	siteID uint32,
	clauseOffset uint32,
	subject executionValue,
) ([]executionValue, bool, error) {
	clause, err := patternBindingModelClause(code, siteID, clauseOffset)
	if err != nil {
		return nil, false, err
	}
	values := make([]executionValue, clause.BindingCount)
	matched, err := executor.matchPattern(code, clause, clause.Pattern, subject, values)
	if err != nil || !matched {
		return nil, matched, err
	}
	return values, true, nil
}

func matchClausePatternReusingModel(
	executor *Executor,
	code *executableCode,
	siteID uint32,
	clauseOffset uint32,
	subject executionValue,
	values []executionValue,
) ([]executionValue, bool, error) {
	clause, err := patternBindingModelClause(code, siteID, clauseOffset)
	if err != nil {
		return values[:0], false, err
	}
	count := int(clause.BindingCount)
	if cap(values) < count {
		values = make([]executionValue, count)
	} else {
		values = values[:count]
		clear(values)
	}
	matched, err := executor.matchPattern(code, clause, clause.Pattern, subject, values)
	if err != nil || !matched {
		clear(values)
		return values[:0], matched, err
	}
	return values, true, nil
}

func patternBindingModelClause(
	code *executableCode,
	siteID uint32,
	clauseOffset uint32,
) (semanticabi.MatchClauseRecord, error) {
	if int(siteID) >= len(code.image.MatchSites) {
		return semanticabi.MatchClauseRecord{}, fmt.Errorf("model site %d is outside image", siteID)
	}
	site := code.image.MatchSites[siteID]
	if clauseOffset >= site.ClauseCount {
		return semanticabi.MatchClauseRecord{}, fmt.Errorf("model clause %d is outside site %d", clauseOffset, siteID)
	}
	return code.image.MatchClauses[site.ClauseStart+clauseOffset], nil
}

func newPatternBindingBufferFixture(t *testing.T) patternBindingBufferFixture {
	t.Helper()
	heap := NewHeap()
	executor := &Executor{instance: &Instance{heap: heap}}
	patterns := make([]semanticabi.PatternRecord, 0, 16)
	edges := make([]semanticabi.PatternEdge, 0, 12)
	addPattern := func(record semanticabi.PatternRecord) uint32 {
		index := uint32(len(patterns))
		patterns = append(patterns, record)
		return index
	}
	addBinding := func(binding uint32) uint32 {
		record := emptyPatternBindingBufferPattern(semanticabi.PatternBinding)
		record.Binding = binding
		return addPattern(record)
	}
	addEdge := func(kind semanticabi.PatternSelectorKind, selector, pattern, binding uint32) {
		edges = append(edges, semanticabi.PatternEdge{
			Kind: kind, Selector: selector, Pattern: pattern,
			Binding: binding, Type: semanticabi.NoIndex,
		})
	}

	one := addBinding(0)
	sixChildren := make([]uint32, 6)
	for index := range sixChildren {
		sixChildren[index] = addBinding(uint32(index + 1))
	}
	six := emptyPatternBindingBufferPattern(semanticabi.PatternArray)
	six.EdgeStart = uint32(len(edges))
	for index, child := range sixChildren {
		addEdge(semanticabi.PatternSelectorArrayElement, uint32(index), child, semanticabi.NoIndex)
	}
	six.EdgeCount = uint32(len(sixChildren))
	sixPattern := addPattern(six)

	innerValue := addBinding(12)
	inner := emptyPatternBindingBufferPattern(semanticabi.PatternStruct)
	inner.EdgeStart = uint32(len(edges))
	addEdge(semanticabi.PatternSelectorPositionalField, 0, innerValue, 13)
	inner.EdgeCount = 1
	innerPattern := addPattern(inner)
	secondPattern := addBinding(14)
	nestedArray := emptyPatternBindingBufferPattern(semanticabi.PatternArray)
	nestedArray.Flags = semanticabi.PatternFlagHasRest
	nestedArray.EdgeStart = uint32(len(edges))
	addEdge(semanticabi.PatternSelectorArrayElement, 0, innerPattern, semanticabi.NoIndex)
	addEdge(semanticabi.PatternSelectorArrayElement, 1, secondPattern, semanticabi.NoIndex)
	nestedArray.EdgeCount = 2
	nestedArray.RestBinding = 15
	nestedArrayPattern := addPattern(nestedArray)
	outer := emptyPatternBindingBufferPattern(semanticabi.PatternStruct)
	outer.EdgeStart = uint32(len(edges))
	addEdge(semanticabi.PatternSelectorPositionalField, 0, nestedArrayPattern, 16)
	outer.EdgeCount = 1
	outerPattern := addPattern(outer)

	code := &executableCode{image: &semanticabi.Image{
		Constants:    []semanticabi.ConstantRecord{{Tag: semanticabi.TagKindBool}},
		Patterns:     patterns,
		PatternEdges: edges,
		PatternBinds: make([]semanticabi.PatternBindingRecord, 17),
		MatchClauses: []semanticabi.MatchClauseRecord{
			{Pattern: one, BindingStart: 0, BindingCount: 1},
			{Pattern: sixPattern, BindingStart: 1, BindingCount: 6},
			{Pattern: outerPattern, BindingStart: 12, BindingCount: 5},
		},
		MatchSites: []semanticabi.MatchSiteRecord{
			{ClauseStart: 0, ClauseCount: 1},
			{ClauseStart: 1, ClauseCount: 1},
			{ClauseStart: 2, ClauseCount: 1},
		},
		Functions: []semanticabi.FunctionRecord{{RegisterCount: 1}},
	}}

	sixValues := make([]executionValue, 6)
	for index := range sixValues {
		sixValues[index] = integerValue(3, uint64(index+1))
	}
	sixSubject, err := executor.newArrayFrom(sixValues, len(sixValues))
	if err != nil {
		t.Fatal(err)
	}
	leafCell, err := newMatchModelString(heap, "nested-leaf")
	if err != nil {
		t.Fatal(err)
	}
	tailCell, err := newMatchModelString(heap, "nested-tail")
	if err != nil {
		t.Fatal(err)
	}
	leaf := executionCell(leafCell)
	tail := executionCell(tailCell)
	innerCell := mustMatchModelStruct(t, heap, 7_001, leafCell)
	second := integerValue(3, 22)
	nestedArrayValue, err := executor.newArrayFrom(
		[]executionValue{executionCell(innerCell), second, tail},
		3,
	)
	if err != nil {
		t.Fatal(err)
	}
	outerCell := mustMatchModelStruct(t, heap, 7_002, nestedArrayValue.cell)

	return patternBindingBufferFixture{
		executor:            executor,
		code:                code,
		oneSubject:          integerValue(3, 41),
		sixSubject:          sixSubject,
		nestedSubject:       executionCell(outerCell),
		nestedSecond:        second,
		nestedLeaf:          leaf,
		nestedTail:          tail,
		nestedSecondPattern: secondPattern,
	}
}

func emptyPatternBindingBufferPattern(kind semanticabi.PatternKind) semanticabi.PatternRecord {
	return semanticabi.PatternRecord{
		Kind: kind,
		Type: semanticabi.NoIndex, Constant: semanticabi.NoIndex,
		Binding: semanticabi.NoIndex, Child: semanticabi.NoIndex,
		RestBinding: semanticabi.NoIndex,
	}
}

func assertClearedPatternCapacity(t *testing.T, frame *executionFrame) {
	t.Helper()
	if frame.patternReady || len(frame.patternValues) != 0 {
		t.Fatal("released frame retained visible pattern state")
	}
	for index, value := range frame.patternValues[:cap(frame.patternValues)] {
		if value != (executionValue{}) {
			t.Fatalf("released frame retained pattern value %d", index)
		}
	}
}

func averageDuration(values []time.Duration) time.Duration {
	var total time.Duration
	for _, value := range values {
		total += value
	}
	return total / time.Duration(len(values))
}

func durationsPerOperation(values []time.Duration, operations int) []int64 {
	result := make([]int64, len(values))
	for index, value := range values {
		result[index] = value.Nanoseconds() / int64(operations)
	}
	return result
}
