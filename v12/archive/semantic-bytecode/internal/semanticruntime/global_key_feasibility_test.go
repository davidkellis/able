package semanticruntime

import (
	"sort"
	"strings"
	"testing"
	"time"

	"able/interpreter-go/internal/semanticabi"
)

type globalKeyFeasibilityKey struct {
	packageName string
	name        string
}

type globalKeyFeasibilityOutcomeKind uint8

const (
	globalKeyFeasibilityIndexed globalKeyFeasibilityOutcomeKind = iota + 1
	globalKeyFeasibilityScanned
	globalKeyFeasibilityAmbiguous
	globalKeyFeasibilityTypeRef
)

type globalKeyFeasibilityOutcome struct {
	kind  globalKeyFeasibilityOutcomeKind
	index uint32
	name  string
}

type globalKeyFeasibilityModel struct {
	program    *semanticabi.ProgramImage
	globalSet  []bool
	legacy     map[string]uint32
	comparable map[globalKeyFeasibilityKey]uint32
}

type globalKeyFeasibilityQuery struct {
	packageName string
	name        string
	count       uint64
}

type globalKeyFeasibilityApplication struct {
	name     string
	attempts uint64
	digest   string
	queries  []globalKeyFeasibilityQuery
}

var globalKeyFeasibilitySink globalKeyFeasibilityOutcome
var globalKeyLiveSink executionValue

func TestGlobalKeyFeasibilityPreservesRealApplicationLookups(t *testing.T) {
	applications := globalKeyFeasibilityApplications()
	var totalAttempts uint64
	for applicationIndex, application := range applications {
		program := loadStaticAssociationProgram(t, application.name, uint64(14_500+applicationIndex))
		model := newGlobalKeyFeasibilityModel(program)
		var indexed, scanned, ambiguous, typeRefs uint64
		for _, query := range application.queries {
			legacy := model.lookupLegacy(query.packageName, query.name)
			comparable := model.lookupComparable(query.packageName, query.name)
			if comparable != legacy {
				t.Fatalf("%s lookup(%q,%q)=%#v, want %#v",
					application.name, query.packageName, query.name, comparable, legacy)
			}
			switch comparable.kind {
			case globalKeyFeasibilityIndexed:
				indexed += query.count
			case globalKeyFeasibilityScanned:
				scanned += query.count
			case globalKeyFeasibilityAmbiguous:
				ambiguous += query.count
			case globalKeyFeasibilityTypeRef:
				typeRefs += query.count
			default:
				t.Fatalf("%s lookup(%q,%q) has unknown outcome %#v",
					application.name, query.packageName, query.name, comparable)
			}
		}
		if got := indexed + scanned + ambiguous + typeRefs; got != application.attempts {
			t.Fatalf("%s modeled attempts=%d, want %d", application.name, got, application.attempts)
		}
		if indexed != application.attempts-6 || scanned != 0 || ambiguous != 0 || typeRefs != 6 {
			t.Fatalf("%s outcomes indexed=%d scanned=%d ambiguous=%d typerefs=%d",
				application.name, indexed, scanned, ambiguous, typeRefs)
		}
		verifyGlobalKeyFeasibilityProgramKeys(t, model)
		legacyAllocs := testing.AllocsPerRun(1000, func() {
			query := application.queries[len(application.queries)-1]
			globalKeyFeasibilitySink = model.lookupLegacy(query.packageName, query.name)
		})
		comparableAllocs := testing.AllocsPerRun(1000, func() {
			query := application.queries[len(application.queries)-1]
			globalKeyFeasibilitySink = model.lookupComparable(query.packageName, query.name)
		})
		if legacyAllocs < 0.9 {
			t.Fatalf("%s legacy allocations/query=%f, want at least 0.9", application.name, legacyAllocs)
		}
		if comparableAllocs != 0 {
			t.Fatalf("%s comparable allocations/query=%f, want 0", application.name, comparableAllocs)
		}
		legacyMedian := measureGlobalKeyFeasibility(model.lookupLegacy, application.queries)
		comparableMedian := measureGlobalKeyFeasibility(model.lookupComparable, application.queries)
		t.Logf(
			"application=%s attempts=%d unique=%d digest=%s legacy_allocs=%.0f comparable_allocs=%.0f legacy_ns_query=%.3f comparable_ns_query=%.3f speedup=%.3fx",
			application.name, application.attempts, len(application.queries), application.digest,
			legacyAllocs, comparableAllocs, legacyMedian, comparableMedian, legacyMedian/comparableMedian,
		)
		totalAttempts += application.attempts
	}
	if totalAttempts != 501_978 {
		t.Fatalf("aggregate attempts=%d, want 501978", totalAttempts)
	}
}

