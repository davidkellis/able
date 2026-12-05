// Package semanticruntime defines the state and synchronous executor for the
// single-owner semantic bytecode path. Effects and scheduling remain outside
// the retained M3R execution subset.
package semanticruntime

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

//go:generate go run ./cmd/ownershipgen -policy ownership_policy.json -out ownership_generated.go

type OwnershipDomain uint8

const (
	DomainValuesIdentity OwnershipDomain = iota + 1
	DomainCollections
	DomainEnvironmentsClosures
	DomainDefinitionsTypes
	DomainFramesControl
	DomainErrorsCleanup
	DomainHostRootsEffects
	ownershipDomainCount
)

type OwnershipDestination uint8

const (
	DestinationImmediateCell OwnershipDestination = iota + 1
	DestinationSharedHeap
	DestinationHostRegistry
)

type KindOwnershipDescriptor struct {
	Tag         uint32
	Name        string
	Class       semanticabi.KindClass
	Domain      OwnershipDomain
	Destination OwnershipDestination
	Layout      string
}

type DomainOwnershipDescriptor struct {
	Domain         OwnershipDomain
	Name           string
	CanonicalOwner string
	ClosingStage   string
}

// RootCategory enumerates every place outside heap-to-heap references that
// may retain a semantic cell.
type RootCategory uint8

const (
	RootGlobals RootCategory = iota + 1
	RootFrames
	RootContinuations
	RootHostRetained
	RootPinned
)

// EffectKind names the Go services that may form a structured boundary.
// Ordinary Able operations are intentionally absent.
type EffectKind uint8

const (
	EffectNativeCall EffectKind = iota + 1
	EffectExternCall
	EffectFile
	EffectClock
	EffectProcess
	EffectFuture
	EffectChannel
	EffectMutex
	EffectCancellation
)

// CapabilityKind describes an image requirement.
type CapabilityKind uint8

const (
	CapabilityNativeFunction CapabilityKind = iota + 1
	CapabilityHostHandle
	CapabilityNativeBoundMethod
	CapabilityFuture
	CapabilityHostService
)

type CapabilityRequirement struct {
	ID   uint32
	Kind CapabilityKind
	Name string
}

// Contract pins one program image to the current semantic and ownership ABI.
// It is immutable metadata, not a live interpreter instance.
type Contract struct {
	programImageIdentity [32]byte
	semanticABIIdentity  [32]byte
	ownershipABIIdentity [32]byte
	requiredCapabilities []CapabilityRequirement
}

func NewContract(imageIdentity [32]byte, required []CapabilityRequirement) Contract {
	return Contract{
		programImageIdentity: imageIdentity,
		semanticABIIdentity:  semanticabi.ManifestIdentity,
		ownershipABIIdentity: ownershipManifestIdentity,
		requiredCapabilities: append([]CapabilityRequirement(nil), required...),
	}
}

func OwnershipManifestIdentity() [32]byte { return ownershipManifestIdentity }

func (c Contract) ProgramImageIdentity() [32]byte { return c.programImageIdentity }

func (c Contract) SemanticABIIdentity() [32]byte { return c.semanticABIIdentity }

func (c Contract) OwnershipABIIdentity() [32]byte { return c.ownershipABIIdentity }

func (c Contract) RequiredCapabilities() []CapabilityRequirement {
	return append([]CapabilityRequirement(nil), c.requiredCapabilities...)
}

func (c Contract) Validate() error {
	if c.programImageIdentity == ([32]byte{}) {
		return fmt.Errorf("semanticruntime: empty program image identity")
	}
	if c.semanticABIIdentity != semanticabi.ManifestIdentity {
		return fmt.Errorf("semanticruntime: semantic ABI identity mismatch")
	}
	if c.ownershipABIIdentity != ownershipManifestIdentity {
		return fmt.Errorf("semanticruntime: ownership ABI identity mismatch")
	}
	seen := make(map[uint32]struct{}, len(c.requiredCapabilities))
	for _, requirement := range c.requiredCapabilities {
		if requirement.ID == 0 {
			return fmt.Errorf("semanticruntime: capability %q has zero id", requirement.Name)
		}
		if requirement.Name == "" {
			return fmt.Errorf("semanticruntime: capability %d has empty name", requirement.ID)
		}
		if requirement.Kind < CapabilityNativeFunction || requirement.Kind > CapabilityHostService {
			return fmt.Errorf("semanticruntime: capability %d has invalid kind %d", requirement.ID, requirement.Kind)
		}
		if _, exists := seen[requirement.ID]; exists {
			return fmt.Errorf("semanticruntime: duplicate capability id %d", requirement.ID)
		}
		seen[requirement.ID] = struct{}{}
	}
	return ValidateOwnershipManifest()
}

