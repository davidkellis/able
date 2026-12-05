package semanticruntime

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestFrozenStaticArrayAssociationResolvesExactCarrierAndIgnoresShadow(t *testing.T) {
	executor, image, target, call := frozenStaticArrayAssociationFixture()
	function, ok := executor.frozenStaticArrayAssociation(
		image, target, call, 0, "new",
	)
	if !ok || function != 0 {
		t.Fatalf("association = %d, %v, want function 0", function, ok)
	}
	dispatch, err := executor.resolveCallTarget(
		image, target, 0, semanticabi.NoIndex, 0,
	)
	if err != nil {
		t.Fatal(err)
	}
	if dispatch.function != 0 || dispatch.builtin != "" || dispatch.member != "" {
		t.Fatalf("dispatch = %+v, want exact function 0", dispatch)
	}
}

func TestFrozenStaticArrayAssociationResolvesExactWithCapacity(t *testing.T) {
	executor, image, target, call := frozenStaticArrayAssociationFixture()
	image.Strings[3] = "with_capacity"
	image.Strings[10] = "Array<T>.with_capacity"
	image.Strings[11] = "UserCarrier<T>.with_capacity"
	target.Arity = 1
	call.Arity = 1
	executor.program.Functions[0].ParameterCount = 1
	executor.program.Functions[1].ParameterCount = 1
	executor.indexNominalProgram()
	function, ok := executor.frozenStaticArrayAssociation(
		image, target, call, 0, "with_capacity",
	)
	if !ok || function != 0 {
		t.Fatalf("association = %d, %v, want function 0", function, ok)
	}
}

func TestFrozenStaticArrayAssociationFailsClosed(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Executor, *semanticabi.Image, *semanticabi.CallTarget, *semanticabi.ProgramCall)
	}{
		{name: "target kind", mutate: func(_ *Executor, _ *semanticabi.Image, target *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			target.Kind = semanticabi.CallTargetMember
		}},
		{name: "target flags", mutate: func(_ *Executor, _ *semanticabi.Image, target *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			target.Flags = semanticabi.CallTargetIndexGet
		}},
		{name: "call kind", mutate: func(_ *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, call *semanticabi.ProgramCall) {
			call.Kind = semanticabi.CallTargetImported
		}},
		{name: "dynamic call", mutate: func(_ *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, call *semanticabi.ProgramCall) {
			call.Flags = semanticabi.ProgramCallDynamic
		}},
		{name: "selected call", mutate: func(_ *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, call *semanticabi.ProgramCall) {
			call.TargetFunction = 0
		}},
		{name: "capability", mutate: func(_ *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, call *semanticabi.ProgramCall) {
			call.Capability = 0
		}},
		{name: "interface metadata", mutate: func(_ *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, call *semanticabi.ProgramCall) {
			call.InterfaceDefinition = 0
		}},
		{name: "source", mutate: func(_ *Executor, image *semanticabi.Image, _ *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			image.Sources[0].StartLine++
		}},
		{name: "package", mutate: func(_ *Executor, _ *semanticabi.Image, target *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			target.PackageName = 12
		}},
		{name: "name", mutate: func(_ *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, call *semanticabi.ProgramCall) {
			call.Name = 6
		}},
		{name: "unsupported static Array member", mutate: func(_ *Executor, image *semanticabi.Image, _ *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			image.Strings[3] = "reserve"
		}},
		{name: "arity", mutate: func(_ *Executor, _ *semanticabi.Image, target *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			target.Arity++
		}},
		{name: "owner", mutate: func(_ *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, call *semanticabi.ProgramCall) {
			call.OwnerType = 2
		}},
		{name: "non primitive nominal", mutate: func(executor *Executor, image *semanticabi.Image, target *semanticabi.CallTarget, call *semanticabi.ProgramCall) {
			target.OwnerType = 2
			target.ReturnType = 2
			call.OwnerType = 2
			executor.program.Definitions[1].TargetType = 2
			executor.program.Functions[0].ReturnType = 2
			executor.indexNominalProgram()
		}},
		{name: "ambiguous nominal member", mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			executor.program.DefinitionMembers = append(
				executor.program.DefinitionMembers,
				semanticabi.ProgramDefinitionMember{
					Kind: semanticabi.ProgramDefinitionMemberMethod,
					Name: 3, Function: 1, Source: 0,
				},
			)
			executor.program.Definitions[1].MemberCount = 2
			executor.indexNominalProgram()
		}},
		{name: "function package", mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			executor.program.Functions[0].Package = 12
		}},
		{name: "function name", mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			executor.program.Functions[0].Name = 6
		}},
		{name: "function arity", mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			executor.program.Functions[0].ParameterCount = 1
		}},
		{name: "function return", mutate: func(executor *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			executor.program.Functions[0].ReturnType = 2
		}},
		{name: "malformed target owner", mutate: func(_ *Executor, _ *semanticabi.Image, target *semanticabi.CallTarget, _ *semanticabi.ProgramCall) {
			target.OwnerType = 99
		}},
		{name: "malformed call owner", mutate: func(_ *Executor, _ *semanticabi.Image, _ *semanticabi.CallTarget, call *semanticabi.ProgramCall) {
			call.OwnerType = 99
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			executor, image, target, call := frozenStaticArrayAssociationFixture()
			test.mutate(executor, image, &target, &call)
			if function, ok := executor.frozenStaticArrayAssociation(
				image, target, call, 0, staticAssociationImageSymbol(image, target.Name),
			); ok || function != semanticabi.NoIndex {
				t.Fatalf("association = %d, %v, want fail closed", function, ok)
			}
		})
	}
}

