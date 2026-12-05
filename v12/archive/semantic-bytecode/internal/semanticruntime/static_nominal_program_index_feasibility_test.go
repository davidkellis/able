package semanticruntime

import (
	"sort"
	"testing"
	"time"

	"able/interpreter-go/internal/semanticabi"
)

type staticNominalFeasibilityKey struct {
	owner string
	name  string
}

type staticNominalFeasibilityMember struct {
	function  uint32
	ambiguous bool
}

type staticNominalFeasibilityIndex struct {
	normalized map[string]string
	members    map[staticNominalFeasibilityKey]staticNominalFeasibilityMember
}

type staticNominalFeasibilityQuery struct {
	owner string
	name  string
}

type staticNominalFeasibilityInventory struct {
	queries      []staticNominalFeasibilityQuery
	imageSites   int
	imageQueries int
	aliasHeads   int
	aliasEdges   int
	memberRows   int
	memberKeys   int
	ambiguities  int
}

var staticNominalFeasibilitySink uint32
var staticNominalFeasibilityFound bool

func newStaticNominalFeasibilityIndex(executor *Executor) *staticNominalFeasibilityIndex {
	index := &staticNominalFeasibilityIndex{
		normalized: make(map[string]string),
		members:    make(map[staticNominalFeasibilityKey]staticNominalFeasibilityMember),
	}
	for _, definition := range executor.program.Definitions {
		if definition.Kind != semanticabi.ProgramDefinitionTypeAlias ||
			definition.TargetType == semanticabi.NoIndex {
			continue
		}
		name := baseTypeName(executor.symbol(definition.Name))
		if name != "" {
			index.normalized[name] = executor.normalizeProgramOwner(name)
		}
	}
	for _, definition := range executor.program.Definitions {
		if definition.TargetType == semanticabi.NoIndex {
			continue
		}
		owner := index.normalize(executor.symbol(
			executor.program.Types[definition.TargetType].Name,
		))
		for offset := uint32(0); offset < definition.MemberCount; offset++ {
			member := executor.program.DefinitionMembers[definition.MemberStart+offset]
			if member.Kind != semanticabi.ProgramDefinitionMemberMethod ||
				member.Function == semanticabi.NoIndex {
				continue
			}
			key := staticNominalFeasibilityKey{
				owner: owner,
				name:  executor.symbol(member.Name),
			}
			current, exists := index.members[key]
			if !exists {
				index.members[key] = staticNominalFeasibilityMember{function: member.Function}
				continue
			}
			if current.function != member.Function {
				current.ambiguous = true
				index.members[key] = current
			}
		}
	}
	return index
}

func (index *staticNominalFeasibilityIndex) normalize(name string) string {
	name = baseTypeName(name)
	if normalized, ok := index.normalized[name]; ok {
		return normalized
	}
	return name
}

func (index *staticNominalFeasibilityIndex) lookup(owner, name string) (uint32, bool) {
	owner = index.normalize(owner)
	if owner == "" || owner == "dynamic" || name == "" {
		return 0, false
	}
	member, ok := index.members[staticNominalFeasibilityKey{owner: owner, name: name}]
	if !ok {
		return semanticabi.NoIndex, false
	}
	if member.ambiguous {
		return 0, false
	}
	return member.function, true
}

