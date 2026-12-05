package semanticruntime

import (
	"sort"
	"strings"
	"testing"
	"time"

	"able/interpreter-go/internal/semanticabi"
)

type lateMemberFeasibilityStatus uint8

const (
	lateMemberFeasibilityMissing lateMemberFeasibilityStatus = iota
	lateMemberFeasibilityFound
	lateMemberFeasibilityAmbiguous
)

type lateMemberFeasibilityQuery struct {
	owner string
	name  string
}

type lateMemberFeasibilityResolution struct {
	function  uint32
	ambiguous bool
}

type lateMemberFeasibilityIndex map[lateMemberFeasibilityQuery]lateMemberFeasibilityResolution

type lateMemberFeasibilityApplication struct {
	name  string
	live  []lateMemberFeasibilityLiveQuery
	total int
}

type lateMemberFeasibilityLiveQuery struct {
	owner string
	name  string
	count int
}

var lateMemberFeasibilitySink uint32
var lateMemberFeasibilityStatusSink lateMemberFeasibilityStatus

func TestLateMemberDispatchIndexFeasibility(t *testing.T) {
	material := 0
	for applicationIndex, application := range lateMemberFeasibilityApplications() {
		program := loadStringBridgeAdmissionProgram(t, application.name, uint64(14_200+applicationIndex))
		executor := &Executor{program: program}
		index := newLateMemberFeasibilityIndex(executor)
		queries := lateMemberFeasibilityQueries(executor, index, application.live)
		verifyLateMemberFeasibilityParity(t, executor, index, queries)
		executor.indexLateMemberProgram()
		verifyLateMemberProductionParity(t, executor, index, queries)
		verifyLateMemberLiveInventory(t, executor, index, application)

		indexedAllocs := testing.AllocsPerRun(100, func() {
			runLateMemberFeasibilityQueries(index.lookup, queries, 1)
		}) / float64(len(queries))
		if indexedAllocs != 0 {
			t.Fatalf("%s indexed allocations/query=%f, want 0", application.name, indexedAllocs)
		}
		scanMean, scanSamples := measureLateMemberFeasibility(executor.scanLateMemberFeasibility, application.live)
		indexMean, indexSamples := measureLateMemberFeasibility(index.lookup, application.live)
		ratio := indexMean / scanMean
		if ratio <= 0.25 {
			material++
		}
		t.Logf(
			"application=%s live_calls=%d parity_queries=%d index_keys=%d scan_ns/query=%.2f indexed_ns/query=%.2f indexed_over_scan=%.6f scan_samples=%v indexed_samples=%v indexed_allocs/query=%.0f",
			application.name, application.total, len(queries), len(index),
			scanMean, indexMean, ratio, scanSamples, indexSamples, indexedAllocs,
		)
	}
	if material < 3 {
		t.Fatalf("material applications=%d, need at least 3", material)
	}
}

func newLateMemberFeasibilityIndex(executor *Executor) lateMemberFeasibilityIndex {
	index := make(lateMemberFeasibilityIndex)
	aliasTargets := make(map[string][]string)
	for _, definition := range executor.program.Definitions {
		if definition.Kind != semanticabi.ProgramDefinitionTypeAlias ||
			definition.TargetType == semanticabi.NoIndex {
			continue
		}
		alias := baseTypeName(executor.symbol(definition.Name))
		target := baseTypeName(executor.symbol(executor.program.Types[definition.TargetType].Name))
		aliasTargets[alias] = append(aliasTargets[alias], target)
	}
	add := func(owner, name string, function uint32) {
		key := lateMemberFeasibilityQuery{owner: owner, name: name}
		current, exists := index[key]
		if !exists {
			index[key] = lateMemberFeasibilityResolution{function: function}
			return
		}
		if current.function != function {
			current.ambiguous = true
			index[key] = current
		}
	}
	for functionIndex, function := range executor.program.Functions {
		qualified := executor.symbol(function.QualifiedName)
		for dot := strings.IndexByte(qualified, '.'); dot >= 0; {
			owner := baseTypeName(qualified[:dot])
			name := qualified[dot+1:]
			add(owner, name, uint32(functionIndex))
			for _, target := range aliasTargets[owner] {
				add(target, name, uint32(functionIndex))
			}
			next := strings.IndexByte(qualified[dot+1:], '.')
			if next < 0 {
				break
			}
			dot += next + 1
		}
	}
	return index
}

func (index lateMemberFeasibilityIndex) lookup(owner, name string) (uint32, lateMemberFeasibilityStatus) {
	resolution, exists := index[lateMemberFeasibilityQuery{owner: owner, name: name}]
	if !exists {
		return semanticabi.NoIndex, lateMemberFeasibilityMissing
	}
	if resolution.ambiguous {
		return 0, lateMemberFeasibilityAmbiguous
	}
	return resolution.function, lateMemberFeasibilityFound
}