func frozenStaticArrayAssociationFixture() (
	*Executor,
	*semanticabi.Image,
	semanticabi.CallTarget,
	semanticabi.ProgramCall,
) {
	stringsTable := []string{
		"able.kernel", "Array<T>", "KernelArray<T>", "new",
		"fixture.able", "Array", "different", "UserCarrier<T>",
		"UserCarrier", "Array<U>", "Array<T>.new",
		"UserCarrier<T>.new", "other.pkg",
	}
	program := &semanticabi.ProgramImage{
		Strings: stringsTable,
		Types: []semanticabi.TypeRecord{
			{Name: 1}, {Name: 2}, {Name: 7}, {Name: 9},
		},
		Sources: []semanticabi.ProgramSource{{
			File: 4, StartLine: 7, StartColumn: 3, EndLine: 7, EndColumn: 22,
		}},
		Definitions: []semanticabi.ProgramDefinition{
			{Kind: semanticabi.ProgramDefinitionTypeAlias, Name: 5, TargetType: 1},
			{Kind: semanticabi.ProgramDefinitionMethods, Package: 0, Name: 5, TargetType: 0, MemberStart: 0, MemberCount: 1},
			{Kind: semanticabi.ProgramDefinitionMethods, Package: 12, Name: 8, TargetType: 2, MemberStart: 1, MemberCount: 1},
		},
		DefinitionMembers: []semanticabi.ProgramDefinitionMember{
			{Kind: semanticabi.ProgramDefinitionMemberMethod, Name: 3, Function: 0, Source: 0},
			{Kind: semanticabi.ProgramDefinitionMemberMethod, Name: 3, Function: 1, Source: 0},
		},
		Functions: []semanticabi.ProgramFunction{
			{Package: 0, Name: 3, QualifiedName: 10, ReturnType: 3},
			{Package: 12, Name: 3, QualifiedName: 11, ReturnType: 2},
		},
	}
	call := semanticabi.ProgramCall{
		Caller: 0, CallerInitializer: semanticabi.NoIndex, Source: 0,
		Kind: semanticabi.CallTargetBuiltin, PackageName: 0, OwnerType: 1,
		Name: 3, TargetFunction: semanticabi.NoIndex,
		Capability: semanticabi.NoIndex, InterfaceDefinition: semanticabi.NoIndex,
		InterfaceSourceType: semanticabi.NoIndex, InterfaceUpcast: semanticabi.NoIndex,
		Constraint: semanticabi.NoIndex,
	}
	program.Calls = []semanticabi.ProgramCall{call}
	executor := &Executor{
		program: program,
		functions: []*executableCode{
			{}, {},
		},
	}
	executor.indexNominalProgram()
	image := &semanticabi.Image{
		Strings: stringsTable,
		Types:   []semanticabi.TypeRecord{{Name: 9}, {Name: 2}, {Name: 7}},
		Sources: []semanticabi.SourceRecord{{
			File: 4, StartLine: 7, StartColumn: 3, EndLine: 7, EndColumn: 22,
		}},
		Packages: []semanticabi.PackageRecord{{Name: 0}},
	}
	target := semanticabi.CallTarget{
		Kind: semanticabi.CallTargetImported, PackageName: 0, OwnerType: 0,
		Name: 3, ReturnType: 0,
	}
	return executor, image, target, call
}