func TestStaticNominalProgramIndexFeasibility(t *testing.T) {
	applications := []string{
		"concurrent_audio_voices",
		"concurrent_packet_codecs",
		"concurrent_scene_tiles",
		"concurrent_state_machines",
		"concurrent_stateful_pipeline",
		"concurrent_tree_folds",
	}
	material := 0
	for applicationIndex, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(13_200+applicationIndex))
		executor := &Executor{program: program}
		index := newStaticNominalFeasibilityIndex(executor)
		inventory := collectStaticNominalFeasibilityInventory(t, executor, index)
		verifyStaticNominalFeasibilityParity(t, executor, index, inventory.queries)
		indexedExecutor := &Executor{program: program}
		indexedExecutor.indexNominalProgram()
		verifyStaticNominalProductionParity(t, executor, indexedExecutor, inventory.queries)

		indexedAllocs := testing.AllocsPerRun(100, func() {
			runStaticNominalFeasibilityQueries(index.lookup, inventory.queries, 1)
		}) / float64(len(inventory.queries))
		if indexedAllocs != 0 {
			t.Fatalf("%s indexed allocations/query=%f, want 0", application, indexedAllocs)
		}
		scanMean, scanSamples := measureStaticNominalFeasibility(
			executor.staticNominalMember, inventory.queries,
		)
		indexMean, indexSamples := measureStaticNominalFeasibility(
			index.lookup, inventory.queries,
		)
		ratio := indexMean / scanMean
		if ratio <= 0.75 {
			material++
		}
		t.Logf(
			"application=%s image_sites=%d image_queries=%d parity_queries=%d alias_heads=%d alias_edges=%d member_rows=%d member_keys=%d ambiguities=%d scan_ns/query=%.2f indexed_ns/query=%.2f indexed_over_scan=%.6f scan_samples=%v indexed_samples=%v indexed_allocs/query=%.0f",
			application, inventory.imageSites, inventory.imageQueries,
			len(inventory.queries), inventory.aliasHeads,
			inventory.aliasEdges, inventory.memberRows, inventory.memberKeys,
			inventory.ambiguities, scanMean, indexMean, ratio,
			scanSamples, indexSamples, indexedAllocs,
		)
	}
	if material < 3 {
		t.Fatalf("material applications=%d, need at least 3", material)
	}
}

func verifyStaticNominalProductionParity(
	t *testing.T,
	scanning,
	indexed *Executor,
	queries []staticNominalFeasibilityQuery,
) {
	t.Helper()
	for _, query := range queries {
		if got, want := indexed.normalizeProgramOwner(query.owner),
			scanning.normalizeProgramOwner(query.owner); got != want {
			t.Fatalf("production normalize(%q)=%q, want %q", query.owner, got, want)
		}
		gotFunction, gotOK := indexed.staticNominalMember(query.owner, query.name)
		wantFunction, wantOK := scanning.staticNominalMember(query.owner, query.name)
		if gotFunction != wantFunction || gotOK != wantOK {
			t.Fatalf("production lookup(%q,%q)=(%d,%t), want (%d,%t)",
				query.owner, query.name, gotFunction, gotOK, wantFunction, wantOK)
		}
	}
}

func TestStaticNominalProgramIndexAdversarialParity(t *testing.T) {
	program := adversarialStaticNominalFeasibilityProgram()
	executor := &Executor{program: program}
	index := newStaticNominalFeasibilityIndex(executor)
	owners := []string{"A", "B", "C", "D", "E", "F", "pkg.A<u8>", "dynamic", "", "Missing"}
	names := []string{"same", "conflict", "missing", ""}
	for _, owner := range owners {
		if got, want := index.normalize(owner), executor.normalizeProgramOwner(owner); got != want {
			t.Errorf("normalize(%q)=%q, want %q", owner, got, want)
		}
		for _, name := range names {
			gotFunction, gotOK := index.lookup(owner, name)
			wantFunction, wantOK := executor.staticNominalMember(owner, name)
			if gotFunction != wantFunction || gotOK != wantOK {
				t.Errorf("lookup(%q,%q)=(%d,%t), want (%d,%t)",
					owner, name, gotFunction, gotOK, wantFunction, wantOK)
			}
		}
	}
	if index.normalize("A") != "C" || index.normalize("D") != "D" ||
		index.normalize("E") != "E" || index.normalize("F") != "F" {
		t.Fatalf("alias normalization did not preserve chain/ambiguity/cycle: %#v", index.normalized)
	}
}

