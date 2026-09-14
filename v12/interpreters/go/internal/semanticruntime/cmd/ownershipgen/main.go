package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"sort"

	"able/interpreter-go/internal/semanticabi"
)

type policy struct {
	SchemaVersion int            `json:"schema_version"`
	Domains       []domainPolicy `json:"domains"`
	Kinds         []kindPolicy   `json:"kinds"`
}

type domainPolicy struct {
	Name           string `json:"name"`
	CanonicalOwner string `json:"canonical_owner"`
	ClosingStage   string `json:"closing_stage"`
}

type kindPolicy struct {
	Name        string `json:"name"`
	Domain      string `json:"domain"`
	Destination string `json:"destination"`
	Layout      string `json:"layout"`
}

type resolvedKind struct {
	Policy     kindPolicy
	Descriptor semanticabi.KindDescriptor
}

func main() {
	policyFile := flag.String("policy", "", "ownership policy JSON")
	outputFile := flag.String("out", "", "generated Go output")
	check := flag.Bool("check", false, "check that output is current")
	flag.Parse()
	if *policyFile == "" || *outputFile == "" {
		failf("-policy and -out are required")
	}

	input, err := os.ReadFile(*policyFile)
	if err != nil {
		failf("read policy: %v", err)
	}
	var parsed policy
	if err := json.Unmarshal(input, &parsed); err != nil {
		failf("decode policy: %v", err)
	}
	resolved, identity, err := validateAndResolve(parsed)
	if err != nil {
		failf("%v", err)
	}
	generated, err := render(parsed, resolved, identity)
	if err != nil {
		failf("render: %v", err)
	}

	if *check {
		current, err := os.ReadFile(*outputFile)
		if err != nil {
			failf("read generated output: %v", err)
		}
		if !bytes.Equal(current, generated) {
			failf("%s is stale; run go generate ./internal/semanticruntime", *outputFile)
		}
		return
	}
	if err := os.MkdirAll(filepath.Dir(*outputFile), 0o755); err != nil {
		failf("create output directory: %v", err)
	}
	if err := os.WriteFile(*outputFile, generated, 0o644); err != nil {
		failf("write generated output: %v", err)
	}
}

func validateAndResolve(parsed policy) ([]resolvedKind, [32]byte, error) {
	if parsed.SchemaVersion != 1 {
		return nil, [32]byte{}, fmt.Errorf("ownershipgen: unsupported schema version %d", parsed.SchemaVersion)
	}
	if len(parsed.Domains) != 7 {
		return nil, [32]byte{}, fmt.Errorf("ownershipgen: expected 7 domains, got %d", len(parsed.Domains))
	}
	domains := make(map[string]struct{}, len(parsed.Domains))
	for _, domain := range parsed.Domains {
		if _, ok := domainConstant(domain.Name); !ok {
			return nil, [32]byte{}, fmt.Errorf("ownershipgen: unknown domain %q", domain.Name)
		}
		if domain.CanonicalOwner == "" || domain.ClosingStage == "" {
			return nil, [32]byte{}, fmt.Errorf("ownershipgen: domain %q is incomplete", domain.Name)
		}
		if _, exists := domains[domain.Name]; exists {
			return nil, [32]byte{}, fmt.Errorf("ownershipgen: duplicate domain %q", domain.Name)
		}
		domains[domain.Name] = struct{}{}
	}

	semanticKinds := make(map[string]semanticabi.KindDescriptor, len(semanticabi.KindManifest))
	for _, descriptor := range semanticabi.KindManifest {
		semanticKinds[descriptor.Name] = descriptor
	}
	if len(parsed.Kinds) != len(semanticKinds) {
		return nil, [32]byte{}, fmt.Errorf(
			"ownershipgen: expected %d kind policies, got %d",
			len(semanticKinds),
			len(parsed.Kinds),
		)
	}

	seen := make(map[string]struct{}, len(parsed.Kinds))
	resolved := make([]resolvedKind, 0, len(parsed.Kinds))
	for _, entry := range parsed.Kinds {
		descriptor, ok := semanticKinds[entry.Name]
		if !ok {
			return nil, [32]byte{}, fmt.Errorf("ownershipgen: unknown semantic ABI kind %q", entry.Name)
		}
		if _, exists := seen[entry.Name]; exists {
			return nil, [32]byte{}, fmt.Errorf("ownershipgen: duplicate kind %q", entry.Name)
		}
		if _, exists := domains[entry.Domain]; !exists {
			return nil, [32]byte{}, fmt.Errorf("ownershipgen: kind %q uses unknown domain %q", entry.Name, entry.Domain)
		}
		destination, ok := destinationConstant(entry.Destination)
		if !ok {
			return nil, [32]byte{}, fmt.Errorf(
				"ownershipgen: kind %q uses unknown destination %q",
				entry.Name,
				entry.Destination,
			)
		}
		if entry.Layout == "" {
			return nil, [32]byte{}, fmt.Errorf("ownershipgen: kind %q has empty layout", entry.Name)
		}
		if err := validateClassDestination(descriptor, destination); err != nil {
			return nil, [32]byte{}, err
		}
		seen[entry.Name] = struct{}{}
		resolved = append(resolved, resolvedKind{Policy: entry, Descriptor: descriptor})
	}
	for name := range semanticKinds {
		if _, exists := seen[name]; !exists {
			return nil, [32]byte{}, fmt.Errorf("ownershipgen: missing kind %q", name)
		}
	}
	sort.Slice(resolved, func(i, j int) bool {
		return resolved[i].Descriptor.Tag < resolved[j].Descriptor.Tag
	})

	canonical, err := json.Marshal(parsed)
	if err != nil {
		return nil, [32]byte{}, fmt.Errorf("ownershipgen: canonical policy: %w", err)
	}
	hashInput := append([]byte(nil), semanticabi.ManifestIdentity[:]...)
	hashInput = append(hashInput, canonical...)
	return resolved, sha256.Sum256(hashInput), nil
}

