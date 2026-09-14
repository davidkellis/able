package semanticruntime

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestFilesystemPrefixServicePreservesCanonicalRawLineSemantics(t *testing.T) {
	executor, instance := newFilesystemTestExecutor(t, nil)
	directory := t.TempDir()
	path := filepath.Join(directory, "mixed-lines.bin")
	contents := append([]byte("\r\nalpha\r\r\n"), 0xff)
	contents = append(contents, []byte("omega")...)
	if err := os.WriteFile(path, contents, 0o600); err != nil {
		t.Fatal(err)
	}

	want := append([]byte("\nalpha\n\n"), 0xff)
	want = append(want, []byte("omega\n")...)
	text := callFilesystemPrefix(t, executor, path, 10)
	if got := []byte(mustFilesystemString(t, executor, text)); !bytes.Equal(got, want) {
		t.Fatalf("prefix bytes = %q, want %q", got, want)
	}
	prefix := callFilesystemPrefix(t, executor, path, 2)
	if got := mustFilesystemString(t, executor, prefix); got != "\nalpha\n" {
		t.Fatalf("two-line prefix = %q", got)
	}
	empty := callFilesystemPrefix(t, executor, path, 0)
	if got := mustFilesystemString(t, executor, empty); got != "" {
		t.Fatalf("zero-line prefix = %q", got)
	}

	largePath := filepath.Join(directory, "large-token.bin")
	large := bytes.Repeat([]byte{'x'}, 96*1024)
	largeFile := append(append([]byte(nil), large...), []byte("\r\nend")...)
	if err := os.WriteFile(largePath, largeFile, 0o600); err != nil {
		t.Fatal(err)
	}
	largeText := callFilesystemPrefix(t, executor, largePath, 2)
	wantLarge := append(append([]byte(nil), large...), []byte("\nend\n")...)
	if got := []byte(mustFilesystemString(t, executor, largeText)); !bytes.Equal(got, wantLarge) {
		t.Fatalf("large prefix size = %d, want %d", len(got), len(wantLarge))
	}

	missing := filepath.Join(directory, "missing")
	result := callFilesystemPrefix(t, executor, missing, 0)
	assertFilesystemError(t, executor, result, "NotFound", missing)
	closeFilesystemTestExecutor(t, executor, instance)
}

func TestFilesystemSplitServiceReturnsFreshMutableSemanticGraphs(t *testing.T) {
	executor, instance := newFilesystemTestExecutor(t, nil)
	inputCell, err := executor.newString("alpha\n\xffbeta\n\n")
	if err != nil {
		t.Fatal(err)
	}
	first, err := executor.splitLines([]executionValue{executionCell(inputCell)})
	if err != nil {
		t.Fatal(err)
	}
	second, err := executor.splitLines([]executionValue{executionCell(inputCell)})
	if err != nil {
		t.Fatal(err)
	}
	if first.payload() == second.payload() {
		t.Fatal("repeated split reused Array identity")
	}
	firstValues := filesystemArrayStrings(t, executor, first)
	secondValues := filesystemArrayStrings(t, executor, second)
	want := []string{"alpha", "\xffbeta", ""}
	if fmt.Sprint(firstValues) != fmt.Sprint(want) ||
		fmt.Sprint(secondValues) != fmt.Sprint(want) {
		t.Fatalf("split values = %q / %q, want %q", firstValues, secondValues, want)
	}
	firstArray, err := executor.arrayObject([]executionValue{first}, 1)
	if err != nil {
		t.Fatal(err)
	}
	replacement, err := executor.newString("changed")
	if err != nil {
		t.Fatal(err)
	}
	firstArray.object.Fields[0].Cells[0] = replacement
	if got := filesystemArrayStrings(t, executor, second); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("second split changed through first Array mutation: %q", got)
	}

	emptyCell, err := executor.newString("")
	if err != nil {
		t.Fatal(err)
	}
	empty, err := executor.splitLines([]executionValue{executionCell(emptyCell)})
	if err != nil {
		t.Fatal(err)
	}
	if got := filesystemArrayStrings(t, executor, empty); len(got) != 0 {
		t.Fatalf("empty split = %q", got)
	}

	root, err := instance.Roots().Open(RootPinned)
	if err != nil {
		t.Fatal(err)
	}
	if err := instance.Roots().Replace(root, first.cell); err != nil {
		t.Fatal(err)
	}
	if collection, err := instance.Heap().Collect(); err != nil || collection.Reachable == 0 {
		t.Fatalf("rooted collection = %+v, err=%v", collection, err)
	}
	if err := instance.Roots().Close(root); err != nil {
		t.Fatal(err)
	}
	closeFilesystemTestExecutor(t, executor, instance)
}

func TestFilesystemPrefixServiceMapsCanonicalIOErrorGraph(t *testing.T) {
	current := error(nil)
	executor, instance := newFilesystemTestExecutor(
		t,
		func(string, int32) ([]byte, error) { return nil, current },
	)
	tests := []struct {
		name string
		err  error
		kind string
	}{
		{"permission", os.ErrPermission, "PermissionDenied"},
		{"permission-text", errors.New("permission denied by host"), "PermissionDenied"},
		{"not-found", os.ErrNotExist, "NotFound"},
		{"exists", os.ErrExist, "AlreadyExists"},
		{"invalid", os.ErrInvalid, "InvalidInput"},
		{"closed", os.ErrClosed, "Closed"},
		{"pipe", syscall.EPIPE, "BrokenPipe"},
		{"timeout", filesystemTimeoutError{}, "TimedOut"},
		{"other", errors.New("host detail"), "Other"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			current = test.err
			result := callFilesystemPrefix(t, executor, "requested/path", -1)
			assertFilesystemError(t, executor, result, test.kind, "requested/path")
		})
	}
	closeFilesystemTestExecutor(t, executor, instance)
}