func collectStaticNominalFeasibilityInventory(
	t *testing.T,
	executor *Executor,
	index *staticNominalFeasibilityIndex,
) staticNominalFeasibilityInventory {
	t.Helper()
	unique := make(map[staticNominalFeasibilityKey]bool)
	imageUnique := make(map[staticNominalFeasibilityKey]bool)
	inventory := staticNominalFeasibilityInventory{}
	add := func(owner, name string) (staticNominalFeasibilityKey, bool) {
		owner = baseTypeName(owner)
		if owner == "" || owner == "dynamic" || name == "" {
			return staticNominalFeasibilityKey{}, false
		}
		key := staticNominalFeasibilityKey{owner: owner, name: name}
		unique[key] = true
		return key, true
	}
	addImage := func(owner, name string) {
		if key, ok := add(owner, name); ok {
			inventory.imageSites++
			imageUnique[key] = true
		}
	}
	for function, reachable := range staticAssociationFunctionClosure(executor.program) {
		if !reachable || len(executor.program.Functions[function].Code) == 0 {
			continue
		}
		collectStaticNominalImageQueries(t, executor.program.Functions[function].Code, addImage)
	}
	for _, initializer := range executor.program.Initializers {
		if len(initializer.Code) != 0 {
			collectStaticNominalImageQueries(t, initializer.Code, addImage)
		}
	}
	for _, definition := range executor.program.Definitions {
		if definition.Kind == semanticabi.ProgramDefinitionTypeAlias &&
			definition.TargetType != semanticabi.NoIndex {
			inventory.aliasEdges++
		}
	}
	inventory.aliasHeads = len(index.normalized)
	inventory.imageQueries = len(imageUnique)
	inventory.memberKeys = len(index.members)
	for _, member := range index.members {
		if member.ambiguous {
			inventory.ambiguities++
		}
	}
	for _, definition := range executor.program.Definitions {
		for offset := uint32(0); offset < definition.MemberCount; offset++ {
			member := executor.program.DefinitionMembers[definition.MemberStart+offset]
			if member.Kind == semanticabi.ProgramDefinitionMemberMethod &&
				member.Function != semanticabi.NoIndex {
				inventory.memberRows++
				owner := ""
				if definition.TargetType != semanticabi.NoIndex {
					owner = executor.symbol(executor.program.Types[definition.TargetType].Name)
				}
				add(owner, executor.symbol(member.Name))
			}
		}
	}
	keys := make([]staticNominalFeasibilityKey, 0, len(unique))
	for key := range unique {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].owner == keys[j].owner {
			return keys[i].name < keys[j].name
		}
		return keys[i].owner < keys[j].owner
	})
	for _, key := range keys {
		inventory.queries = append(inventory.queries, staticNominalFeasibilityQuery{
			owner: key.owner, name: key.name,
		})
	}
	if len(inventory.queries) == 0 {
		t.Fatal("empty static nominal query inventory")
	}
	return inventory
}

func collectStaticNominalImageQueries(
	t *testing.T,
	encoded []byte,
	add func(string, string),
) {
	t.Helper()
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if len(image.Functions) == 0 {
		t.Fatal("decoded image has no function")
	}
	function := image.Functions[0]
	addTarget := func(targetIndex uint32) {
		if int(targetIndex) >= len(image.CallTargets) {
			return
		}
		target := image.CallTargets[targetIndex]
		if target.Kind == semanticabi.CallTargetMember {
			add(staticAssociationImageType(image, target.OwnerType),
				staticAssociationImageSymbol(image, target.Name))
		}
	}
	for _, instruction := range image.Instructions {
		switch instruction.Opcode {
		case semanticabi.OpBinaryValue:
			if len(instruction.Operands) != 5 {
				continue
			}
			method := binaryProtocolMethod(staticAssociationImageSymbol(image, instruction.Operands[2]))
			register := function.RegisterStart + instruction.Operands[3]
			if method != "" && int(register) < len(image.RegisterTypes) {
				add(staticAssociationImageType(image, image.RegisterTypes[register]), method)
			}
		case semanticabi.OpInvoke, semanticabi.OpIndexValue:
			if len(instruction.Operands) > 1 {
				addTarget(instruction.Operands[1])
			}
		case semanticabi.OpIndexAssign:
			if len(instruction.Operands) > 2 {
				addTarget(instruction.Operands[1])
				addTarget(instruction.Operands[2])
			}
		}
	}
	for _, closure := range image.Closures {
		collectStaticNominalImageQueries(t, closure, add)
	}
	for _, callable := range image.Callables {
		collectStaticNominalImageQueries(t, callable.Code, add)
	}
}

