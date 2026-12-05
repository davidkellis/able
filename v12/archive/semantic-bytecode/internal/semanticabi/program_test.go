package semanticabi

import (
	"bytes"
	"crypto/sha256"
	"reflect"
	"strings"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestProgramCodecIsDeterministicAndDefensive(t *testing.T) {
	program := testProgramImage(t)
	first, err := EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	second, err := EncodeProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeProgram(first)
	if err != nil {
		t.Fatal(err)
	}
	roundTrip, err := EncodeProgram(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) || !bytes.Equal(first, roundTrip) {
		t.Fatal("program encoding is not byte-identical")
	}
	clone, err := CloneProgram(program)
	if err != nil {
		t.Fatal(err)
	}
	clone.Strings[0] = "changed"
	if program.Strings[0] != "bench.able" {
		t.Fatal("program clone aliases source strings")
	}
}

func TestProgramValidatorRejectsMalformedStateDeterministically(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*ProgramImage)
		want   string
	}{
		{
			name:   "semantic identity",
			mutate: func(program *ProgramImage) { program.Header.SemanticIdentity[0] ^= 0xff },
			want:   "semantic identity mismatch",
		},
		{
			name:   "parameter range",
			mutate: func(program *ProgramImage) { program.Functions[0].ParameterCount = 1 },
			want:   "parameter",
		},
		{
			name:   "code identity",
			mutate: func(program *ProgramImage) { program.Functions[0].Code[0] ^= 0xff },
			want:   "code identity mismatch",
		},
		{
			name: "unresolved local call",
			mutate: func(program *ProgramImage) {
				program.Calls = []ProgramCall{{
					Caller: 0, CallerInitializer: NoIndex,
					Source: 0, Kind: CallTargetLocal, Name: 2,
					PackageName: 1, OwnerType: NoIndex,
					TargetFunction: NoIndex, Capability: NoIndex,
					Constraint: NoIndex,
				}}
			},
			want: "unresolved",
		},
		{
			name: "missing call name",
			mutate: func(program *ProgramImage) {
				program.Calls = []ProgramCall{{
					Caller: 0, CallerInitializer: NoIndex,
					Source: 0, Kind: CallTargetBuiltin,
					PackageName: NoIndex, OwnerType: NoIndex, Name: NoIndex,
					TargetFunction: NoIndex, Capability: NoIndex,
					Constraint: NoIndex,
				}}
			},
			want: "has no name",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := testProgramImage(t)
			test.mutate(program)
			first := ValidateProgram(program)
			second := ValidateProgram(program)
			if first == nil || second == nil || first.Error() != second.Error() ||
				!strings.Contains(first.Error(), test.want) {
				t.Fatalf("errors = %v and %v, want %q", first, second, test.want)
			}
		})
	}
}

func TestProgramPreflightRejectsUnsupportedAndStructuralFunctions(t *testing.T) {
	program := testProgramImage(t)
	program.Strings = append(program.Strings, "able.host.future.spawn")
	name := uint32(len(program.Strings) - 1)
	program.Capabilities = []ProgramCapability{{Name: name, EffectKind: ProgramEffectFuture}}
	program.Features = []ProgramFeature{
		{Kind: ProgramFeatureConcurrency, Name: name, Source: 0, OwnerFunction: 0, OwnerInitializer: NoIndex, Flags: ProgramFeatureRequired},
		{Kind: ProgramFeatureConcurrency, Name: name, Source: 0, OwnerFunction: 0, OwnerInitializer: NoIndex, Flags: ProgramFeatureRequired},
	}
	if err := ValidateProgram(program); err == nil || !strings.Contains(err.Error(), "duplicate program feature") {
		t.Fatalf("duplicate feature validation = %v", err)
	}
	program.Features = program.Features[:1]
	err := PreflightProgram(program, nil)
	if err == nil || !strings.Contains(err.Error(), "able.host.future.spawn") {
		t.Fatalf("unsupported preflight = %v", err)
	}
	if err := PreflightProgram(program, []ProgramFeatureSupport{{
		Kind: ProgramFeatureConcurrency,
		Name: "able.host.future.spawn",
	}}); err != nil {
		t.Fatalf("supported concurrency preflight = %v", err)
	}
	setPreflightCode(t, program)
	program.Functions[0].Flags &^= ProgramFunctionReachable
	program.Features[0].Flags &^= ProgramFeatureRequired
	if err := PreflightProgram(program, nil); err != nil {
		t.Fatalf("unreachable structural function preflight = %v", err)
	}
	program.Functions[0].Flags |= ProgramFunctionReachable
	program.Features[0].Flags |= ProgramFeatureRequired
	err = PreflightProgram(program, []ProgramFeatureSupport{{
		Kind: ProgramFeatureConcurrency,
		Name: "able.host.future.spawn",
	}})
	if err == nil || !strings.Contains(err.Error(), "preflight-only:main") {
		t.Fatalf("structural function preflight = %v", err)
	}
}