func (executor *Executor) scanLateMemberFeasibility(owner, name string) (uint32, lateMemberFeasibilityStatus) {
	owners := map[string]bool{owner: true}
	for _, definition := range executor.program.Definitions {
		if definition.Kind != semanticabi.ProgramDefinitionTypeAlias ||
			definition.TargetType == semanticabi.NoIndex {
			continue
		}
		target := baseTypeName(executor.symbol(executor.program.Types[definition.TargetType].Name))
		if target == owner {
			owners[baseTypeName(executor.symbol(definition.Name))] = true
		}
	}
	found := uint32(semanticabi.NoIndex)
	for functionIndex, function := range executor.program.Functions {
		qualified := executor.symbol(function.QualifiedName)
		if !owners[baseTypeName(strings.TrimSuffix(qualified, "."+name))] ||
			!strings.HasSuffix(qualified, "."+name) {
			continue
		}
		if found != semanticabi.NoIndex && found != uint32(functionIndex) {
			return 0, lateMemberFeasibilityAmbiguous
		}
		found = uint32(functionIndex)
	}
	if found == semanticabi.NoIndex {
		return semanticabi.NoIndex, lateMemberFeasibilityMissing
	}
	return found, lateMemberFeasibilityFound
}

func lateMemberFeasibilityQueries(
	executor *Executor,
	index lateMemberFeasibilityIndex,
	live []lateMemberFeasibilityLiveQuery,
) []lateMemberFeasibilityQuery {
	unique := make(map[lateMemberFeasibilityQuery]bool, len(index)*2)
	owners := make(map[string]bool)
	names := make(map[string]bool)
	add := func(owner, name string) {
		query := lateMemberFeasibilityQuery{owner: owner, name: name}
		unique[query] = true
		owners[owner] = true
		names[name] = true
	}
	for query := range index {
		add(query.owner, query.name)
	}
	for _, query := range live {
		add(query.owner, query.name)
	}
	for _, owner := range []string{"", "dynamic", "Missing", "Array", "String"} {
		add(owner, "__missing_late_member__")
	}
	for owner := range owners {
		add(owner, "__missing_late_member__")
	}
	for name := range names {
		add("__MissingLateOwner__", name)
	}
	queries := make([]lateMemberFeasibilityQuery, 0, len(unique))
	for query := range unique {
		queries = append(queries, query)
	}
	sort.Slice(queries, func(i, j int) bool {
		if queries[i].owner == queries[j].owner {
			return queries[i].name < queries[j].name
		}
		return queries[i].owner < queries[j].owner
	})
	return queries
}

func verifyLateMemberFeasibilityParity(
	t *testing.T,
	executor *Executor,
	index lateMemberFeasibilityIndex,
	queries []lateMemberFeasibilityQuery,
) {
	t.Helper()
	for _, query := range queries {
		gotFunction, gotStatus := index.lookup(query.owner, query.name)
		wantFunction, wantStatus := executor.scanLateMemberFeasibility(query.owner, query.name)
		if gotFunction != wantFunction || gotStatus != wantStatus {
			t.Fatalf("lookup(%q,%q)=(%d,%d), want (%d,%d)",
				query.owner, query.name, gotFunction, gotStatus, wantFunction, wantStatus)
		}
	}
}

func verifyLateMemberLiveInventory(
	t *testing.T,
	executor *Executor,
	index lateMemberFeasibilityIndex,
	application lateMemberFeasibilityApplication,
) {
	t.Helper()
	for _, query := range application.live {
		function, status := index.lookup(query.owner, query.name)
		if status != lateMemberFeasibilityFound || function == semanticabi.NoIndex {
			t.Fatalf("%s live lookup(%q,%q)=(%d,%d), want unique function",
				application.name, query.owner, query.name, function, status)
		}
	}
	executor.indexNominalProgram()
	if _, found := executor.staticNominalMember("Array", "get"); found {
		t.Fatalf("%s existing static nominal index unexpectedly resolves Array.get", application.name)
	}
}

func verifyLateMemberProductionParity(
	t *testing.T,
	executor *Executor,
	index lateMemberFeasibilityIndex,
	queries []lateMemberFeasibilityQuery,
) {
	t.Helper()
	for _, query := range queries {
		gotFunction, gotOK, gotAmbiguous := executor.lateMemberFunction(query.owner, query.name)
		wantFunction, wantStatus := index.lookup(query.owner, query.name)
		wantOK := wantStatus == lateMemberFeasibilityFound
		wantAmbiguous := wantStatus == lateMemberFeasibilityAmbiguous
		if gotFunction != wantFunction || gotOK != wantOK || gotAmbiguous != wantAmbiguous {
			t.Fatalf("production lookup(%q,%q)=(%d,%t,%t), want (%d,%t,%t)",
				query.owner, query.name, gotFunction, gotOK, gotAmbiguous,
				wantFunction, wantOK, wantAmbiguous)
		}
	}
	allocations := testing.AllocsPerRun(100, func() {
		for _, query := range queries {
			function, found, ambiguous := executor.lateMemberFunction(query.owner, query.name)
			lateMemberFeasibilitySink = function
			if found {
				lateMemberFeasibilityStatusSink = lateMemberFeasibilityFound
			} else if ambiguous {
				lateMemberFeasibilityStatusSink = lateMemberFeasibilityAmbiguous
			} else {
				lateMemberFeasibilityStatusSink = lateMemberFeasibilityMissing
			}
		}
	}) / float64(len(queries))
	if allocations != 0 {
		t.Fatalf("production indexed allocations/query=%f, want 0", allocations)
	}
}

