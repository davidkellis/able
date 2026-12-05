package programcache

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/internal/semanticabi/programlower"
	"able/interpreter-go/internal/semanticruntime"
	"able/interpreter-go/pkg/driver"
)

func TestPrepareMissThenHitPreservesCanonicalProgramAndConstructor(t *testing.T) {
	inputs := loadTestInputs(t, validProgramSource)
	cache, err := Open(filepath.Join(t.TempDir(), "cache"))
	if err != nil {
		t.Fatal(err)
	}
	miss, err := Prepare(cache, inputs)
	if err != nil {
		t.Fatal(err)
	}
	if miss.Status != StatusMiss || !miss.Published {
		t.Fatalf("first prepare = %s published=%v", miss.Status, miss.Published)
	}
	hit, err := Prepare(cache, inputs)
	if err != nil {
		t.Fatal(err)
	}
	if hit.Status != StatusHit || hit.Published {
		t.Fatalf("second prepare = %s published=%v", hit.Status, hit.Published)
	}
	assertSameProgram(t, miss.Program, hit.Program)
	for _, program := range []*semanticabi.ProgramImage{miss.Program, hit.Program} {
		if _, err := semanticruntime.NewInstanceForProgram(program, nil); err != nil {
			t.Fatalf("sole constructor rejected prepared image: %v", err)
		}
	}
	if len(hit.Check.Diagnostics) != 0 {
		t.Fatalf("cache hit synthesized diagnostics: %v", hit.Check.Diagnostics)
	}
	entries, err := os.ReadDir(cache.Root())
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name()[0] == '.' {
			t.Fatalf("staging file remained after publication: %s", entry.Name())
		}
		info, err := entry.Info()
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("cache entry mode = %o, want 600", info.Mode().Perm())
		}
	}
}

func TestPrepareRejectsCorruptRecordAndRepairsIt(t *testing.T) {
	inputs := loadTestInputs(t, validProgramSource)
	cache, err := Open(filepath.Join(t.TempDir(), "cache"))
	if err != nil {
		t.Fatal(err)
	}
	first, err := Prepare(cache, inputs)
	if err != nil {
		t.Fatal(err)
	}
	path := cache.entryPath(first.Key)
	record, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	record[len(record)-1] ^= 0xff
	if err := os.WriteFile(path, record, 0o600); err != nil {
		t.Fatal(err)
	}
	repaired, err := Prepare(cache, inputs)
	if err != nil {
		t.Fatal(err)
	}
	if repaired.Status != StatusMissCorrupt || !repaired.Published ||
		!errors.Is(repaired.CacheError, errCorrupt) {
		t.Fatalf("repair = status %s published=%v error=%v", repaired.Status, repaired.Published, repaired.CacheError)
	}
	assertSameProgram(t, first.Program, repaired.Program)
	hit, err := Prepare(cache, inputs)
	if err != nil {
		t.Fatal(err)
	}
	if hit.Status != StatusHit {
		t.Fatalf("post-repair prepare = %s", hit.Status)
	}
}

func TestPrepareSerializesConcurrentSameKeyPublication(t *testing.T) {
	inputs := loadTestInputs(t, validProgramSource)
	cache, err := Open(filepath.Join(t.TempDir(), "cache"))
	if err != nil {
		t.Fatal(err)
	}
	const workers = 12
	results := make(chan Result, workers)
	errs := make(chan error, workers)
	var group sync.WaitGroup
	for index := 0; index < workers; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			result, err := Prepare(cache, inputs)
			results <- result
			errs <- err
		}()
	}
	group.Wait()
	close(results)
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	misses, hits := 0, 0
	var canonical *semanticabi.ProgramImage
	for result := range results {
		switch result.Status {
		case StatusMiss:
			misses++
		case StatusHit:
			hits++
		default:
			t.Fatalf("concurrent status = %s (%v)", result.Status, result.CacheError)
		}
		if canonical == nil {
			canonical = result.Program
		} else {
			assertSameProgram(t, canonical, result.Program)
		}
	}
	if misses != 1 || hits != workers-1 {
		t.Fatalf("concurrent prepares: misses=%d hits=%d", misses, hits)
	}
}

func TestPrepareDoesNotCacheTypecheckDiagnostics(t *testing.T) {
	inputs := loadTestInputs(t, invalidProgramSource)
	cache, err := Open(filepath.Join(t.TempDir(), "cache"))
	if err != nil {
		t.Fatal(err)
	}
	for attempt := 0; attempt < 2; attempt++ {
		result, err := Prepare(cache, inputs)
		if err != nil {
			t.Fatal(err)
		}
		if len(result.Check.Diagnostics) == 0 {
			t.Fatal("invalid program produced no diagnostics")
		}
		if result.Published || result.Status == StatusHit {
			t.Fatalf("diagnostic prepare = %s published=%v", result.Status, result.Published)
		}
	}
	if _, err := os.Stat(cache.Root()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("diagnostic program created cache root: %v", err)
	}
}

