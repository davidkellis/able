package semanticabi

const ProgramFormatVersion uint16 = 13

type ProgramDefinitionKind uint8

const (
	ProgramDefinitionStruct ProgramDefinitionKind = iota + 1
	ProgramDefinitionUnion
	ProgramDefinitionTypeAlias
	ProgramDefinitionInterface
	ProgramDefinitionImplementation
	ProgramDefinitionMethods
	ProgramDefinitionExtern
	ProgramDefinitionFunctionSignature
)

type ProgramDefinitionMemberKind uint8

const (
	ProgramDefinitionMemberField ProgramDefinitionMemberKind = iota + 1
	ProgramDefinitionMemberUnionVariant
	ProgramDefinitionMemberInterfaceSignature
	ProgramDefinitionMemberBaseInterface
	ProgramDefinitionMemberMethod
	ProgramDefinitionMemberImplementationInterface
	ProgramDefinitionMemberInterfaceArgument
	ProgramDefinitionMemberSignatureParameter
	ProgramDefinitionMemberGenericParameter
	ProgramDefinitionMemberConstraint
)

type ProgramFeatureKind uint8

const (
	ProgramFeatureHostEffect ProgramFeatureKind = iota + 1
	ProgramFeatureDynamic
	ProgramFeatureExtern
	ProgramFeatureConcurrency
)

type ProgramEffectKind uint32

const (
	ProgramEffectNativeCall ProgramEffectKind = iota + 1
	ProgramEffectExternCall
	ProgramEffectFile
	ProgramEffectClock
	ProgramEffectProcess
	ProgramEffectFuture
	ProgramEffectChannel
	ProgramEffectMutex
	ProgramEffectCancellation
)

const (
	ProgramFunctionFlowValidated uint32 = 1 << iota
	ProgramFunctionPreflightOnly
	ProgramFunctionReachable
)

const (
	ProgramFunctionModeMask          = ProgramFunctionFlowValidated | ProgramFunctionPreflightOnly
	ProgramFunctionKnownFlags        = ProgramFunctionModeMask | ProgramFunctionReachable
	ProgramFeatureRequired    uint32 = 1
)

const (
	ProgramGenericParameterInferred uint32 = 1 << iota
	ProgramGenericParameterLambda
	ProgramGenericParameterAmbient
	ProgramGenericParameterKnownFlags = ProgramGenericParameterInferred |
		ProgramGenericParameterLambda |
		ProgramGenericParameterAmbient
)

const (
	ProgramConstraintInline uint32 = 1 << iota
	ProgramConstraintResolved
	ProgramConstraintKnownFlags = ProgramConstraintInline |
		ProgramConstraintResolved
)

const (
	ProgramCallDynamic uint32 = 1 << iota
	ProgramCallIndexGet
	ProgramCallIndexSet
	ProgramCallIndexNative
	ProgramCallInterfaceDispatch
	ProgramCallInterfacePolymorphic
	ProgramCallRangeInclusive
	ProgramCallRangeExclusive
	ProgramCallKnownFlags = ProgramCallDynamic |
		ProgramCallIndexGet |
		ProgramCallIndexSet |
		ProgramCallIndexNative |
		ProgramCallInterfaceDispatch |
		ProgramCallInterfacePolymorphic |
		ProgramCallRangeInclusive |
		ProgramCallRangeExclusive
)

const (
	ProgramUpcastBuiltin    uint32 = 1 << iota
	ProgramUpcastKnownFlags        = ProgramUpcastBuiltin
)

const (
	ProgramUpcastMethodDefault uint32 = 1 << iota
	ProgramUpcastMethodReturnsSelf
	ProgramUpcastMethodBuiltin
	ProgramUpcastMethodKnownFlags = ProgramUpcastMethodDefault |
		ProgramUpcastMethodReturnsSelf |
		ProgramUpcastMethodBuiltin
)

type ProgramHeader struct {
	FormatVersion    uint16
	SemanticIdentity [32]byte
	ProgramID        uint64
}

func CurrentProgramHeader(programID uint64) ProgramHeader {
	return ProgramHeader{
		FormatVersion:    ProgramFormatVersion,
		SemanticIdentity: ManifestIdentity,
		ProgramID:        programID,
	}
}

type ProgramSource struct {
	File        uint32
	StartLine   uint32
	StartColumn uint32
	EndLine     uint32
	EndColumn   uint32
	Callsite    uint32
}

