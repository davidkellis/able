package semanticruntime

import (
	"crypto/sha256"
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

type CapabilityTable struct {
	entries map[uint32]CapabilityRequirement
	ordered []CapabilityRequirement
}

func newCapabilityTable(requirements []CapabilityRequirement) CapabilityTable {
	table := CapabilityTable{
		entries: make(map[uint32]CapabilityRequirement, len(requirements)),
		ordered: append([]CapabilityRequirement(nil), requirements...),
	}
	for _, requirement := range requirements {
		table.entries[requirement.ID] = requirement
	}
	return table
}

func (t *CapabilityTable) Lookup(id uint32) (CapabilityRequirement, bool) {
	requirement, ok := t.entries[id]
	return requirement, ok
}

func (t *CapabilityTable) Snapshot() []CapabilityRequirement {
	return append([]CapabilityRequirement(nil), t.ordered...)
}

// Instance owns the semantic state for one frozen program image. Execution is
// provided separately by Executor so preflight can reject before evaluation.
type Instance struct {
	contract     Contract
	program      []byte
	programImage *semanticabi.ProgramImage
	arguments    *ProgramArguments
	heap         *Heap
	capabilities CapabilityTable
}

func newInstanceForContract(contract Contract) (*Instance, error) {
	if err := contract.Validate(); err != nil {
		return nil, fmt.Errorf("semanticruntime: invalid instance contract: %w", err)
	}
	requirements := contract.RequiredCapabilities()
	return &Instance{
		contract:     NewContract(contract.ProgramImageIdentity(), requirements),
		heap:         NewHeap(),
		capabilities: newCapabilityTable(requirements),
	}, nil
}

func NewInstanceForProgram(
	program *semanticabi.ProgramImage,
	supported []semanticabi.ProgramFeatureSupport,
	argumentSnapshots ...*ProgramArguments,
) (*Instance, error) {
	if len(argumentSnapshots) > 1 {
		return nil, fmt.Errorf("semanticruntime: multiple program argument snapshots")
	}
	arguments := NewProgramArguments(nil)
	if len(argumentSnapshots) == 1 {
		arguments = argumentSnapshots[0]
	}
	snapshot, err := arguments.cloneValidated()
	if err != nil {
		return nil, err
	}
	encoded, err := semanticabi.EncodeProgramForExecution(program, supported)
	if err != nil {
		return nil, fmt.Errorf("semanticruntime: program preflight: %w", err)
	}
	identity := sha256.Sum256(encoded)
	requirements := make([]CapabilityRequirement, len(program.Capabilities))
	for index, capability := range program.Capabilities {
		kind := CapabilityHostService
		if capability.EffectKind == semanticabi.ProgramEffectFuture {
			kind = CapabilityFuture
		}
		requirements[index] = CapabilityRequirement{
			ID:   uint32(index + 1),
			Kind: kind,
			Name: program.Strings[capability.Name],
		}
	}
	instance, err := newInstanceForContract(NewContract(identity, requirements))
	if err != nil {
		return nil, err
	}
	instance.program = encoded
	instance.programImage = cloneProgramImage(program)
	instance.arguments = snapshot
	return instance, nil
}

func (i *Instance) Contract() Contract {
	return NewContract(i.contract.ProgramImageIdentity(), i.contract.RequiredCapabilities())
}

func (i *Instance) ProgramImage() (*semanticabi.ProgramImage, error) {
	program, err := i.frozenProgramImage()
	if err != nil {
		return nil, err
	}
	return cloneProgramImage(program), nil
}

func (i *Instance) frozenProgramImage() (*semanticabi.ProgramImage, error) {
	if len(i.program) == 0 || i.programImage == nil {
		return nil, fmt.Errorf("semanticruntime: instance has no frozen program image")
	}
	return i.programImage, nil
}

func (i *Instance) Heap() *Heap { return i.heap }

func (i *Instance) Roots() *RootRegistry { return i.heap.Roots() }

func (i *Instance) Hosts() *HostRegistry { return i.heap.Hosts() }

func (i *Instance) Capabilities() *CapabilityTable { return &i.capabilities }

func cloneProgramImage(source *semanticabi.ProgramImage) *semanticabi.ProgramImage {
	clone := *source
	clone.Strings = append([]string(nil), source.Strings...)
	clone.Types = append([]semanticabi.TypeRecord(nil), source.Types...)
	clone.Sources = append([]semanticabi.ProgramSource(nil), source.Sources...)
	clone.Imports = append([]semanticabi.ProgramImport(nil), source.Imports...)
	clone.Definitions = append([]semanticabi.ProgramDefinition(nil), source.Definitions...)
	clone.DefinitionMembers = append(
		[]semanticabi.ProgramDefinitionMember(nil),
		source.DefinitionMembers...,
	)
	clone.Functions = append([]semanticabi.ProgramFunction(nil), source.Functions...)
	for index := range clone.Functions {
		clone.Functions[index].Code = append([]byte(nil), source.Functions[index].Code...)
	}
	clone.Parameters = append([]semanticabi.ProgramParameter(nil), source.Parameters...)
	clone.GenericParameters = append(
		[]semanticabi.ProgramGenericParameter(nil),
		source.GenericParameters...,
	)
	clone.Constraints = append(
		[]semanticabi.ProgramConstraint(nil),
		source.Constraints...,
	)
	clone.Globals = append([]semanticabi.ProgramGlobal(nil), source.Globals...)
	clone.Initializers = append([]semanticabi.ProgramInitializer(nil), source.Initializers...)
	for index := range clone.Initializers {
		clone.Initializers[index].Code = append([]byte(nil), source.Initializers[index].Code...)
	}
	clone.Calls = append([]semanticabi.ProgramCall(nil), source.Calls...)
	clone.Capabilities = append([]semanticabi.ProgramCapability(nil), source.Capabilities...)
	clone.Features = append([]semanticabi.ProgramFeature(nil), source.Features...)
	clone.Upcasts = append([]semanticabi.ProgramUpcast(nil), source.Upcasts...)
	clone.UpcastImplementations = append(
		[]uint32(nil),
		source.UpcastImplementations...,
	)
	clone.UpcastMethods = append(
		[]semanticabi.ProgramUpcastMethod(nil),
		source.UpcastMethods...,
	)
	clone.UpcastTypeArguments = append(
		[]uint32(nil),
		source.UpcastTypeArguments...,
	)
	return &clone
}