func measureLateMemberFeasibility(
	lookup func(string, string) (uint32, lateMemberFeasibilityStatus),
	live []lateMemberFeasibilityLiveQuery,
) (float64, []float64) {
	queries := scaledLateMemberFeasibilityQueries(live)
	rounds := 1
	for {
		started := time.Now()
		runLateMemberFeasibilityQueries(lookup, queries, rounds)
		if time.Since(started) >= 20*time.Millisecond || rounds >= 1<<16 {
			break
		}
		rounds *= 2
	}
	samples := make([]float64, 7)
	for sample := range samples {
		started := time.Now()
		runLateMemberFeasibilityQueries(lookup, queries, rounds)
		samples[sample] = float64(time.Since(started).Nanoseconds()) /
			float64(rounds*len(queries))
	}
	sorted := append([]float64(nil), samples...)
	sort.Float64s(sorted)
	return sorted[len(sorted)/2], samples
}

func scaledLateMemberFeasibilityQueries(live []lateMemberFeasibilityLiveQuery) []lateMemberFeasibilityQuery {
	const target = 20_000
	total := 0
	for _, query := range live {
		total += query.count
	}
	queries := make([]lateMemberFeasibilityQuery, 0, target+len(live))
	for _, query := range live {
		count := query.count * target / total
		if count == 0 {
			count = 1
		}
		for index := 0; index < count; index++ {
			queries = append(queries, lateMemberFeasibilityQuery{owner: query.owner, name: query.name})
		}
	}
	return queries
}

func runLateMemberFeasibilityQueries(
	lookup func(string, string) (uint32, lateMemberFeasibilityStatus),
	queries []lateMemberFeasibilityQuery,
	rounds int,
) {
	var function uint32
	var status lateMemberFeasibilityStatus
	for round := 0; round < rounds; round++ {
		for _, query := range queries {
			function, status = lookup(query.owner, query.name)
		}
	}
	lateMemberFeasibilitySink = function
	lateMemberFeasibilityStatusSink = status
}

func lateMemberFeasibilityApplications() []lateMemberFeasibilityApplication {
	return []lateMemberFeasibilityApplication{
		{name: "channel_rollup", total: 777_703, live: []lateMemberFeasibilityLiveQuery{
			{owner: "Array", name: "get", count: 777_702},
			{owner: "Array", name: "len", count: 1},
		}},
		{name: "concurrent_document_pipeline", total: 958_563, live: []lateMemberFeasibilityLiveQuery{
			{owner: "Array", name: "get", count: 956_481},
			{owner: "Array", name: "len", count: 1_058},
			{owner: "DocumentScore", name: "checksum", count: 1_024},
		}},
		{name: "concurrent_stencil_reduction", total: 2_374, live: []lateMemberFeasibilityLiveQuery{
			{owner: "Array", name: "get", count: 1},
			{owner: "Array", name: "len", count: 180},
			{owner: "Array", name: "read_slot", count: 145},
			{owner: "WindowScore", name: "checksum", count: 2_048},
		}},
		{name: "concurrent_signal_dispatch", total: 2_378, live: []lateMemberFeasibilityLiveQuery{
			{owner: "Array", name: "get", count: 1},
			{owner: "Array", name: "len", count: 182},
			{owner: "Array", name: "read_slot", count: 147},
			{owner: "SignalScore", name: "checksum", count: 2_048},
		}},
		{name: "concurrent_transform_chain", total: 2_374, live: []lateMemberFeasibilityLiveQuery{
			{owner: "Array", name: "get", count: 1},
			{owner: "Array", name: "len", count: 180},
			{owner: "Array", name: "read_slot", count: 145},
			{owner: "TransformScore", name: "checksum", count: 2_048},
		}},
		{name: "concurrent_policy_callbacks", total: 30_740, live: []lateMemberFeasibilityLiveQuery{
			{owner: "Array", name: "get", count: 24_045},
			{owner: "Array", name: "len", count: 309},
			{owner: "Array", name: "read_slot", count: 242},
			{owner: "PolicyScore", name: "checksum", count: 2_048},
			{owner: "String", name: "len_bytes", count: 4_096},
		}},
		{name: "sensor_calibration", total: 1_061_122, live: []lateMemberFeasibilityLiveQuery{
			{owner: "Array", name: "get", count: 847_361},
			{owner: "Array", name: "len", count: 128_001},
			{owner: "Array", name: "read_slot", count: 71_680},
			{owner: "String", name: "len_bytes", count: 14_080},
		}},
	}
}
