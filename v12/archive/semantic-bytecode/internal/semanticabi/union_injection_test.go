package semanticabi

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestUnionInjectionRecordsValidateAndRoundTrip(t *testing.T) {
	image := validUnionInjectionImage()
	if err := Validate(image); err != nil {
		t.Fatal(err)
	}
	encoded, err := Encode(image)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, image) {
		t.Fatalf("decoded image differs:\n got %#v\nwant %#v", decoded, image)
	}
	reencoded, err := Encode(decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encoded, reencoded) {
		t.Fatal("union injection codec is not byte-identical after round trip")
	}
}

func TestUnionInjectionVerifierRejectsMalformedOrUnownedRecords(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Image)
		want   string
	}{
		{name: "duplicate-union", mutate: func(image *Image) {
			image.UnionTypes = append(image.UnionTypes, image.UnionTypes[0])
		}, want: "invalid or duplicate type"},
		{name: "invalid-member", mutate: func(image *Image) {
			image.UnionMembers[0] = 99
		}, want: "invalid or duplicate member"},
		{name: "unowned-member", mutate: func(image *Image) {
			image.UnionMembers = append(image.UnionMembers, 1)
		}, want: "unowned records"},
		{name: "missing-injection", mutate: func(image *Image) {
			image.UnionInjections = nil
		}, want: "moves incompatible register types"},
		{name: "member-outside-union", mutate: func(image *Image) {
			image.UnionInjections[0].MemberType = 2
		}, want: "union injection record 0 is invalid"},
		{name: "duplicate-injection", mutate: func(image *Image) {
			image.UnionInjections = append(
				image.UnionInjections,
				image.UnionInjections[0],
			)
		}, want: "invalid or duplicate"},
		{name: "unowned-injection", mutate: func(image *Image) {
			image.Functions[0].Flags = FunctionFlagShadowEligible
		}, want: "not owned by a union injection move"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			image := validUnionInjectionImage()
			test.mutate(image)
			first := Validate(image)
			second := Validate(image)
			if first == nil || second == nil || first.Error() != second.Error() ||
				!strings.Contains(first.Error(), test.want) {
				t.Fatalf("Validate errors = %v and %v, want %q", first, second, test.want)
			}
		})
	}
}

func validUnionInjectionImage() *Image {
	return &Image{
		Header:  CurrentHeader(2_301),
		Strings: []string{"union.able", "union", "inject", "Option<i32>", "i32", "Error"},
		Types: []TypeRecord{
			{Name: 3}, {Name: 4}, {Name: 5},
		},
		UnionTypes:      []UnionTypeRecord{{Type: 0, MemberCount: 1}},
		UnionMembers:    []uint32{1},
		UnionInjections: []UnionInjectionRecord{{UnionType: 0, SourceType: 1, MemberType: 1}},
		Sources: []SourceRecord{{
			File: 0, StartLine: 1, StartColumn: 1,
			EndLine: 1, EndColumn: 20, Callsite: NoIndex,
		}},
		Constants: []ConstantRecord{},
		Packages:  []PackageRecord{{Name: 1, FunctionCount: 1}},
		Functions: []FunctionRecord{{
			Name: 2, Source: 0, ParameterCount: 1,
			RegisterCount: 2, BlockCount: 1, InstructionCount: 2,
			Flags: FunctionFlagShadowEligible | FunctionFlagFlowValidated,
		}},
		RegisterTypes: []uint32{1, 0},
		Instructions: []Instruction{
			{Opcode: OpMoveValue, Source: 0, Operands: []uint32{1, 0}},
			{Opcode: OpReturnValue, Source: 0, Operands: []uint32{1}},
		},
		Capabilities: []HostCapability{},
	}
}