func TestGlobalKeyFeasibilityPreservesFallbackAndDuplicateSemantics(t *testing.T) {
	program := adversarialGlobalKeyFeasibilityProgram()
	model := newGlobalKeyFeasibilityModel(program)
	duplicate := globalKeyFeasibilityKey{packageName: "pkg.a", name: "duplicate"}
	if model.legacy["pkg.a\x00duplicate"] != 3 || model.comparable[duplicate] != 3 {
		t.Fatalf("duplicate construction did not preserve last declaration")
	}
	cases := []struct {
		packageName string
		name        string
		want        globalKeyFeasibilityOutcome
	}{
		{"pkg.a", "x", globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityIndexed, index: 0}},
		{"pkg.a", "duplicate", globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityIndexed, index: 3}},
		{"", "x", globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityAmbiguous}},
		{"wrong.package", "y", globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityScanned, index: 4}},
		{"able.core.interfaces", "KernelEq", globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityTypeRef, name: "KernelEq"}},
	}
	verifyGlobalKeyFeasibilityCases(t, model, cases)

	model.globalSet[3] = false
	unsetDuplicate := globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityScanned, index: 2}
	if got := model.lookupComparable("pkg.a", "duplicate"); got != unsetDuplicate {
		t.Fatalf("unset duplicate comparable=%#v, want %#v", got, unsetDuplicate)
	}
	if got := model.lookupLegacy("pkg.a", "duplicate"); got != unsetDuplicate {
		t.Fatalf("unset duplicate legacy=%#v, want %#v", got, unsetDuplicate)
	}
}

func TestGlobalKeyLivePreservesIndexedFallbackAndAllocationSemantics(t *testing.T) {
	executor := newGlobalKeyLiveExecutor(t)
	duplicate := globalLookupKey{packageName: "pkg.a", name: "duplicate"}
	if executor.globalByKey[duplicate] != 3 {
		t.Fatalf("duplicate construction index=%d, want 3", executor.globalByKey[duplicate])
	}
	assertGlobalKeyLiveCell(t, executor, "pkg.a", "x", executor.globals[0])
	assertGlobalKeyLiveCell(t, executor, "pkg.a", "duplicate", executor.globals[3])
	assertGlobalKeyLiveCell(t, executor, "wrong.package", "y", executor.globals[4])
	if _, err := executor.loadGlobal("x", ""); err == nil ||
		!strings.Contains(err.Error(), "global x is ambiguous") {
		t.Fatalf("unqualified ambiguity error=%v", err)
	}
	typeRef, err := executor.loadGlobal("KernelEq", "able.core.interfaces")
	if err != nil {
		t.Fatal(err)
	}
	if typeRef.tag() != semanticabi.TagKindTypeRef {
		t.Fatalf("fallback tag=%d, want TypeRef", typeRef.tag())
	}
	object, err := executor.instance.Heap().Resolve(semanticabi.ObjectID(typeRef.payload()))
	if err != nil {
		t.Fatal(err)
	}
	if object.LayoutID != semanticabi.LayoutTypeRef || string(object.Fields[0].Bytes) != "KernelEq" {
		t.Fatalf("fallback object=%#v, want KernelEq TypeRef", object)
	}
	executor.globalSet[3] = false
	assertGlobalKeyLiveCell(t, executor, "pkg.a", "duplicate", executor.globals[2])

	allocations := testing.AllocsPerRun(10_000, func() {
		var lookupErr error
		globalKeyLiveSink, lookupErr = executor.loadGlobal("x", "pkg.a")
		if lookupErr != nil {
			panic(lookupErr)
		}
	})
	if allocations != 0 {
		t.Fatalf("live comparable-key allocations/query=%f, want 0", allocations)
	}
}

func newGlobalKeyLiveExecutor(t *testing.T) *Executor {
	t.Helper()
	program := adversarialGlobalKeyFeasibilityProgram()
	executor := &Executor{
		instance:      &Instance{heap: NewHeap()},
		program:       program,
		globals:       make([]semanticabi.Cell, len(program.Globals)),
		globalSet:     make([]bool, len(program.Globals)),
		globalByKey:   make(map[globalLookupKey]uint32),
		definitions:   make(map[string][]uint32),
		errorTypes:    make(map[uint32]bool),
		errorMessages: make(map[uint32]uint32),
	}
	for index := range executor.globals {
		executor.globals[index] = immediateInteger(uint64(index + 1))
		executor.globalSet[index] = true
	}
	if err := executor.indexProgram(); err != nil {
		t.Fatal(err)
	}
	return executor
}

