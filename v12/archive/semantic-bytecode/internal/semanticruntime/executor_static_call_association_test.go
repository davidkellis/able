package semanticruntime

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestStructuralCallAssociationUsesFrozenIdentityWithoutQualifiedOwnerText(t *testing.T) {
	executor, image, target := structuralCallAssociationFixture()
	dispatch, err := executor.resolveCallTarget(
		image, target, 0, semanticabi.NoIndex, 0,
	)
	if err != nil {
		t.Fatal(err)
	}
	if dispatch.function != 0 || dispatch.builtin != "" || dispatch.member != "" {
		t.Fatalf("dispatch = %+v, want exact function 0", dispatch)
	}

	executor, image, target = structuralCallAssociationFixture()
	target.Kind = semanticabi.CallTargetMember
	target.PackageName = semanticabi.NoIndex
	target.OwnerType = semanticabi.NoIndex
	target.Arity = 3
	executor.program.Calls[0].Kind = semanticabi.CallTargetMember
	executor.program.Calls[0].PackageName = semanticabi.NoIndex
	executor.program.Calls[0].OwnerType = semanticabi.NoIndex
	dispatch, err = executor.resolveCallTarget(
		image, target, 0, semanticabi.NoIndex, 0,
	)
	if err != nil {
		t.Fatal(err)
	}
	if dispatch.function != 0 || !dispatch.dropReceiver {
		t.Fatalf("member dispatch = %+v, want function 0 with receiver drop", dispatch)
	}
}

func TestStructuralCallAssociationFailsClosedWithoutObservedNames(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Executor, *semanticabi.Image, *semanticabi.CallTarget) uint32
		want   string
	}{
		{
			name: "missing source",
			mutate: func(_ *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget) uint32 {
				return semanticabi.NoIndex
			},
			want: "unresolved call target",
		},
		{
			name: "source mismatch",
			mutate: func(_ *Executor, image *semanticabi.Image, _ *semanticabi.CallTarget) uint32 {
				image.Sources[0].StartLine++
				return 0
			},
			want: "unresolved call target",
		},
		{
			name: "dynamic call",
			mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget) uint32 {
				executor.program.Calls[0].Flags |= semanticabi.ProgramCallDynamic
				return 0
			},
			want: "unresolved call target",
		},
		{
			name: "call kind mismatch",
			mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget) uint32 {
				executor.program.Calls[0].Kind = semanticabi.CallTargetBuiltin
				return 0
			},
			want: "unresolved call target",
		},
		{
			name: "package mismatch",
			mutate: func(_ *Executor, _ *semanticabi.Image, target *semanticabi.CallTarget) uint32 {
				target.PackageName = 6
				return 0
			},
			want: "unresolved call target",
		},
		{
			name: "nominal owner mismatch",
			mutate: func(_ *Executor, _ *semanticabi.Image, target *semanticabi.CallTarget) uint32 {
				target.OwnerType = 2
				return 0
			},
			want: "unresolved call target",
		},
		{
			name: "arity mismatch",
			mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget) uint32 {
				executor.program.Calls[0].Arity++
				return 0
			},
			want: "unresolved call target",
		},
		{
			name: "callable name mismatch",
			mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget) uint32 {
				executor.program.Functions[0].Name = 8
				return 0
			},
			want: "unresolved call target",
		},
		{
			name: "missing callable",
			mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget) uint32 {
				executor.program.Calls[0].TargetFunction = semanticabi.NoIndex
				return 0
			},
			want: "unresolved call target",
		},
		{
			name: "unsupported target flags",
			mutate: func(_ *Executor, _ *semanticabi.Image, target *semanticabi.CallTarget) uint32 {
				target.Flags = semanticabi.CallTargetIndexGet
				return 0
			},
			want: "unresolved call target",
		},
		{
			name: "ambiguous callable",
			mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget) uint32 {
				other := executor.program.Calls[0]
				other.TargetFunction = 1
				executor.program.Calls = append(executor.program.Calls, other)
				return 0
			},
			want: "ambiguous call target",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			executor, image, target := structuralCallAssociationFixture()
			source := test.mutate(executor, image, &target)
			_, err := executor.resolveCallTarget(
				image, target, 0, semanticabi.NoIndex, source,
			)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want %q", err, test.want)
			}
		})
	}
}

func structuralCallAssociationFixture() (*Executor, *semanticabi.Image, semanticabi.CallTarget) {
	stringsTable := []string{
		"provider.pkg", "Carrier", "KernelCarrier", "arbitrary_operation",
		"Carrier<T>.arbitrary_operation", "fixture.able", "other.pkg",
		"OtherCarrier", "different_operation",
	}
	program := &semanticabi.ProgramImage{
		Strings: stringsTable,
		Types: []semanticabi.TypeRecord{
			{Name: 1}, {Name: 2}, {Name: 7},
		},
		Sources: []semanticabi.ProgramSource{{
			File: 5, StartLine: 7, StartColumn: 3, EndLine: 7, EndColumn: 22,
		}},
		Definitions: []semanticabi.ProgramDefinition{{
			Kind: semanticabi.ProgramDefinitionTypeAlias,
			Name: 1, TargetType: 1,
		}},
		Functions: []semanticabi.ProgramFunction{
			{Package: 0, Name: 3, QualifiedName: 4, ParameterCount: 2},
			{Package: 0, Name: 3, QualifiedName: 4, ParameterCount: 2},
		},
		Calls: []semanticabi.ProgramCall{{
			Caller: 0, CallerInitializer: semanticabi.NoIndex, Source: 0,
			Kind: semanticabi.CallTargetImported, PackageName: 0, OwnerType: 0,
			Name: 3, Arity: 2, TargetFunction: 0,
		}},
	}
	executor := &Executor{
		program: program,
		functions: []*executableCode{
			{}, {},
		},
	}
	image := &semanticabi.Image{
		Strings: stringsTable,
		Types: []semanticabi.TypeRecord{
			{Name: 1}, {Name: 2}, {Name: 7},
		},
		Sources: []semanticabi.SourceRecord{{
			File: 5, StartLine: 7, StartColumn: 3, EndLine: 7, EndColumn: 22,
		}},
		Packages: []semanticabi.PackageRecord{{Name: 0}},
	}
	target := semanticabi.CallTarget{
		Kind: semanticabi.CallTargetImported, PackageName: 0, OwnerType: 0,
		Name: 3, Arity: 2, ReturnType: semanticabi.NoIndex,
	}
	return executor, image, target
}
