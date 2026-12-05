package programlower

import (
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestFrozenLateMemberReachabilityOrigins(t *testing.T) {
	program := frozenLateMemberTestProgram()
	tests := []struct {
		name  string
		image *semanticabi.Image
		want  uint32
	}{
		{name: "type-reference", image: frozenLateMemberTypeRefImage(), want: 1},
		{name: "concrete-register", image: frozenLateMemberConcreteImage(), want: 1},
		{name: "self-owner", image: frozenLateMemberSelfImage(), want: 1},
		{name: "field-type", image: frozenLateMemberFieldImage(), want: 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			targets, err := frozenImageNominalMembers(program, 0, test.image)
			if err != nil {
				t.Fatal(err)
			}
			if len(targets) != 1 || targets[0] != test.want {
				t.Fatalf("targets = %v, want [%d]", targets, test.want)
			}
		})
	}
}

func TestFrozenLateMemberReachabilityFailsClosed(t *testing.T) {
	base := frozenLateMemberTestProgram()
	image := frozenLateMemberTypeRefImage()

	t.Run("global-shadow", func(t *testing.T) {
		program := cloneFrozenLateMemberProgram(base)
		program.Globals = append(program.Globals, semanticabi.ProgramGlobal{
			Package: 0, Name: 1, Type: semanticabi.NoIndex,
		})
		assertNoFrozenLateMemberTarget(t, program, image)
	})

	t.Run("ambiguous-definition", func(t *testing.T) {
		program := cloneFrozenLateMemberProgram(base)
		duplicate := program.Definitions[0]
		duplicate.MemberStart = uint32(len(program.DefinitionMembers))
		duplicate.MemberCount = 0
		program.Definitions = append(program.Definitions, duplicate)
		assertNoFrozenLateMemberTarget(t, program, image)
	})

	t.Run("wrong-arity", func(t *testing.T) {
		changed := cloneFrozenLateMemberImage(image)
		changed.CallTargets[0].Arity = 9
		assertNoFrozenLateMemberTarget(t, base, changed)
	})

	t.Run("multiple-receiver-members", func(t *testing.T) {
		program := cloneFrozenLateMemberProgram(base)
		program.Functions = append(program.Functions, semanticabi.ProgramFunction{
			Package: 0, Name: 7, QualifiedName: 9,
		})
		duplicate := semanticabi.ProgramDefinitionMember{
			Kind: semanticabi.ProgramDefinitionMemberMethod,
			Name: 7, Type: semanticabi.NoIndex, Definition: semanticabi.NoIndex,
			Function: 3, Source: semanticabi.NoIndex,
		}
		members := append([]semanticabi.ProgramDefinitionMember(nil), program.DefinitionMembers[:3]...)
		members = append(members, duplicate)
		members = append(members, program.DefinitionMembers[3:]...)
		program.DefinitionMembers = members
		program.Definitions[1].MemberCount++
		program.Definitions[2].MemberStart++
		program.Definitions[3].MemberStart++
		assertNoFrozenLateMemberTarget(t, program, image)
	})

	t.Run("unrelated-owner", func(t *testing.T) {
		targets, err := frozenImageNominalMembers(base, 0, image)
		if err != nil {
			t.Fatal(err)
		}
		if len(targets) != 1 || targets[0] != 1 {
			t.Fatalf("targets = %v, want only Alpha.make function 1", targets)
		}
	})

	t.Run("dynamic-without-origin", func(t *testing.T) {
		changed := cloneFrozenLateMemberImage(image)
		changed.Instructions = changed.Instructions[1:]
		assertNoFrozenLateMemberTarget(t, base, changed)
	})

	t.Run("interface-receiver", func(t *testing.T) {
		program := cloneFrozenLateMemberProgram(base)
		program.Definitions[0].Kind = semanticabi.ProgramDefinitionInterface
		assertNoFrozenLateMemberTarget(t, program, image)
	})
}

func assertNoFrozenLateMemberTarget(
	t *testing.T,
	program *semanticabi.ProgramImage,
	image *semanticabi.Image,
) {
	t.Helper()
	targets, err := frozenImageNominalMembers(program, 0, image)
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 0 {
		t.Fatalf("targets = %v, want none", targets)
	}
}

