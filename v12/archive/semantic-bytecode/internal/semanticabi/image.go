package semanticabi

import "math"

const (
	FormatVersion   uint16 = 12
	SemanticVersion uint32 = 12
	SectionCount           = 9
	NoIndex         uint32 = math.MaxUint32
)

const (
	FunctionFlagShadowEligible uint32 = 1 << iota
	FunctionFlagFlowValidated
	FunctionFlagGenerator
	FunctionKnownFlags = FunctionFlagShadowEligible |
		FunctionFlagFlowValidated |
		FunctionFlagGenerator
)

type CallTargetKind uint32

const (
	CallTargetLocal CallTargetKind = iota + 1
	CallTargetImported
	CallTargetMember
	CallTargetBuiltin
)

const (
	CallTargetIndexGet uint32 = 1 << iota
	CallTargetIndexSet
	CallTargetRangeInclusive
	CallTargetRangeExclusive
	CallTargetKnownFlags = CallTargetIndexGet |
		CallTargetIndexSet |
		CallTargetRangeInclusive |
		CallTargetRangeExclusive
)

type Header struct {
	SemanticVersion uint32
	Identity        [32]byte
	ProgramID       uint64
}

func CurrentHeader(programID uint64) Header {
	return Header{
		SemanticVersion: SemanticVersion,
		Identity:        ManifestIdentity,
		ProgramID:       programID,
	}
}

type TypeRecord struct {
	Name  uint32
	Flags uint32
}

// UnionTypeRecord freezes one instantiated union and its canonical members.
// Move validation uses semantic type IDs; execution keeps copying the source
// Cell unchanged and therefore needs no union wrapper or opcode.
type UnionTypeRecord struct {
	Type        uint32
	MemberStart uint32
	MemberCount uint32
}

// UnionInjectionRecord freezes the unique canonical member selected for one
// statically checked source/union pair. All references are numeric type IDs.
type UnionInjectionRecord struct {
	UnionType  uint32
	SourceType uint32
	MemberType uint32
}

type SourceRecord struct {
	File        uint32
	StartLine   uint32
	StartColumn uint32
	EndLine     uint32
	EndColumn   uint32
	Callsite    uint32
}

type ConstantRecord struct {
	Tag  uint32
	Aux  uint32
	Data []byte
}

type PackageRecord struct {
	Name          uint32
	FunctionStart uint32
	FunctionCount uint32
}

type FunctionRecord struct {
	Name             uint32
	Package          uint32
	Source           uint32
	ParameterCount   uint32
	CaptureCount     uint32
	RegisterStart    uint32
	RegisterCount    uint32
	BlockCount       uint32
	InstructionStart uint32
	InstructionCount uint32
	Flags            uint32
}

type CallTarget struct {
	Kind        CallTargetKind
	PackageName uint32
	OwnerType   uint32
	Name        uint32
	Arity       uint32
	ReturnType  uint32
	Flags       uint32
}

// CallableRecord is one AST-free nested function plus the lexical binding
// names captured by its Environment. Its index in Image.Callables is the
// immutable function ID used by OpMakeClosure within the containing image.
type CallableRecord struct {
	CaptureNames []uint32
	Code         []byte
	CodeIdentity [32]byte
	Flags        uint32
}

const (
	CallableFlagGenerator uint32 = 1 << iota
	CallableFlagPlaceholder
	CallableKnownFlags = CallableFlagGenerator |
		CallableFlagPlaceholder
)

type PatternKind uint8

const (
	PatternWildcard PatternKind = iota + 1
	PatternBinding
	PatternLiteral
	PatternTyped
	PatternStruct
	PatternArray
)

type PatternSelectorKind uint8

const (
	PatternSelectorNamedField PatternSelectorKind = iota + 1
	PatternSelectorPositionalField
	PatternSelectorArrayElement
)

const (
	PatternFlagHasRest uint32 = 1 << iota
	PatternKnownFlags         = PatternFlagHasRest
)

type PatternRecord struct {
	Kind        PatternKind
	Flags       uint32
	Type        uint32
	Constant    uint32
	Binding     uint32
	Child       uint32
	EdgeStart   uint32
	EdgeCount   uint32
	RestBinding uint32
}

type PatternEdge struct {
	Kind     PatternSelectorKind
	Selector uint32
	Pattern  uint32
	Binding  uint32
	Type     uint32
}

type PatternBindingRecord struct {
	Name uint32
	Type uint32
}

type MatchClauseRecord struct {
	Function     uint32
	Pattern      uint32
	BindingStart uint32
	BindingCount uint32
	TestBlock    uint32
	GuardBlock   uint32
	BodyBlock    uint32
	NextBlock    uint32
	Flags        uint32
}

type MatchSiteRecord struct {
	Function              uint32
	ClauseStart           uint32
	ClauseCount           uint32
	AssignmentTargetStart uint32
	AssignmentTargetCount uint32
	Flags                 uint32
}

const (
	MatchSiteFlagAssignment uint32 = 1 << iota
	MatchSiteKnownFlags            = MatchSiteFlagAssignment
)

type PatternAssignmentTargetRecord struct {
	Binding  uint32
	Register uint32
	Type     uint32
	Capture  uint32
	Flags    uint32
}

const (
	PatternAssignmentTargetNewBinding uint32 = 1 << iota
	PatternAssignmentTargetCaptured
	PatternAssignmentTargetKnownFlags = PatternAssignmentTargetNewBinding |
		PatternAssignmentTargetCaptured
)

type Instruction struct {
	Opcode   uint16
	Flags    uint16
	Source   uint32
	Block    uint32
	Operands []uint32
}

type HostCapability struct {
	Name       uint32
	EffectKind uint32
	Flags      uint32
}

type Image struct {
	Header                   Header
	Strings                  []string
	Types                    []TypeRecord
	UnionTypes               []UnionTypeRecord
	UnionMembers             []uint32
	UnionInjections          []UnionInjectionRecord
	Sources                  []SourceRecord
	Constants                []ConstantRecord
	Packages                 []PackageRecord
	Functions                []FunctionRecord
	RegisterTypes            []uint32
	CallTargets              []CallTarget
	Closures                 [][]byte
	Callables                []CallableRecord
	Patterns                 []PatternRecord
	PatternEdges             []PatternEdge
	PatternBinds             []PatternBindingRecord
	MatchClauses             []MatchClauseRecord
	MatchSites               []MatchSiteRecord
	PatternAssignmentTargets []PatternAssignmentTargetRecord
	Instructions             []Instruction
	Capabilities             []HostCapability
}