func TestProgramImageTypesCannotRetainASTNodes(t *testing.T) {
	astNode := reflect.TypeOf((*ast.Node)(nil)).Elem()
	seen := make(map[reflect.Type]bool)
	var visit func(reflect.Type)
	visit = func(current reflect.Type) {
		if current == nil || seen[current] {
			return
		}
		seen[current] = true
		if current.Implements(astNode) ||
			current.Kind() != reflect.Pointer && reflect.PointerTo(current).Implements(astNode) {
			t.Fatalf("program image retains AST node type %s", current)
		}
		switch current.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Array:
			visit(current.Elem())
		case reflect.Struct:
			for index := 0; index < current.NumField(); index++ {
				visit(current.Field(index).Type)
			}
		}
	}
	visit(reflect.TypeOf(ProgramImage{}))
}

func setPreflightCode(t *testing.T, program *ProgramImage) {
	t.Helper()
	image := &Image{
		Header:  CurrentHeader(program.Header.ProgramID),
		Strings: []string{"bench.able", "bench", "main"},
		Sources: []SourceRecord{{
			File: 0, StartLine: 1, StartColumn: 1,
			EndLine: 1, EndColumn: 10, Callsite: NoIndex,
		}},
		Packages: []PackageRecord{{Name: 1, FunctionCount: 1}},
		Functions: []FunctionRecord{{
			Name: 2, Package: 0, Source: 0,
			BlockCount: 1, InstructionCount: 1,
			Flags: FunctionFlagShadowEligible,
		}},
		Instructions: []Instruction{{Opcode: OpReturn, Source: 0, Block: 0}},
	}
	code, err := Encode(image)
	if err != nil {
		t.Fatal(err)
	}
	program.Functions[0].Code = code
	program.Functions[0].CodeIdentity = sha256.Sum256(code)
	program.Functions[0].Flags = ProgramFunctionPreflightOnly | ProgramFunctionReachable
}

func testProgramImage(t *testing.T) *ProgramImage {
	t.Helper()
	codeImage := &Image{
		Header:  CurrentHeader(71),
		Strings: []string{"bench.able", "bench", "main", "void"},
		Types:   []TypeRecord{{Name: 3}},
		Sources: []SourceRecord{{
			File: 0, StartLine: 1, StartColumn: 1,
			EndLine: 1, EndColumn: 10, Callsite: NoIndex,
		}},
		Constants: []ConstantRecord{{Tag: TagKindVoid}},
		Packages:  []PackageRecord{{Name: 1, FunctionCount: 1}},
		Functions: []FunctionRecord{{
			Name: 2, Package: 0, Source: 0,
			RegisterCount: 1, BlockCount: 1, InstructionCount: 2,
			Flags: FunctionFlagShadowEligible | FunctionFlagFlowValidated,
		}},
		RegisterTypes: []uint32{0},
		Instructions: []Instruction{
			{Opcode: OpLoadConst, Source: 0, Block: 0, Operands: []uint32{0, 0}},
			{Opcode: OpReturnValue, Source: 0, Block: 0, Operands: []uint32{0}},
		},
	}
	code, err := Encode(codeImage)
	if err != nil {
		t.Fatal(err)
	}
	return &ProgramImage{
		Header:  CurrentProgramHeader(71),
		Strings: []string{"bench.able", "bench", "main", "void"},
		Types:   []TypeRecord{{Name: 3}},
		Sources: []ProgramSource{{
			File: 0, StartLine: 1, StartColumn: 1,
			EndLine: 1, EndColumn: 10, Callsite: NoIndex,
		}},
		Functions: []ProgramFunction{{
			Package: 1, Name: 2, QualifiedName: 2, Source: 0, ReturnType: 0,
			Code: code, CodeIdentity: sha256.Sum256(code),
			Flags: ProgramFunctionFlowValidated | ProgramFunctionReachable,
		}},
	}
}
