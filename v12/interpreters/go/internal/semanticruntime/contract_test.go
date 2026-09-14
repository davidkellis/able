package semanticruntime

import (
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

func TestOwnershipManifestMatchesSemanticABI(t *testing.T) {
	if err := ValidateOwnershipManifest(); err != nil {
		t.Fatal(err)
	}

	counts := map[semanticabi.KindClass]int{}
	destinations := map[OwnershipDestination]int{}
	for _, descriptor := range KindOwnershipManifest {
		counts[descriptor.Class]++
		destinations[descriptor.Destination]++
	}
	if got := counts[semanticabi.KindImmediate]; got != 7 {
		t.Fatalf("immediate kind count = %d, want 7", got)
	}
	if got := counts[semanticabi.KindSharedHeap]; got != 20 {
		t.Fatalf("shared heap kind count = %d, want 20", got)
	}
	if got := counts[semanticabi.KindHostRegistry]; got != 4 {
		t.Fatalf("host registry kind count = %d, want 4", got)
	}
	if destinations[DestinationImmediateCell] != 7 ||
		destinations[DestinationSharedHeap] != 20 ||
		destinations[DestinationHostRegistry] != 4 {
		t.Fatalf("unexpected destination counts: %#v", destinations)
	}
}

func TestEffectKindsMatchProgramABI(t *testing.T) {
	pairs := []struct {
		runtime EffectKind
		program semanticabi.ProgramEffectKind
	}{
		{EffectNativeCall, semanticabi.ProgramEffectNativeCall},
		{EffectExternCall, semanticabi.ProgramEffectExternCall},
		{EffectFile, semanticabi.ProgramEffectFile},
		{EffectClock, semanticabi.ProgramEffectClock},
		{EffectProcess, semanticabi.ProgramEffectProcess},
		{EffectFuture, semanticabi.ProgramEffectFuture},
		{EffectChannel, semanticabi.ProgramEffectChannel},
		{EffectMutex, semanticabi.ProgramEffectMutex},
		{EffectCancellation, semanticabi.ProgramEffectCancellation},
	}
	for _, pair := range pairs {
		if uint8(pair.runtime) != uint8(pair.program) {
			t.Fatalf("runtime effect %d != program effect %d", pair.runtime, pair.program)
		}
	}
}

func TestOwnershipDomainsAreCompleteAndUnique(t *testing.T) {
	if got := len(DomainOwnershipManifest); got != 7 {
		t.Fatalf("domain count = %d, want 7", got)
	}
	seen := make(map[OwnershipDomain]string, len(DomainOwnershipManifest))
	for _, descriptor := range DomainOwnershipManifest {
		if previous, exists := seen[descriptor.Domain]; exists {
			t.Fatalf("domain %d duplicated by %q and %q", descriptor.Domain, previous, descriptor.Name)
		}
		seen[descriptor.Domain] = descriptor.Name
	}
	for domain := DomainValuesIdentity; domain < ownershipDomainCount; domain++ {
		if seen[domain] == "" {
			t.Fatalf("domain %d is missing", domain)
		}
	}
}

func TestContractPinsCurrentManifestIdentities(t *testing.T) {
	imageIdentity := [32]byte{1}
	contract := NewContract(imageIdentity, []CapabilityRequirement{
		{ID: 1, Kind: CapabilityHostService, Name: "able.host.print"},
	})
	if err := contract.Validate(); err != nil {
		t.Fatalf("valid contract: %v", err)
	}

	staleSemantic := contract
	staleSemantic.semanticABIIdentity[0] ^= 0xff
	if err := staleSemantic.Validate(); err == nil || !strings.Contains(err.Error(), "semantic ABI identity") {
		t.Fatalf("stale semantic identity error = %v", err)
	}

	staleOwnership := contract
	staleOwnership.ownershipABIIdentity[0] ^= 0xff
	if err := staleOwnership.Validate(); err == nil || !strings.Contains(err.Error(), "ownership ABI identity") {
		t.Fatalf("stale ownership identity error = %v", err)
	}
}

func TestContractReturnsCapabilitySnapshot(t *testing.T) {
	contract := NewContract([32]byte{1}, []CapabilityRequirement{
		{ID: 1, Kind: CapabilityHostService, Name: "able.host.print"},
	})
	snapshot := contract.RequiredCapabilities()
	snapshot[0].Name = "changed"
	if got := contract.RequiredCapabilities()[0].Name; got != "able.host.print" {
		t.Fatalf("contract capability changed through snapshot: %q", got)
	}
}

func TestContractRejectsInvalidCapabilityCensus(t *testing.T) {
	tests := []struct {
		name         string
		requirements []CapabilityRequirement
		want         string
	}{
		{
			name:         "zero id",
			requirements: []CapabilityRequirement{{Kind: CapabilityHostService, Name: "able.host.print"}},
			want:         "zero id",
		},
		{
			name:         "empty name",
			requirements: []CapabilityRequirement{{ID: 1, Kind: CapabilityHostService}},
			want:         "empty name",
		},
		{
			name:         "invalid kind",
			requirements: []CapabilityRequirement{{ID: 1, Kind: CapabilityKind(255), Name: "invalid"}},
			want:         "invalid kind",
		},
		{
			name: "duplicate id",
			requirements: []CapabilityRequirement{
				{ID: 1, Kind: CapabilityHostService, Name: "able.host.print"},
				{ID: 1, Kind: CapabilityHostService, Name: "able.host.clock"},
			},
			want: "duplicate capability id",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			contract := NewContract([32]byte{1}, test.requirements)
			if err := contract.Validate(); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Validate() error = %v, want containing %q", err, test.want)
			}
		})
	}
}