func TestPrepareCacheWriteFailurePreservesLoweredSemantics(t *testing.T) {
	inputs := loadTestInputs(t, validProgramSource)
	parent := t.TempDir()
	blocker := filepath.Join(parent, "not-a-directory")
	if err := os.WriteFile(blocker, []byte("block"), 0o600); err != nil {
		t.Fatal(err)
	}
	cache, err := Open(filepath.Join(blocker, "cache"))
	if err != nil {
		t.Fatal(err)
	}
	result, err := Prepare(cache, inputs)
	if err != nil {
		t.Fatal(err)
	}
	if result.Program == nil || result.Status != StatusNotPublished || result.CacheError == nil {
		t.Fatalf("write failure = status %s program=%v error=%v", result.Status, result.Program != nil, result.CacheError)
	}
	if _, err := semanticruntime.NewInstanceForProgram(result.Program, nil); err != nil {
		t.Fatalf("write failure changed prepared semantics: %v", err)
	}
}

func TestCompactRecordIsDeterministicAndRejectsWrongKeyOrTrailingData(t *testing.T) {
	inputs := loadTestInputs(t, validProgramSource)
	key, err := BuildKey(inputs)
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, _, err := programlower.LowerProgramWithCheck(
		inputs.Loaded, inputs.SourceRoot, inputs.ProgramID, inputs.LoweringOptions,
	)
	if err != nil {
		t.Fatal(err)
	}
	coverage.FlowFunctions--
	coverage.PreflightFunctions++
	coverage.FlowRejections = []programlower.FlowRejection{{
		Package: "cache_test", Function: "main", SourcePath: "main.able",
		Category: programlower.FlowRejectionUnsupportedAST,
		Detail:   "unsupported AST node IteratorLiteral",
	}}
	first, err := encodeRecord(key, program, coverage)
	if err != nil {
		t.Fatal(err)
	}
	second, err := encodeRecord(key, program, coverage)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("identical image produced nondeterministic compact records")
	}
	_, decodedCoverage, err := decodeRecord(first, key)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decodedCoverage, coverage) {
		t.Fatalf(
			"coverage evidence changed across record round trip:\nencoded=%#v\ndecoded=%#v",
			coverage,
			decodedCoverage,
		)
	}
	wrong := key
	wrong.Digest[0] ^= 0xff
	if _, _, err := decodeRecord(first, wrong); !errors.Is(err, errCorrupt) {
		t.Fatalf("wrong key error = %v", err)
	}
	if _, _, err := decodeRecord(append(first, 0), key); !errors.Is(err, errCorrupt) {
		t.Fatalf("trailing data error = %v", err)
	}
}

func assertSameProgram(t *testing.T, left, right *semanticabi.ProgramImage) {
	t.Helper()
	leftBytes, err := semanticabi.EncodeProgram(left)
	if err != nil {
		t.Fatal(err)
	}
	rightBytes, err := semanticabi.EncodeProgram(right)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(leftBytes, rightBytes) {
		t.Fatal("prepared programs differ canonically")
	}
}

const validProgramSource = `
fn main() {
  value := 1
}
`

const invalidProgramSource = `
fn invalid() -> i32 {
  "not an integer"
}

fn main() {
  value := 1
}
`

func loadTestInputs(t *testing.T, source string) KeyInputs {
	t.Helper()
	root := t.TempDir()
	entry := filepath.Join(root, "main.able")
	writeTestFile(t, filepath.Join(root, "package.yml"), "name: cache_test\n")
	writeTestFile(t, entry, source)
	searchRoots := []driver.SearchPath{{
		Path:         root,
		Kind:         driver.RootUser,
		StdlibSource: driver.StdlibSourceWorkspace,
	}}
	loader, err := driver.NewLoader(searchRoots)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	loaded, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	return KeyInputs{
		ToolchainIdentity: "test-toolchain",
		EntryPath:         entry,
		Profile:           "run",
		SourceRoot:        root,
		ProgramID:         1,
		SearchRoots:       searchRoots,
		ResolverOverrides: map[string]string{},
		Loaded:            loaded,
		LoweringOptions:   programlower.Options{},
	}
}

func reloadTestInputs(t *testing.T, inputs KeyInputs) KeyInputs {
	t.Helper()
	loader, err := driver.NewLoader(inputs.SearchRoots)
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	loaded, err := loader.Load(inputs.EntryPath)
	if err != nil {
		t.Fatal(err)
	}
	inputs.Loaded = loaded
	return inputs
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