func frozenLateMemberTestProgram() *semanticabi.ProgramImage {
	return &semanticabi.ProgramImage{
		Strings: []string{
			"test.pkg", "Alpha", "Beta", "Alpha<T>", "Beta<T>",
			"child", "caller", "make", "Alpha.caller", "Alpha.make", "Beta.make",
		},
		Types: []semanticabi.TypeRecord{{Name: 3}, {Name: 4}},
		Definitions: []semanticabi.ProgramDefinition{
			{Kind: semanticabi.ProgramDefinitionStruct, Package: 0, Name: 1, TargetType: semanticabi.NoIndex, MemberStart: 0, MemberCount: 1},
			{Kind: semanticabi.ProgramDefinitionMethods, Package: 0, Name: 1, TargetType: 0, MemberStart: 1, MemberCount: 2},
			{Kind: semanticabi.ProgramDefinitionStruct, Package: 0, Name: 2, TargetType: semanticabi.NoIndex, MemberStart: 3, MemberCount: 0},
			{Kind: semanticabi.ProgramDefinitionMethods, Package: 0, Name: 2, TargetType: 1, MemberStart: 3, MemberCount: 1},
		},
		DefinitionMembers: []semanticabi.ProgramDefinitionMember{
			{Kind: semanticabi.ProgramDefinitionMemberField, Name: 5, Type: 1, Definition: semanticabi.NoIndex, Function: semanticabi.NoIndex, Source: semanticabi.NoIndex},
			{Kind: semanticabi.ProgramDefinitionMemberMethod, Name: 6, Type: semanticabi.NoIndex, Definition: semanticabi.NoIndex, Function: 0, Source: semanticabi.NoIndex},
			{Kind: semanticabi.ProgramDefinitionMemberMethod, Name: 7, Type: semanticabi.NoIndex, Definition: semanticabi.NoIndex, Function: 1, Source: semanticabi.NoIndex},
			{Kind: semanticabi.ProgramDefinitionMemberMethod, Name: 7, Type: semanticabi.NoIndex, Definition: semanticabi.NoIndex, Function: 2, Source: semanticabi.NoIndex},
		},
		Functions: []semanticabi.ProgramFunction{
			{Package: 0, Name: 6, QualifiedName: 8, ParameterCount: 1},
			{Package: 0, Name: 7, QualifiedName: 9, ParameterCount: 0},
			{Package: 0, Name: 7, QualifiedName: 10, ParameterCount: 0},
		},
	}
}

func frozenLateMemberImage(registerTypes []uint32, instructions []semanticabi.Instruction) *semanticabi.Image {
	return &semanticabi.Image{
		Strings: []string{"dynamic", "Self", "Alpha<T>", "Beta<T>", "Alpha", "child", "make"},
		Types: []semanticabi.TypeRecord{
			{Name: 0}, {Name: 1}, {Name: 2}, {Name: 3},
		},
		Functions:     []semanticabi.FunctionRecord{{RegisterStart: 0, RegisterCount: uint32(len(registerTypes))}},
		RegisterTypes: registerTypes,
		Instructions:  instructions,
		CallTargets: []semanticabi.CallTarget{{
			Kind: semanticabi.CallTargetMember, OwnerType: 0, Name: 6,
			Arity: 1, ReturnType: 0,
		}},
	}
}

func frozenLateMemberTypeRefImage() *semanticabi.Image {
	return frozenLateMemberImage(
		[]uint32{0, 0},
		[]semanticabi.Instruction{
			{Opcode: semanticabi.OpLoadGlobal, Operands: []uint32{0, 0, 4}},
			{Opcode: semanticabi.OpInvoke, Operands: []uint32{1, 0, 0, 0}},
		},
	)
}

func frozenLateMemberConcreteImage() *semanticabi.Image {
	return frozenLateMemberImage(
		[]uint32{2, 0},
		[]semanticabi.Instruction{{Opcode: semanticabi.OpInvoke, Operands: []uint32{1, 0, 0, 0}}},
	)
}

func frozenLateMemberSelfImage() *semanticabi.Image {
	return frozenLateMemberImage(
		[]uint32{1, 0},
		[]semanticabi.Instruction{{Opcode: semanticabi.OpInvoke, Operands: []uint32{1, 0, 0, 0}}},
	)
}

func frozenLateMemberFieldImage() *semanticabi.Image {
	return frozenLateMemberImage(
		[]uint32{1, 0, 0},
		[]semanticabi.Instruction{
			{Opcode: semanticabi.OpGetMemberValue, Operands: []uint32{1, 0, 0, 5}},
			{Opcode: semanticabi.OpInvoke, Operands: []uint32{2, 0, 0, 1}},
		},
	)
}

func cloneFrozenLateMemberProgram(source *semanticabi.ProgramImage) *semanticabi.ProgramImage {
	clone := *source
	clone.Globals = append([]semanticabi.ProgramGlobal(nil), source.Globals...)
	clone.Definitions = append([]semanticabi.ProgramDefinition(nil), source.Definitions...)
	clone.DefinitionMembers = append([]semanticabi.ProgramDefinitionMember(nil), source.DefinitionMembers...)
	clone.Functions = append([]semanticabi.ProgramFunction(nil), source.Functions...)
	return &clone
}

func cloneFrozenLateMemberImage(source *semanticabi.Image) *semanticabi.Image {
	clone := *source
	clone.CallTargets = append([]semanticabi.CallTarget(nil), source.CallTargets...)
	clone.Instructions = append([]semanticabi.Instruction(nil), source.Instructions...)
	return &clone
}
