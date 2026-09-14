package semanticruntime

import (
	goruntime "runtime"
	"testing"
	"time"

	"able/interpreter-go/internal/semanticabi"
)

func TestNominalProgramIndexPreservesScanSemantics(t *testing.T) {
	program := adversarialStaticNominalFeasibilityProgram()
	executor := &Executor{program: program}
	owners := []string{
		"A", "B", "C", "D", "E", "F", "pkg.A<u8>", "dynamic", "", "Missing",
	}
	names := []string{"same", "conflict", "missing", ""}
	type result struct {
		owner    string
		name     string
		normal   string
		function uint32
		found    bool
	}
	want := make([]result, 0, len(owners)*len(names))
	for _, owner := range owners {
		for _, name := range names {
			function, found := executor.staticNominalMember(owner, name)
			want = append(want, result{
				owner: owner, name: name,
				normal:   executor.normalizeProgramOwner(owner),
				function: function, found: found,
			})
		}
	}

	executor.indexNominalProgram()
	if len(executor.nominalOwners) != 5 {
		t.Fatalf("normalized alias heads=%d, want 5", len(executor.nominalOwners))
	}
	if len(executor.nominalMembers) != 2 {
		t.Fatalf("nominal member keys=%d, want 2", len(executor.nominalMembers))
	}
	for _, row := range want {
		if got := executor.normalizeProgramOwner(row.owner); got != row.normal {
			t.Errorf("normalize(%q)=%q, want %q", row.owner, got, row.normal)
		}
		function, found := executor.staticNominalMember(row.owner, row.name)
		if function != row.function || found != row.found {
			t.Errorf("lookup(%q,%q)=(%d,%t), want (%d,%t)",
				row.owner, row.name, function, found, row.function, row.found)
		}
	}
	if got := testing.AllocsPerRun(1000, func() {
		function, found := executor.staticNominalMember("pkg.A<u8>", "same")
		staticNominalFeasibilitySink = function
		staticNominalFeasibilityFound = found
	}); got != 0 {
		t.Fatalf("indexed allocations=%f, want 0", got)
	}
}

func TestNominalProgramIndexConstructionCost(t *testing.T) {
	applications := []string{
		"concurrent_audio_voices",
		"concurrent_packet_codecs",
		"concurrent_scene_tiles",
		"concurrent_state_machines",
		"concurrent_stateful_pipeline",
		"concurrent_tree_folds",
	}
	for applicationIndex, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(13_400+applicationIndex))
		executor := &Executor{program: program}
		allocations := testing.AllocsPerRun(10, executor.indexNominalProgram)
		goruntime.GC()
		var before, after goruntime.MemStats
		goruntime.ReadMemStats(&before)
		for range 1000 {
			executor.indexNominalProgram()
		}
		goruntime.ReadMemStats(&after)
		bytesPerConstruction := (after.TotalAlloc - before.TotalAlloc) / 1000
		started := time.Now()
		for range 20 {
			executor.indexNominalProgram()
		}
		mean := time.Since(started) / 20
		if executor.nominalOwners == nil || executor.nominalMembers == nil {
			t.Fatalf("%s nominal index was not constructed", application)
		}
		t.Logf(
			"application=%s construction_mean_ns=%d bytes=%d allocations=%.0f alias_heads=%d member_keys=%d",
			application, mean.Nanoseconds(), bytesPerConstruction, allocations,
			len(executor.nominalOwners), len(executor.nominalMembers),
		)
	}
}

func TestNominalProgramIndexDistinctMissAndAmbiguityResults(t *testing.T) {
	executor := &Executor{program: adversarialStaticNominalFeasibilityProgram()}
	executor.indexNominalProgram()
	if function, found := executor.staticNominalMember("C", "missing"); function != semanticabi.NoIndex || found {
		t.Fatalf("missing=(%d,%t), want (%d,false)", function, found, semanticabi.NoIndex)
	}
	if function, found := executor.staticNominalMember("C", "conflict"); function != 0 || found {
		t.Fatalf("ambiguous=(%d,%t), want (0,false)", function, found)
	}
	if function, found := executor.staticNominalMember("dynamic", "same"); function != 0 || found {
		t.Fatalf("invalid=(%d,%t), want (0,false)", function, found)
	}
}