func verifyStaticNominalFeasibilityParity(
	t *testing.T,
	executor *Executor,
	index *staticNominalFeasibilityIndex,
	queries []staticNominalFeasibilityQuery,
) {
	t.Helper()
	for _, query := range queries {
		if got, want := index.normalize(query.owner), executor.normalizeProgramOwner(query.owner); got != want {
			t.Fatalf("normalize(%q)=%q, want %q", query.owner, got, want)
		}
		gotFunction, gotOK := index.lookup(query.owner, query.name)
		wantFunction, wantOK := executor.staticNominalMember(query.owner, query.name)
		if gotFunction != wantFunction || gotOK != wantOK {
			t.Fatalf("lookup(%q,%q)=(%d,%t), want (%d,%t)",
				query.owner, query.name, gotFunction, gotOK, wantFunction, wantOK)
		}
	}
	for alias := range index.normalized {
		if got, want := index.normalize(alias), executor.normalizeProgramOwner(alias); got != want {
			t.Fatalf("normalize alias %q=%q, want %q", alias, got, want)
		}
	}
}

func measureStaticNominalFeasibility(
	lookup func(string, string) (uint32, bool),
	queries []staticNominalFeasibilityQuery,
) (float64, []float64) {
	rounds := 1
	for {
		started := time.Now()
		runStaticNominalFeasibilityQueries(lookup, queries, rounds)
		if time.Since(started) >= 15*time.Millisecond || rounds >= 1<<20 {
			break
		}
		rounds *= 2
	}
	samples := make([]float64, 7)
	for sample := range samples {
		started := time.Now()
		runStaticNominalFeasibilityQueries(lookup, queries, rounds)
		samples[sample] = float64(time.Since(started).Nanoseconds()) /
			float64(rounds*len(queries))
	}
	sorted := append([]float64(nil), samples...)
	sort.Float64s(sorted)
	return sorted[len(sorted)/2], samples
}

func runStaticNominalFeasibilityQueries(
	lookup func(string, string) (uint32, bool),
	queries []staticNominalFeasibilityQuery,
	rounds int,
) {
	var function uint32
	var found bool
	for round := 0; round < rounds; round++ {
		for _, query := range queries {
			function, found = lookup(query.owner, query.name)
		}
	}
	staticNominalFeasibilitySink = function
	staticNominalFeasibilityFound = found
}

func adversarialStaticNominalFeasibilityProgram() *semanticabi.ProgramImage {
	strings := []string{"A", "B", "C", "D", "E", "F", "same", "conflict"}
	definitions := []semanticabi.ProgramDefinition{
		{Kind: semanticabi.ProgramDefinitionTypeAlias, Name: 0, TargetType: 1},
		{Kind: semanticabi.ProgramDefinitionTypeAlias, Name: 1, TargetType: 2},
		{Kind: semanticabi.ProgramDefinitionTypeAlias, Name: 3, TargetType: 4},
		{Kind: semanticabi.ProgramDefinitionTypeAlias, Name: 3, TargetType: 5},
		{Kind: semanticabi.ProgramDefinitionTypeAlias, Name: 4, TargetType: 5},
		{Kind: semanticabi.ProgramDefinitionTypeAlias, Name: 5, TargetType: 4},
		{Kind: semanticabi.ProgramDefinitionMethods, TargetType: 2, MemberStart: 0, MemberCount: 2},
		{Kind: semanticabi.ProgramDefinitionMethods, TargetType: 2, MemberStart: 2, MemberCount: 2},
	}
	members := []semanticabi.ProgramDefinitionMember{
		{Kind: semanticabi.ProgramDefinitionMemberMethod, Name: 6, Function: 1},
		{Kind: semanticabi.ProgramDefinitionMemberMethod, Name: 7, Function: 1},
		{Kind: semanticabi.ProgramDefinitionMemberMethod, Name: 6, Function: 1},
		{Kind: semanticabi.ProgramDefinitionMemberMethod, Name: 7, Function: 2},
	}
	types := make([]semanticabi.TypeRecord, len(strings))
	for index := range types {
		types[index].Name = uint32(index)
	}
	return &semanticabi.ProgramImage{
		Strings: strings, Types: types, Definitions: definitions,
		DefinitionMembers: members, Functions: make([]semanticabi.ProgramFunction, 3),
	}
}