func validateClassDestination(descriptor semanticabi.KindDescriptor, destination string) error {
	expected := "DestinationImmediateCell"
	switch descriptor.Class {
	case semanticabi.KindImmediate:
	case semanticabi.KindSharedHeap:
		expected = "DestinationSharedHeap"
	case semanticabi.KindHostRegistry:
		expected = "DestinationHostRegistry"
	default:
		return fmt.Errorf("ownershipgen: kind %q has unknown class %d", descriptor.Name, descriptor.Class)
	}
	if destination != expected {
		return fmt.Errorf(
			"ownershipgen: kind %q class %d requires %s, got %s",
			descriptor.Name,
			descriptor.Class,
			expected,
			destination,
		)
	}
	return nil
}

func render(parsed policy, kinds []resolvedKind, identity [32]byte) ([]byte, error) {
	var output bytes.Buffer
	output.WriteString("// Code generated by internal/semanticruntime/cmd/ownershipgen; DO NOT EDIT.\n\n")
	output.WriteString("package semanticruntime\n\n")
	output.WriteString("import \"able/interpreter-go/internal/semanticabi\"\n\n")
	writeIdentity(&output, "ownershipSemanticABIIdentity", semanticabi.ManifestIdentity)
	writeIdentity(&output, "ownershipManifestIdentity", identity)

	output.WriteString("var DomainOwnershipManifest = [...]DomainOwnershipDescriptor{\n")
	for _, domain := range parsed.Domains {
		constant, _ := domainConstant(domain.Name)
		fmt.Fprintf(
			&output,
			"\t{Domain: %s, Name: %q, CanonicalOwner: %q, ClosingStage: %q},\n",
			constant,
			domain.Name,
			domain.CanonicalOwner,
			domain.ClosingStage,
		)
	}
	output.WriteString("}\n\n")

	output.WriteString("var KindOwnershipManifest = [...]KindOwnershipDescriptor{\n")
	for _, kind := range kinds {
		domain, _ := domainConstant(kind.Policy.Domain)
		destination, _ := destinationConstant(kind.Policy.Destination)
		fmt.Fprintf(
			&output,
			"\t{Tag: semanticabi.Tag%s, Name: %q, Class: %s, Domain: %s, Destination: %s, Layout: %q},\n",
			kind.Policy.Name,
			kind.Policy.Name,
			classConstant(kind.Descriptor.Class),
			domain,
			destination,
			kind.Policy.Layout,
		)
	}
	output.WriteString("}\n")
	return format.Source(output.Bytes())
}

func writeIdentity(output *bytes.Buffer, name string, identity [32]byte) {
	fmt.Fprintf(output, "var %s = [32]byte{", name)
	for index, value := range identity {
		if index != 0 {
			output.WriteString(", ")
		}
		fmt.Fprintf(output, "0x%02x", value)
	}
	output.WriteString("}\n\n")
}

func domainConstant(name string) (string, bool) {
	values := map[string]string{
		"values_identity":       "DomainValuesIdentity",
		"collections":           "DomainCollections",
		"environments_closures": "DomainEnvironmentsClosures",
		"definitions_types":     "DomainDefinitionsTypes",
		"frames_control":        "DomainFramesControl",
		"errors_cleanup":        "DomainErrorsCleanup",
		"host_roots_effects":    "DomainHostRootsEffects",
	}
	value, ok := values[name]
	return value, ok
}

func destinationConstant(name string) (string, bool) {
	values := map[string]string{
		"immediate_cell": "DestinationImmediateCell",
		"shared_heap":    "DestinationSharedHeap",
		"host_registry":  "DestinationHostRegistry",
	}
	value, ok := values[name]
	return value, ok
}

func classConstant(class semanticabi.KindClass) string {
	switch class {
	case semanticabi.KindImmediate:
		return "semanticabi.KindImmediate"
	case semanticabi.KindSharedHeap:
		return "semanticabi.KindSharedHeap"
	case semanticabi.KindHostRegistry:
		return "semanticabi.KindHostRegistry"
	default:
		return fmt.Sprintf("semanticabi.KindClass(%d)", class)
	}
}

func failf(format string, arguments ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", arguments...)
	os.Exit(1)
}