func TestFilesystemEffectsExecuteThroughLiveSemanticApplication(t *testing.T) {
	program := loadStringBridgeAdmissionProgram(t, "channel_rollup", 14_100)
	directory := t.TempDir()
	path := filepath.Join(directory, "words.txt")
	if err := os.WriteFile(
		path,
		[]byte("better\r\nstone\rtree\nable\ninternet"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}
	instance, err := NewInstanceForProgram(
		program,
		FeatureSupport(),
		NewProgramArguments([]string{path}),
	)
	if err != nil {
		t.Fatal(err)
	}
	var output []string
	executor, err := NewExecutor(instance, HostServices{
		Print: func(value string) { output = append(output, value) },
	})
	if err != nil {
		t.Fatal(err)
	}
	stats, err := executor.Execute()
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(output) != fmt.Sprint([]string{"5:2:164"}) {
		t.Fatalf("output = %q", output)
	}
	if stats.OrdinaryCrossings != 0 {
		t.Fatalf("ordinary crossings = %d", stats.OrdinaryCrossings)
	}
	if stats.HostCrossings == 0 {
		t.Fatal("filesystem application recorded no host crossings")
	}
	if live := instance.Heap().Stats().LiveHosts; live != 0 {
		t.Fatalf("live host objects = %d", live)
	}
	if roots := instance.Heap().EnumerateRoots(); len(roots) != 0 {
		t.Fatalf("retained roots = %+v", roots)
	}
	collection, collectErr := instance.Heap().Collect()
	if collectErr != nil || collection.Reachable != 0 ||
		instance.Heap().Stats().LiveObjects != 0 {
		t.Fatalf(
			"cleanup = %+v stats=%+v err=%v",
			collection,
			instance.Heap().Stats(),
			collectErr,
		)
	}
}

type filesystemTimeoutError struct{}

func (filesystemTimeoutError) Error() string   { return "timed out" }
func (filesystemTimeoutError) Timeout() bool   { return true }
func (filesystemTimeoutError) Temporary() bool { return true }

func newFilesystemTestExecutor(
	t *testing.T,
	service func(string, int32) ([]byte, error),
) (*Executor, *Instance) {
	t.Helper()
	program := loadStringBridgeAdmissionProgram(
		t,
		"concurrent_stencil_reduction",
		14_000,
	)
	instance, err := NewInstanceForProgram(program, FeatureSupport())
	if err != nil {
		t.Fatal(err)
	}
	hosts := HostServices{}
	if service != nil {
		hosts.ReadLinesPrefixText = service
	}
	executor, err := NewExecutor(instance, hosts)
	if err != nil {
		t.Fatal(err)
	}
	return executor, instance
}

func callFilesystemPrefix(
	t *testing.T,
	executor *Executor,
	path string,
	count int32,
) executionValue {
	t.Helper()
	pathCell, err := executor.newString(path)
	if err != nil {
		t.Fatal(err)
	}
	result, err := executor.readLinesPrefixText([]executionValue{
		executionCell(pathCell),
		integerValue(3, uint64(int64(count))),
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func mustFilesystemString(
	t *testing.T,
	executor *Executor,
	value executionValue,
) string {
	t.Helper()
	result, err := executor.stringValue(value)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func filesystemArrayStrings(
	t *testing.T,
	executor *Executor,
	value executionValue,
) []string {
	t.Helper()
	array, err := executor.arrayObject([]executionValue{value}, 1)
	if err != nil {
		t.Fatal(err)
	}
	result := make([]string, len(array.object.Fields[0].Cells))
	for index, cell := range array.object.Fields[0].Cells {
		result[index] = mustFilesystemString(t, executor, executionCell(cell))
	}
	return result
}

func assertFilesystemError(
	t *testing.T,
	executor *Executor,
	value executionValue,
	wantKind string,
	wantPath string,
) {
	t.Helper()
	definition, err := executor.cellDefinition(value)
	if err != nil {
		t.Fatal(err)
	}
	if got := executor.symbol(executor.program.Definitions[definition].Name); got != "IOError" {
		t.Fatalf("error type = %q", got)
	}
	kind, err := executor.getMember(value, "kind")
	if err != nil {
		t.Fatal(err)
	}
	kindDefinition, err := executor.cellDefinition(kind)
	if err != nil {
		t.Fatal(err)
	}
	if got := executor.symbol(executor.program.Definitions[kindDefinition].Name); got != wantKind {
		t.Fatalf("error kind = %q, want %q", got, wantKind)
	}
	path, err := executor.getMember(value, "path")
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFilesystemString(t, executor, path); got != wantPath {
		t.Fatalf("error path = %q, want %q", got, wantPath)
	}
	message, err := executor.getMember(value, "message")
	if err != nil {
		t.Fatal(err)
	}
	if got := mustFilesystemString(t, executor, message); got == "" {
		t.Fatal("error message is empty")
	}
}

func closeFilesystemTestExecutor(
	t *testing.T,
	executor *Executor,
	instance *Instance,
) {
	t.Helper()
	if err := executor.Close(); err != nil {
		t.Fatal(err)
	}
	collection, err := instance.Heap().Collect()
	if err != nil || collection.Reachable != 0 ||
		instance.Heap().Stats().LiveObjects != 0 ||
		instance.Heap().Stats().LiveHosts != 0 {
		t.Fatalf(
			"cleanup = %+v stats=%+v err=%v",
			collection,
			instance.Heap().Stats(),
			err,
		)
	}
	if roots := instance.Heap().EnumerateRoots(); len(roots) != 0 {
		t.Fatalf("retained roots = %+v", roots)
	}
}