func assertGlobalKeyLiveCell(
	t *testing.T,
	executor *Executor,
	packageName string,
	name string,
	want semanticabi.Cell,
) {
	t.Helper()
	got, err := executor.loadGlobal(name, packageName)
	if err != nil {
		t.Fatal(err)
	}
	if got.cell != want {
		t.Fatalf("lookup(%q,%q)=%#v, want %#v", packageName, name, got.cell, want)
	}
}

func newGlobalKeyFeasibilityModel(program *semanticabi.ProgramImage) *globalKeyFeasibilityModel {
	model := &globalKeyFeasibilityModel{
		program:    program,
		globalSet:  make([]bool, len(program.Globals)),
		legacy:     make(map[string]uint32, len(program.Globals)),
		comparable: make(map[globalKeyFeasibilityKey]uint32, len(program.Globals)),
	}
	for index, global := range program.Globals {
		packageName := globalKeyFeasibilitySymbol(program, global.Package)
		name := globalKeyFeasibilitySymbol(program, global.Name)
		model.legacy[packageName+"\x00"+name] = uint32(index)
		model.comparable[globalKeyFeasibilityKey{packageName: packageName, name: name}] = uint32(index)
		model.globalSet[index] = true
	}
	return model
}

func (model *globalKeyFeasibilityModel) lookupLegacy(packageName, name string) globalKeyFeasibilityOutcome {
	if index, ok := model.legacy[packageName+"\x00"+name]; ok && model.globalSet[index] {
		return globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityIndexed, index: index}
	}
	return model.fallback(name)
}

func (model *globalKeyFeasibilityModel) lookupComparable(packageName, name string) globalKeyFeasibilityOutcome {
	key := globalKeyFeasibilityKey{packageName: packageName, name: name}
	if index, ok := model.comparable[key]; ok && model.globalSet[index] {
		return globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityIndexed, index: index}
	}
	return model.fallback(name)
}

func (model *globalKeyFeasibilityModel) fallback(name string) globalKeyFeasibilityOutcome {
	found := semanticabi.NoIndex
	for index, global := range model.program.Globals {
		if globalKeyFeasibilitySymbol(model.program, global.Name) != name || !model.globalSet[index] {
			continue
		}
		if found != semanticabi.NoIndex {
			return globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityAmbiguous}
		}
		found = uint32(index)
	}
	if found != semanticabi.NoIndex {
		return globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityScanned, index: found}
	}
	return globalKeyFeasibilityOutcome{kind: globalKeyFeasibilityTypeRef, name: name}
}

func verifyGlobalKeyFeasibilityProgramKeys(t *testing.T, model *globalKeyFeasibilityModel) {
	t.Helper()
	for _, global := range model.program.Globals {
		packageName := globalKeyFeasibilitySymbol(model.program, global.Package)
		name := globalKeyFeasibilitySymbol(model.program, global.Name)
		legacy := model.lookupLegacy(packageName, name)
		comparable := model.lookupComparable(packageName, name)
		if comparable != legacy {
			t.Fatalf("program key lookup(%q,%q)=%#v, want %#v", packageName, name, comparable, legacy)
		}
	}
}

func verifyGlobalKeyFeasibilityCases(
	t *testing.T,
	model *globalKeyFeasibilityModel,
	cases []struct {
		packageName string
		name        string
		want        globalKeyFeasibilityOutcome
	},
) {
	t.Helper()
	for _, test := range cases {
		if got := model.lookupLegacy(test.packageName, test.name); got != test.want {
			t.Errorf("legacy lookup(%q,%q)=%#v, want %#v", test.packageName, test.name, got, test.want)
		}
		if got := model.lookupComparable(test.packageName, test.name); got != test.want {
			t.Errorf("comparable lookup(%q,%q)=%#v, want %#v", test.packageName, test.name, got, test.want)
		}
	}
}

func measureGlobalKeyFeasibility(
	lookup func(string, string) globalKeyFeasibilityOutcome,
	queries []globalKeyFeasibilityQuery,
) float64 {
	samples := make([]float64, 7)
	var attempts uint64
	for _, query := range queries {
		attempts += query.count
	}
	for sample := range samples {
		started := time.Now()
		for _, query := range queries {
			for range query.count {
				globalKeyFeasibilitySink = lookup(query.packageName, query.name)
			}
		}
		samples[sample] = float64(time.Since(started).Nanoseconds()) / float64(attempts)
	}
	sort.Float64s(samples)
	return samples[len(samples)/2]
}

func globalKeyFeasibilitySymbol(program *semanticabi.ProgramImage, index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(program.Strings) {
		return ""
	}
	return program.Strings[index]
}