type ProgramImport struct {
	Path         uint32
	Qualifier    uint32
	ImportedName uint32
	IsWildcard   bool
}

type ProgramDefinition struct {
	Kind        ProgramDefinitionKind
	Package     uint32
	Name        uint32
	Source      uint32
	TargetType  uint32
	MemberStart uint32
	MemberCount uint32
	Flags       uint32
}

type ProgramDefinitionMember struct {
	Kind       ProgramDefinitionMemberKind
	Name       uint32
	Type       uint32
	Definition uint32
	Function   uint32
	Source     uint32
	Flags      uint32
}

type ProgramFunction struct {
	Package        uint32
	Name           uint32
	QualifiedName  uint32
	Source         uint32
	ReturnType     uint32
	ParameterStart uint32
	ParameterCount uint32
	Code           []byte
	CodeIdentity   [32]byte
	Flags          uint32
}

type ProgramParameter struct {
	Name uint32
	Type uint32
}

// ProgramGenericParameter records one checked generic parameter. Scope is the
// source of its owning function or nested lambda; execution never retains AST.
type ProgramGenericParameter struct {
	OwnerFunction uint32
	Scope         uint32
	Name          uint32
	Source        uint32
	Flags         uint32
}

// ProgramConstraint binds one generic parameter to one interface obligation.
// InterfaceDefinition is frozen after dependency images are merged.
type ProgramConstraint struct {
	OwnerFunction       uint32
	Scope               uint32
	GenericParameter    uint32
	SubjectType         uint32
	InterfacePackage    uint32
	InterfaceType       uint32
	InterfaceDefinition uint32
	Source              uint32
	Flags               uint32
}

type ProgramGlobal struct {
	Package     uint32
	Name        uint32
	Type        uint32
	Source      uint32
	Initializer uint32
	Flags       uint32
}

type ProgramInitializer struct {
	Package      uint32
	Source       uint32
	Global       uint32
	Code         []byte
	CodeIdentity [32]byte
	Flags        uint32
}

type ProgramCall struct {
	Caller               uint32
	CallerInitializer    uint32
	Source               uint32
	Kind                 CallTargetKind
	PackageName          uint32
	OwnerType            uint32
	Name                 uint32
	Arity                uint32
	TargetFunction       uint32
	Capability           uint32
	InterfaceDefinition  uint32
	InterfaceSourceType  uint32
	InterfaceUpcast      uint32
	InterfaceUpcastCount uint32
	Constraint           uint32
	Flags                uint32
}

type ProgramCapability struct {
	Name       uint32
	EffectKind ProgramEffectKind
	Flags      uint32
}

type ProgramFeature struct {
	Kind             ProgramFeatureKind
	Name             uint32
	Source           uint32
	OwnerFunction    uint32
	OwnerInitializer uint32
	Flags            uint32
}

type ProgramUpcast struct {
	OwnerFunction       uint32
	OwnerInitializer    uint32
	Site                uint32
	Source              uint32
	SourceType          uint32
	TargetType          uint32
	InterfaceDefinition uint32
	ImplementationStart uint32
	ImplementationCount uint32
	MethodStart         uint32
	MethodCount         uint32
	TypeArgumentStart   uint32
	TypeArgumentCount   uint32
	Flags               uint32
}

type ProgramUpcastMethod struct {
	Name                uint32
	InterfaceDefinition uint32
	Function            uint32
	Flags               uint32
}

type ProgramImage struct {
	Header                ProgramHeader
	Strings               []string
	Types                 []TypeRecord
	Sources               []ProgramSource
	Imports               []ProgramImport
	Definitions           []ProgramDefinition
	DefinitionMembers     []ProgramDefinitionMember
	Functions             []ProgramFunction
	Parameters            []ProgramParameter
	GenericParameters     []ProgramGenericParameter
	Constraints           []ProgramConstraint
	Globals               []ProgramGlobal
	Initializers          []ProgramInitializer
	Calls                 []ProgramCall
	Capabilities          []ProgramCapability
	Features              []ProgramFeature
	Upcasts               []ProgramUpcast
	UpcastImplementations []uint32
	UpcastMethods         []ProgramUpcastMethod
	UpcastTypeArguments   []uint32
}

type ProgramFeatureSupport struct {
	Kind ProgramFeatureKind
	Name string
}
