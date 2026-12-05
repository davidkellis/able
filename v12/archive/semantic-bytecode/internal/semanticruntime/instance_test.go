package semanticruntime

import (
	"crypto/sha256"
	"reflect"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestInstanceRejectsInvalidContract(t *testing.T) {
	if _, err := newInstanceForContract(Contract{}); err == nil || !strings.Contains(err.Error(), "empty program image") {
		t.Fatalf("newInstanceForContract error = %v", err)
	}
}

func TestInstanceOwnsCapabilitySnapshot(t *testing.T) {
	requirements := []CapabilityRequirement{
		{ID: 7, Kind: CapabilityHostService, Name: "able.host.clock"},
		{ID: 2, Kind: CapabilityNativeFunction, Name: "able.native.print"},
	}
	instance, err := newInstanceForContract(NewContract([32]byte{1}, requirements))
	if err != nil {
		t.Fatal(err)
	}

	requirements[0].Name = "changed"
	got, ok := instance.Capabilities().Lookup(7)
	if !ok || got.Name != "able.host.clock" {
		t.Fatalf("capability lookup = %#v, %v", got, ok)
	}
	snapshot := instance.Capabilities().Snapshot()
	snapshot[0].Name = "changed again"
	if got, _ := instance.Capabilities().Lookup(7); got.Name != "able.host.clock" {
		t.Fatalf("capability changed through snapshot: %#v", got)
	}
	if got := instance.Contract().RequiredCapabilities()[0].Name; got != "able.host.clock" {
		t.Fatalf("contract changed through caller input: %q", got)
	}
}

func TestInstancesOwnIndependentHeaps(t *testing.T) {
	contract := NewContract([32]byte{1}, nil)
	first, err := newInstanceForContract(contract)
	if err != nil {
		t.Fatal(err)
	}
	second, err := newInstanceForContract(contract)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := allocate(first.Heap(), semanticabi.LayoutString, nil); err != nil {
		t.Fatal(err)
	}
	if first.Heap().Stats().LiveObjects != 1 || second.Heap().Stats().LiveObjects != 0 {
		t.Fatalf("instance heap stats first=%+v second=%+v", first.Heap().Stats(), second.Heap().Stats())
	}
}

func TestInstanceHasNoExecutionEntryPoint(t *testing.T) {
	instanceType := reflect.TypeOf((*Instance)(nil))
	for _, method := range []string{"Run", "Eval", "Execute", "Dispatch"} {
		if _, ok := instanceType.MethodByName(method); ok {
			t.Fatalf("non-executing M1 instance exposes %s", method)
		}
	}
}

func TestProgramInstancePreflightsBeforeOwningMutableState(t *testing.T) {
	program := instanceTestProgram(t)
	program.Strings = append(program.Strings, "able.host.future.spawn")
	name := uint32(len(program.Strings) - 1)
	program.Capabilities = []semanticabi.ProgramCapability{{Name: name, EffectKind: semanticabi.ProgramEffectFuture}}
	program.Features = []semanticabi.ProgramFeature{{
		Kind: semanticabi.ProgramFeatureConcurrency, Name: name, Source: 0,
		OwnerFunction: 0, OwnerInitializer: semanticabi.NoIndex,
		Flags: semanticabi.ProgramFeatureRequired,
	}}
	instance, err := NewInstanceForProgram(program, nil)
	if err == nil || instance != nil || !strings.Contains(err.Error(), "unsupported program features") {
		t.Fatalf("unsupported instance = %#v, %v", instance, err)
	}
}

func TestProgramInstanceOwnsFrozenImageAndCapabilities(t *testing.T) {
	program := instanceTestProgram(t)
	program.Strings = append(program.Strings, "able.host.print")
	name := uint32(len(program.Strings) - 1)
	program.Capabilities = []semanticabi.ProgramCapability{{Name: name, EffectKind: semanticabi.ProgramEffectNativeCall}}
	program.Features = []semanticabi.ProgramFeature{{
		Kind: semanticabi.ProgramFeatureHostEffect, Name: name, Source: 0,
		OwnerFunction: 0, OwnerInitializer: semanticabi.NoIndex,
		Flags: semanticabi.ProgramFeatureRequired,
	}}
	identity, err := semanticabi.ProgramIdentity(program)
	if err != nil {
		t.Fatal(err)
	}
	instance, err := NewInstanceForProgram(program, []semanticabi.ProgramFeatureSupport{{
		Kind: semanticabi.ProgramFeatureHostEffect,
		Name: "able.host.print",
	}})
	if err != nil {
		t.Fatal(err)
	}
	if instance.Contract().ProgramImageIdentity() != identity {
		t.Fatal("instance contract does not pin frozen program identity")
	}
	if instance.Heap().Stats().LiveObjects != 0 {
		t.Fatalf("new program instance heap = %+v", instance.Heap().Stats())
	}
	requirement, ok := instance.Capabilities().Lookup(1)
	if !ok || requirement.Name != "able.host.print" || requirement.Kind != CapabilityHostService {
		t.Fatalf("instance capability = %#v, %v", requirement, ok)
	}
	program.Strings[0] = "changed"
	frozen, err := instance.ProgramImage()
	if err != nil {
		t.Fatal(err)
	}
	frozen.Strings[0] = "changed again"
	second, err := instance.ProgramImage()
	if err != nil {
		t.Fatal(err)
	}
	if second.Strings[0] != "bench.able" {
		t.Fatalf("frozen program aliases caller: %q", second.Strings[0])
	}
}

func TestRootRegistryEnumeratesAllOwnersDeterministically(t *testing.T) {
	instance, err := newInstanceForContract(NewContract([32]byte{1}, nil))
	if err != nil {
		t.Fatal(err)
	}
	h := instance.Heap()
	ids := make([]semanticabi.ObjectID, 5)
	cells := make([]semanticabi.Cell, 5)
	for index := range ids {
		ids[index], err = allocate(h, semanticabi.LayoutString, nil)
		if err != nil {
			t.Fatal(err)
		}
		cells[index], err = h.Cell(semanticabi.TagKindString, ids[index])
		if err != nil {
			t.Fatal(err)
		}
	}
	global, err := instance.Roots().Open(RootGlobals, cells[0])
	if err != nil {
		t.Fatal(err)
	}
	frame := h.OpenRootFrame(cells[1])
	continuation, err := instance.Roots().Open(RootContinuations, cells[2])
	if err != nil {
		t.Fatal(err)
	}
	pinned, err := instance.Roots().Open(RootPinned, cells[3])
	if err != nil {
		t.Fatal(err)
	}
	host, err := instance.Hosts().Register(semanticabi.TagKindFuture, cells[4])
	if err != nil {
		t.Fatal(err)
	}

	roots := h.EnumerateRoots()
	categories := make([]RootCategory, len(roots))
	for index, root := range roots {
		categories[index] = root.Category
	}
	want := []RootCategory{RootGlobals, RootFrames, RootContinuations, RootHostRetained, RootPinned}
	if !reflect.DeepEqual(categories, want) {
		t.Fatalf("root categories = %v, want %v", categories, want)
	}
	roots[0].Cells = nil
	if got := len(h.EnumerateRoots()[0].Cells); got != 1 {
		t.Fatalf("root snapshot mutation changed registry: %d cells", got)
	}

	collection, err := h.Collect()
	if err != nil || collection.Reachable != 5 {
		t.Fatalf("rooted collection = %+v: %v", collection, err)
	}
	for _, id := range []RootID{global, continuation, pinned} {
		if err := instance.Roots().Close(id); err != nil {
			t.Fatal(err)
		}
	}
	if err := h.CloseRootFrame(frame); err != nil {
		t.Fatal(err)
	}
	if err := instance.Hosts().Release(host); err != nil {
		t.Fatal(err)
	}
	collection, err = h.Collect()
	if err != nil || collection.Collected != 5 {
		t.Fatalf("released collection = %+v: %v", collection, err)
	}
}

func instanceTestProgram(t *testing.T) *semanticabi.ProgramImage {
	t.Helper()
	image := &semanticabi.Image{
		Header:  semanticabi.CurrentHeader(81),
		Strings: []string{"bench.able", "bench", "main", "void"},
		Types:   []semanticabi.TypeRecord{{Name: 3}},
		Sources: []semanticabi.SourceRecord{{
			File: 0, StartLine: 1, StartColumn: 1,
			EndLine: 1, EndColumn: 10, Callsite: semanticabi.NoIndex,
		}},
		Constants: []semanticabi.ConstantRecord{{Tag: semanticabi.TagKindVoid}},
		Packages:  []semanticabi.PackageRecord{{Name: 1, FunctionCount: 1}},
		Functions: []semanticabi.FunctionRecord{{
			Name: 2, Package: 0, Source: 0,
			RegisterCount: 1, BlockCount: 1, InstructionCount: 2,
			Flags: semanticabi.FunctionFlagShadowEligible | semanticabi.FunctionFlagFlowValidated,
		}},
		RegisterTypes: []uint32{0},
		Instructions: []semanticabi.Instruction{
			{Opcode: semanticabi.OpLoadConst, Source: 0, Operands: []uint32{0, 0}},
			{Opcode: semanticabi.OpReturnValue, Source: 0, Operands: []uint32{0}},
		},
	}
	code, err := semanticabi.Encode(image)
	if err != nil {
		t.Fatal(err)
	}
	return &semanticabi.ProgramImage{
		Header:  semanticabi.CurrentProgramHeader(81),
		Strings: []string{"bench.able", "bench", "main", "void"},
		Types:   []semanticabi.TypeRecord{{Name: 3}},
		Sources: []semanticabi.ProgramSource{{
			File: 0, StartLine: 1, StartColumn: 1,
			EndLine: 1, EndColumn: 10, Callsite: semanticabi.NoIndex,
		}},
		Functions: []semanticabi.ProgramFunction{{
			Package: 1, Name: 2, QualifiedName: 2, Source: 0, ReturnType: 0,
			Code: code, CodeIdentity: sha256.Sum256(code),
			Flags: semanticabi.ProgramFunctionFlowValidated | semanticabi.ProgramFunctionReachable,
		}},
	}
}

func TestRootRegistryRejectsHostAndUnknownOwnership(t *testing.T) {
	roots := newRootRegistry()
	if _, err := roots.Open(RootHostRetained); err == nil || !strings.Contains(err.Error(), "host registry") {
		t.Fatalf("host root registration error = %v", err)
	}
	if _, err := roots.Open(RootCategory(255)); err == nil || !strings.Contains(err.Error(), "invalid root category") {
		t.Fatalf("invalid root registration error = %v", err)
	}
	if err := roots.Replace(1); err == nil || !strings.Contains(err.Error(), "unknown root") {
		t.Fatalf("unknown root replacement error = %v", err)
	}
	if err := roots.Close(1); err == nil || !strings.Contains(err.Error(), "unknown root") {
		t.Fatalf("unknown root close error = %v", err)
	}
}