func adversarialGlobalKeyFeasibilityProgram() *semanticabi.ProgramImage {
	strings := []string{"pkg.a", "pkg.b", "x", "duplicate", "y"}
	return &semanticabi.ProgramImage{
		Strings: strings,
		Globals: []semanticabi.ProgramGlobal{
			{Package: 0, Name: 2},
			{Package: 1, Name: 2},
			{Package: 0, Name: 3},
			{Package: 0, Name: 3},
			{Package: 1, Name: 4},
		},
	}
}

func globalKeyFeasibilityApplications() []globalKeyFeasibilityApplication {
	aliases := []globalKeyFeasibilityQuery{
		{packageName: "able.collections.array", name: "KernelArray", count: 1},
		{packageName: "able.core.interfaces", name: "KernelEq", count: 1},
		{packageName: "able.core.interfaces", name: "KernelEqual", count: 1},
		{packageName: "able.core.interfaces", name: "KernelGreater", count: 1},
		{packageName: "able.core.interfaces", name: "KernelLess", count: 1},
		{packageName: "able.core.interfaces", name: "KernelOrdering", count: 1},
	}
	application := func(
		name string,
		attempts uint64,
		digest string,
		queries ...globalKeyFeasibilityQuery,
	) globalKeyFeasibilityApplication {
		all := append([]globalKeyFeasibilityQuery(nil), aliases...)
		all = append(all, queries...)
		return globalKeyFeasibilityApplication{name: name, attempts: attempts, digest: digest, queries: all}
	}
	return []globalKeyFeasibilityApplication{
		application("concurrent_audio_voices", 163_850, "1185f3f9",
			globalKeyFeasibilityQuery{packageName: "concurrent_audio_voices.concurrent_audio_voices", name: "CHECKSUM_MODULUS", count: 131_074},
			globalKeyFeasibilityQuery{packageName: "concurrent_audio_voices.concurrent_audio_voices", name: "DEFAULT_SAMPLES", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_audio_voices.concurrent_audio_voices", name: "LANE_COUNT", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_audio_voices.concurrent_audio_voices", name: "PHASE_MODULUS", count: 32_768},
		),
		application("concurrent_packet_codecs", 116_755, "c1c2a73f",
			globalKeyFeasibilityQuery{packageName: "concurrent_packet_codecs.concurrent_packet_codecs", name: "CHECKSUM_MODULUS", count: 98_306},
			globalKeyFeasibilityQuery{packageName: "concurrent_packet_codecs.concurrent_packet_codecs", name: "DEFAULT_FIELDS", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_packet_codecs.concurrent_packet_codecs", name: "LANE_COUNT", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_packet_codecs.concurrent_packet_codecs", name: "VALUE_MODULUS", count: 18_441},
		),
		application("concurrent_scene_tiles", 49_163, "ebe3a801",
			globalKeyFeasibilityQuery{packageName: "concurrent_scene_tiles.concurrent_scene_tiles", name: "DEFAULT_HEIGHT", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_scene_tiles.concurrent_scene_tiles", name: "DEFAULT_WIDTH", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_scene_tiles.concurrent_scene_tiles", name: "LANE_COUNT", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_scene_tiles.concurrent_scene_tiles", name: "MODULUS", count: 49_154},
		),
		application("concurrent_state_machines", 32_786, "11bb4542",
			globalKeyFeasibilityQuery{packageName: "concurrent_state_machines.concurrent_state_machines", name: "DEFAULT_STEPS", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_state_machines.concurrent_state_machines", name: "MACHINE_COUNT", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_state_machines.concurrent_state_machines", name: "MODULUS", count: 32_778},
		),
		application("concurrent_stateful_pipeline", 90_120, "59396506",
			globalKeyFeasibilityQuery{packageName: "concurrent_stateful_pipeline.concurrent_stateful_pipeline", name: "DEFAULT_ITEMS", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_stateful_pipeline.concurrent_stateful_pipeline", name: "LANE_COUNT", count: 4_097},
			globalKeyFeasibilityQuery{packageName: "concurrent_stateful_pipeline.concurrent_stateful_pipeline", name: "MODULUS", count: 86_016},
		),
		application("concurrent_tree_folds", 49_304, "dd86c142",
			globalKeyFeasibilityQuery{packageName: "concurrent_tree_folds.concurrent_tree_folds", name: "DEFAULT_LEVELS", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_tree_folds.concurrent_tree_folds", name: "LANE_COUNT", count: 1},
			globalKeyFeasibilityQuery{packageName: "concurrent_tree_folds.concurrent_tree_folds", name: "MODULUS", count: 49_296},
		),
	}
}