func ValidateOwnershipManifest() error {
	if ownershipSemanticABIIdentity != semanticabi.ManifestIdentity {
		return fmt.Errorf("semanticruntime: generated ownership manifest has stale semantic ABI identity")
	}
	if len(KindOwnershipManifest) != len(semanticabi.KindManifest) {
		return fmt.Errorf(
			"semanticruntime: ownership kind count %d does not match semantic ABI count %d",
			len(KindOwnershipManifest),
			len(semanticabi.KindManifest),
		)
	}
	if len(DomainOwnershipManifest) != int(ownershipDomainCount-1) {
		return fmt.Errorf(
			"semanticruntime: ownership domain count %d does not match contract count %d",
			len(DomainOwnershipManifest),
			ownershipDomainCount-1,
		)
	}

	seenDomains := make([]bool, ownershipDomainCount)
	for _, descriptor := range DomainOwnershipManifest {
		if descriptor.Domain < DomainValuesIdentity || descriptor.Domain >= ownershipDomainCount {
			return fmt.Errorf("semanticruntime: invalid ownership domain %d", descriptor.Domain)
		}
		if seenDomains[descriptor.Domain] {
			return fmt.Errorf("semanticruntime: duplicate ownership domain %d", descriptor.Domain)
		}
		if descriptor.Name == "" || descriptor.CanonicalOwner == "" || descriptor.ClosingStage == "" {
			return fmt.Errorf("semanticruntime: incomplete ownership domain %d", descriptor.Domain)
		}
		seenDomains[descriptor.Domain] = true
	}
	for domain := DomainValuesIdentity; domain < ownershipDomainCount; domain++ {
		if !seenDomains[domain] {
			return fmt.Errorf("semanticruntime: missing ownership domain %d", domain)
		}
	}

	seenTags := make([]bool, len(semanticabi.KindManifest)+1)
	for _, descriptor := range KindOwnershipManifest {
		if descriptor.Tag == 0 || int(descriptor.Tag) > len(semanticabi.KindManifest) {
			return fmt.Errorf("semanticruntime: invalid kind tag %d", descriptor.Tag)
		}
		if seenTags[descriptor.Tag] {
			return fmt.Errorf("semanticruntime: duplicate kind tag %d", descriptor.Tag)
		}
		semanticKind, ok := semanticabi.KindByTag(descriptor.Tag)
		if !ok {
			return fmt.Errorf("semanticruntime: kind tag %d is absent from semantic ABI", descriptor.Tag)
		}
		if descriptor.Name != semanticKind.Name || descriptor.Class != semanticKind.Class {
			return fmt.Errorf("semanticruntime: kind tag %d does not match semantic ABI descriptor", descriptor.Tag)
		}
		if descriptor.Domain < DomainValuesIdentity || descriptor.Domain >= ownershipDomainCount {
			return fmt.Errorf("semanticruntime: kind %s has invalid domain %d", descriptor.Name, descriptor.Domain)
		}
		if descriptor.Layout == "" {
			return fmt.Errorf("semanticruntime: kind %s has empty destination layout", descriptor.Name)
		}
		if err := validateDestinationClass(descriptor); err != nil {
			return err
		}
		seenTags[descriptor.Tag] = true
	}
	for tag := 1; tag < len(seenTags); tag++ {
		if !seenTags[tag] {
			return fmt.Errorf("semanticruntime: missing ownership destination for tag %d", tag)
		}
	}
	return nil
}

func validateDestinationClass(descriptor KindOwnershipDescriptor) error {
	expected := DestinationImmediateCell
	switch descriptor.Class {
	case semanticabi.KindImmediate:
	case semanticabi.KindSharedHeap:
		expected = DestinationSharedHeap
	case semanticabi.KindHostRegistry:
		expected = DestinationHostRegistry
	default:
		return fmt.Errorf("semanticruntime: kind %s has unknown class %d", descriptor.Name, descriptor.Class)
	}
	if descriptor.Destination != expected {
		return fmt.Errorf(
			"semanticruntime: kind %s class %d cannot use destination %d",
			descriptor.Name,
			descriptor.Class,
			descriptor.Destination,
		)
	}
	return nil
}
