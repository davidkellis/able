package semanticruntime_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

type staticCallAssociationSource struct {
	File        string `json:"file"`
	StartLine   uint32 `json:"start_line"`
	StartColumn uint32 `json:"start_column"`
	EndLine     uint32 `json:"end_line"`
	EndColumn   uint32 `json:"end_column"`
}

type staticCallAssociationCandidate struct {
	Kind                  uint32                      `json:"kind"`
	Package               string                      `json:"package"`
	Owner                 string                      `json:"owner"`
	Name                  string                      `json:"name"`
	Arity                 uint32                      `json:"arity"`
	Flags                 uint32                      `json:"flags"`
	TargetFunction        uint32                      `json:"target_function"`
	TargetQualifiedName   string                      `json:"target_qualified_name"`
	TargetPackage         string                      `json:"target_package"`
	TargetName            string                      `json:"target_name"`
	TargetParameterCount  uint32                      `json:"target_parameter_count"`
	Source                staticCallAssociationSource `json:"source"`
	CurrentSourceMatch    bool                        `json:"current_source_match"`
	CurrentOwnerGate      bool                        `json:"current_owner_gate"`
	CurrentImageOwner     string                      `json:"current_image_owner"`
	CurrentSelectedOwner  string                      `json:"current_selected_owner"`
	CurrentQualifiedOwner string                      `json:"current_qualified_owner"`
}

type staticCallAssociationSite struct {
	Application      string                           `json:"application"`
	Caller           uint32                           `json:"caller"`
	CallerName       string                           `json:"caller_name"`
	CallerPackage    string                           `json:"caller_package"`
	CodePath         string                           `json:"code_path"`
	ImagePackage     string                           `json:"image_package"`
	TargetIndex      uint32                           `json:"target_index"`
	TargetKind       uint32                           `json:"target_kind"`
	TargetPackage    string                           `json:"target_package"`
	TargetOwner      string                           `json:"target_owner"`
	TargetName       string                           `json:"target_name"`
	TargetArity      uint32                           `json:"target_arity"`
	TargetReturnType string                           `json:"target_return_type"`
	TargetFlags      uint32                           `json:"target_flags"`
	Source           staticCallAssociationSource      `json:"source"`
	Candidates       []staticCallAssociationCandidate `json:"candidates"`
}

func TestStaticCallAssociationInventoryExposesExactEightApplicationShapes(t *testing.T) {
	applications := []string{
		"concurrent_audio_voices",
		"concurrent_graph_visitors",
		"concurrent_packet_codecs",
		"concurrent_scene_tiles",
		"concurrent_state_machines",
		"concurrent_stateful_pipeline",
		"concurrent_tree_folds",
		"versioned_telemetry_pipeline",
	}
	sites := make([]staticCallAssociationSite, 0)
	for index, application := range applications {
		program := loadGoverningProgram(t, application, uint64(12_500+index))
		for caller := range staticCallAssociationFunctionClosure(program) {
			function := program.Functions[caller]
			if len(function.Code) == 0 {
				continue
			}
			collectStaticCallAssociationSites(
				t,
				program,
				application,
				uint32(caller),
				"function",
				function.Code,
				&sites,
			)
		}
	}
	sort.Slice(sites, func(i, j int) bool {
		left := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%09d:%09d",
			sites[i].Application, sites[i].CallerName, sites[i].CodePath,
			sites[i].TargetName, sites[i].Source.StartLine, sites[i].Source.StartColumn)
		right := fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%09d:%09d",
			sites[j].Application, sites[j].CallerName, sites[j].CodePath,
			sites[j].TargetName, sites[j].Source.StartLine, sites[j].Source.StartColumn)
		return left < right
	})
	encoded, err := json.Marshal(sites)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	counts := make(map[string]int)
	applicationsByName := make(map[string]map[string]bool)
	currentMatches := 0
	currentOwnerFailures := 0
	modelAssociations := 0
	modelNewAssociations := 0
	modelApplications := make(map[string]bool)
	modelApplicationsByName := make(map[string]map[string]bool)
	deferredSites := make([]staticCallAssociationSite, 0)
	for _, site := range sites {
		counts[site.TargetName]++
		if applicationsByName[site.TargetName] == nil {
			applicationsByName[site.TargetName] = make(map[string]bool)
		}
		applicationsByName[site.TargetName][site.Application] = true
		for _, candidate := range site.Candidates {
			if candidate.CurrentSourceMatch {
				currentMatches++
				if !candidate.CurrentOwnerGate &&
					candidate.TargetFunction != semanticabi.NoIndex {
					currentOwnerFailures++
				}
			}
		}
		decision := modelStaticCallAssociation(site)
		if decision.Matched {
			modelAssociations++
			modelApplications[site.Application] = true
			if modelApplicationsByName[site.TargetName] == nil {
				modelApplicationsByName[site.TargetName] = make(map[string]bool)
			}
			modelApplicationsByName[site.TargetName][site.Application] = true
			if !decision.CurrentOwnerGate {
				modelNewAssociations++
			}
		} else {
			deferredSites = append(deferredSites, site)
		}
	}
	t.Logf(
		"sites=%d args=%d/%d_apps with_capacity=%d/%d_apps current_source_matches=%d encoded_bytes=%d sha256=%s",
		len(sites),
		counts["args"], len(applicationsByName["args"]),
		counts["with_capacity"], len(applicationsByName["with_capacity"]),
		currentMatches,
		len(encoded),
		hex.EncodeToString(digest[:]),
	)
	const wantSHA256 = "293a4178cc9b12ba501b1ec66edba8361d66a2ad6bf51043e70404b41baa0625"
	if len(sites) != 23 || counts["args"] != 8 ||
		len(applicationsByName["args"]) != 8 || counts["with_capacity"] != 15 ||
		len(applicationsByName["with_capacity"]) != 5 || currentMatches != 23 ||
		currentOwnerFailures != 18 || len(encoded) != 32686 ||
		hex.EncodeToString(digest[:]) != wantSHA256 {
		t.Fatalf("static call inventory drifted")
	}
	if modelAssociations != 20 || modelNewAssociations != 18 ||
		len(modelApplications) != 8 || len(modelApplicationsByName["args"]) != 8 ||
		len(modelApplicationsByName["with_capacity"]) != 5 || len(deferredSites) != 3 {
		t.Fatalf(
			"association projection drifted: associations=%d new=%d apps=%d by_name=%v deferred=%+v",
			modelAssociations, modelNewAssociations, len(modelApplications),
			modelApplicationsByName, deferredSites,
		)
	}
	for _, site := range deferredSites {
		if len(site.Candidates) == 0 ||
			modelStaticCallAssociation(site).Reason != "incompatible_call_kind" {
			t.Fatalf("unexpected deferred site: %+v", site)
		}
	}
	t.Logf(
		"model_associations=%d newly_associated=%d applications=%d deferred_builtin_dispositions=%d",
		modelAssociations, modelNewAssociations, len(modelApplications), len(deferredSites),
	)
}

func staticCallAssociationFunctionClosure(program *semanticabi.ProgramImage) map[uint32]bool {
	closure := make(map[uint32]bool)
	for index, function := range program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable != 0 {
			closure[uint32(index)] = true
		}
	}
	for changed := true; changed; {
		changed = false
		for _, call := range program.Calls {
			if !closure[call.Caller] ||
				call.Flags&semanticabi.ProgramCallDynamic != 0 ||
				call.TargetFunction == semanticabi.NoIndex ||
				int(call.TargetFunction) >= len(program.Functions) ||
				closure[call.TargetFunction] {
				continue
			}
			closure[call.TargetFunction] = true
			changed = true
		}
	}
	return closure
}

type staticCallAssociationDecision struct {
	Matched          bool
	Function         uint32
	CurrentOwnerGate bool
	Reason           string
}

func modelStaticCallAssociation(site staticCallAssociationSite) staticCallAssociationDecision {
	if site.Source.File == "" {
		return staticCallAssociationDecision{Function: semanticabi.NoIndex, Reason: "missing_source"}
	}
	if site.TargetFlags != 0 {
		return staticCallAssociationDecision{Function: semanticabi.NoIndex, Reason: "unsupported_target_flags"}
	}
	matchedSource := false
	matchedKind := false
	found := semanticabi.NoIndex
	currentOwnerGate := true
	for _, candidate := range site.Candidates {
		if candidate.Source.File == "" || candidate.Source != site.Source {
			continue
		}
		matchedSource = true
		if candidate.Flags&semanticabi.ProgramCallDynamic != 0 {
			return staticCallAssociationDecision{Function: semanticabi.NoIndex, Reason: "dynamic_call"}
		}
		if candidate.Kind != site.TargetKind {
			continue
		}
		matchedKind = true
		if candidate.Name != site.TargetName ||
			!staticCallAssociationArityMatches(site, candidate) ||
			!staticCallAssociationOwnerMatches(site.TargetOwner, candidate.Owner) ||
			!staticCallAssociationPackageMatches(site, candidate) ||
			candidate.TargetFunction == semanticabi.NoIndex ||
			candidate.TargetName != site.TargetName ||
			candidate.TargetParameterCount != candidate.Arity {
			continue
		}
		if found != semanticabi.NoIndex && found != candidate.TargetFunction {
			return staticCallAssociationDecision{Function: semanticabi.NoIndex, Reason: "ambiguous_callable"}
		}
		found = candidate.TargetFunction
		currentOwnerGate = candidate.CurrentOwnerGate
	}
	if found != semanticabi.NoIndex {
		return staticCallAssociationDecision{
			Matched: true, Function: found,
			CurrentOwnerGate: currentOwnerGate, Reason: "exact_callable_identity",
		}
	}
	reason := "incompatible_callable_identity"
	if !matchedSource {
		reason = "source_mismatch"
	} else if !matchedKind {
		reason = "incompatible_call_kind"
	}
	return staticCallAssociationDecision{Function: semanticabi.NoIndex, Reason: reason}
}

func staticCallAssociationArityMatches(
	site staticCallAssociationSite,
	candidate staticCallAssociationCandidate,
) bool {
	if candidate.Arity == site.TargetArity {
		return true
	}
	return site.TargetKind == uint32(semanticabi.CallTargetMember) &&
		candidate.Arity+1 == site.TargetArity
}

func staticCallAssociationOwnerMatches(imageOwner, selectedOwner string) bool {
	imageOwner = associationBaseType(imageOwner)
	selectedOwner = associationBaseType(selectedOwner)
	imageConcrete := imageOwner != "" && imageOwner != "dynamic"
	selectedConcrete := selectedOwner != "" && selectedOwner != "dynamic"
	if imageConcrete != selectedConcrete {
		return false
	}
	return !imageConcrete || imageOwner == selectedOwner
}

func staticCallAssociationPackageMatches(
	site staticCallAssociationSite,
	candidate staticCallAssociationCandidate,
) bool {
	switch semanticabi.CallTargetKind(site.TargetKind) {
	case semanticabi.CallTargetImported:
		return site.TargetPackage != "" &&
			site.TargetPackage == candidate.Package &&
			candidate.Package == candidate.TargetPackage
	case semanticabi.CallTargetLocal:
		return site.ImagePackage != "" &&
			site.ImagePackage == candidate.Package &&
			candidate.Package == candidate.TargetPackage
	case semanticabi.CallTargetMember:
		return candidate.TargetPackage != ""
	default:
		return false
	}
}

func TestStaticCallAssociationModelFailsClosedWithoutObservedNames(t *testing.T) {
	source := staticCallAssociationSource{File: "arbitrary.able", StartLine: 7, StartColumn: 3, EndLine: 7, EndColumn: 22}
	base := staticCallAssociationSite{
		ImagePackage: "caller.pkg", TargetKind: uint32(semanticabi.CallTargetImported),
		TargetPackage: "provider.pkg", TargetOwner: "Carrier<T>",
		TargetName: "arbitrary_operation", TargetArity: 2, Source: source,
		Candidates: []staticCallAssociationCandidate{{
			Kind: uint32(semanticabi.CallTargetImported), Package: "provider.pkg",
			Owner: "Carrier<U>", Name: "arbitrary_operation", Arity: 2,
			TargetFunction: 17, TargetName: "arbitrary_operation",
			TargetQualifiedName: "NativeCarrier<V>.arbitrary_operation",
			TargetPackage:       "provider.pkg", TargetParameterCount: 2,
			Source: source, CurrentSourceMatch: true,
		}},
	}
	if decision := modelStaticCallAssociation(base); !decision.Matched || decision.Function != 17 {
		t.Fatalf("name-independent exact association failed: %+v", decision)
	}
	member := base
	member.TargetKind = uint32(semanticabi.CallTargetMember)
	member.TargetPackage = ""
	member.TargetOwner = "dynamic"
	member.TargetArity = 3
	member.Candidates = append([]staticCallAssociationCandidate(nil), base.Candidates...)
	member.Candidates[0].Kind = uint32(semanticabi.CallTargetMember)
	member.Candidates[0].Package = ""
	member.Candidates[0].Owner = "dynamic"
	member.Candidates[0].TargetPackage = "application.pkg"
	if decision := modelStaticCallAssociation(member); !decision.Matched {
		t.Fatalf("statically selected member association failed: %+v", decision)
	}

	tests := []struct {
		name   string
		mutate func(*staticCallAssociationSite)
		reason string
	}{
		{name: "missing source", mutate: func(site *staticCallAssociationSite) { site.Source.File = "" }, reason: "missing_source"},
		{name: "source mismatch", mutate: func(site *staticCallAssociationSite) { site.Candidates[0].Source.StartLine++ }, reason: "source_mismatch"},
		{name: "dynamic", mutate: func(site *staticCallAssociationSite) { site.Candidates[0].Flags |= semanticabi.ProgramCallDynamic }, reason: "dynamic_call"},
		{name: "call kind", mutate: func(site *staticCallAssociationSite) { site.Candidates[0].Kind = uint32(semanticabi.CallTargetBuiltin) }, reason: "incompatible_call_kind"},
		{name: "package", mutate: func(site *staticCallAssociationSite) { site.Candidates[0].TargetPackage = "other.pkg" }, reason: "incompatible_callable_identity"},
		{name: "nominal owner", mutate: func(site *staticCallAssociationSite) { site.Candidates[0].Owner = "OtherCarrier<T>" }, reason: "incompatible_callable_identity"},
		{name: "arity", mutate: func(site *staticCallAssociationSite) { site.Candidates[0].Arity++ }, reason: "incompatible_callable_identity"},
		{name: "callable name", mutate: func(site *staticCallAssociationSite) { site.Candidates[0].TargetName = "different_operation" }, reason: "incompatible_callable_identity"},
		{name: "missing callable", mutate: func(site *staticCallAssociationSite) { site.Candidates[0].TargetFunction = semanticabi.NoIndex }, reason: "incompatible_callable_identity"},
		{name: "target flags", mutate: func(site *staticCallAssociationSite) { site.TargetFlags = semanticabi.CallTargetIndexGet }, reason: "unsupported_target_flags"},
		{name: "ambiguous", mutate: func(site *staticCallAssociationSite) {
			other := site.Candidates[0]
			other.TargetFunction++
			site.Candidates = append(site.Candidates, other)
		}, reason: "ambiguous_callable"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			site := base
			site.Candidates = append([]staticCallAssociationCandidate(nil), base.Candidates...)
			test.mutate(&site)
			decision := modelStaticCallAssociation(site)
			if decision.Matched || decision.Reason != test.reason {
				t.Fatalf("got %+v, want rejection %s", decision, test.reason)
			}
		})
	}
}

func collectStaticCallAssociationSites(
	t *testing.T,
	program *semanticabi.ProgramImage,
	application string,
	caller uint32,
	path string,
	encoded []byte,
	sites *[]staticCallAssociationSite,
) {
	t.Helper()
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		t.Fatalf("%s %s decode: %v", application, path, err)
	}
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpInvoke || len(instruction.Operands) < 3 ||
			int(instruction.Operands[1]) >= len(image.CallTargets) {
			continue
		}
		targetIndex := instruction.Operands[1]
		target := image.CallTargets[targetIndex]
		name := imageSymbol(image, target.Name)
		if name != "args" && name != "with_capacity" {
			continue
		}
		source := imageSource(image, instruction.Source)
		site := staticCallAssociationSite{
			Application: application, Caller: caller,
			CallerName:       programSymbol(program, program.Functions[caller].QualifiedName),
			CallerPackage:    programSymbol(program, program.Functions[caller].Package),
			CodePath:         path,
			ImagePackage:     imagePackage(image),
			TargetIndex:      targetIndex,
			TargetKind:       uint32(target.Kind),
			TargetPackage:    imageSymbol(image, target.PackageName),
			TargetOwner:      imageType(image, target.OwnerType),
			TargetName:       name,
			TargetArity:      target.Arity,
			TargetReturnType: imageType(image, target.ReturnType),
			TargetFlags:      target.Flags,
			Source:           source,
		}
		for _, call := range program.Calls {
			if call.Caller != caller || programSymbol(program, call.Name) != name {
				continue
			}
			candidate := staticCallAssociationCandidate{
				Kind:           uint32(call.Kind),
				Package:        programSymbol(program, call.PackageName),
				Owner:          programType(program, call.OwnerType),
				Name:           programSymbol(program, call.Name),
				Arity:          call.Arity,
				Flags:          call.Flags,
				TargetFunction: call.TargetFunction,
				Source:         programSource(program, call.Source),
			}
			if call.TargetFunction != semanticabi.NoIndex &&
				int(call.TargetFunction) < len(program.Functions) {
				function := program.Functions[call.TargetFunction]
				candidate.TargetQualifiedName = programSymbol(program, function.QualifiedName)
				candidate.TargetPackage = programSymbol(program, function.Package)
				candidate.TargetName = programSymbol(program, function.Name)
				candidate.TargetParameterCount = function.ParameterCount
			}
			candidate.CurrentSourceMatch = associationSourceMatches(source, candidate.Source, target.Flags)
			candidate.CurrentOwnerGate, candidate.CurrentImageOwner,
				candidate.CurrentSelectedOwner, candidate.CurrentQualifiedOwner =
				associationCurrentOwnerGate(program, site.TargetOwner, name, candidate)
			site.Candidates = append(site.Candidates, candidate)
		}
		*sites = append(*sites, site)
	}
	for index, closure := range image.Closures {
		collectStaticCallAssociationSites(
			t, program, application, caller,
			fmt.Sprintf("%s/closure:%d", path, index), closure, sites,
		)
	}
	for index, callable := range image.Callables {
		collectStaticCallAssociationSites(
			t, program, application, caller,
			fmt.Sprintf("%s/callable:%d", path, index), callable.Code, sites,
		)
	}
}

func associationSourceMatches(
	image staticCallAssociationSource,
	program staticCallAssociationSource,
	targetFlags uint32,
) bool {
	if image.File == "" || program.File == "" {
		return true
	}
	if image.File != program.File {
		return false
	}
	if image == program {
		return true
	}
	return targetFlags&semanticabi.CallTargetIndexGet != 0 &&
		sourceAssociationContains(image, program)
}

func sourceAssociationContains(outer, inner staticCallAssociationSource) bool {
	startsBefore := outer.StartLine < inner.StartLine ||
		(outer.StartLine == inner.StartLine && outer.StartColumn <= inner.StartColumn)
	endsAfter := outer.EndLine > inner.EndLine ||
		(outer.EndLine == inner.EndLine && outer.EndColumn >= inner.EndColumn)
	return startsBefore && endsAfter
}

func imagePackage(image *semanticabi.Image) string {
	if len(image.Packages) == 0 {
		return ""
	}
	return imageSymbol(image, image.Packages[0].Name)
}

func imageSymbol(image *semanticabi.Image, index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(image.Strings) {
		return ""
	}
	return image.Strings[index]
}

func imageType(image *semanticabi.Image, index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(image.Types) {
		return ""
	}
	return imageSymbol(image, image.Types[index].Name)
}

func imageSource(image *semanticabi.Image, index uint32) staticCallAssociationSource {
	if index == semanticabi.NoIndex || int(index) >= len(image.Sources) {
		return staticCallAssociationSource{}
	}
	source := image.Sources[index]
	return staticCallAssociationSource{
		File:      imageSymbol(image, source.File),
		StartLine: source.StartLine, StartColumn: source.StartColumn,
		EndLine: source.EndLine, EndColumn: source.EndColumn,
	}
}

func programSymbol(program *semanticabi.ProgramImage, index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(program.Strings) {
		return ""
	}
	return program.Strings[index]
}

func programType(program *semanticabi.ProgramImage, index uint32) string {
	if index == semanticabi.NoIndex || int(index) >= len(program.Types) {
		return ""
	}
	return programSymbol(program, program.Types[index].Name)
}

func programSource(program *semanticabi.ProgramImage, index uint32) staticCallAssociationSource {
	if index == semanticabi.NoIndex || int(index) >= len(program.Sources) {
		return staticCallAssociationSource{}
	}
	source := program.Sources[index]
	return staticCallAssociationSource{
		File:      programSymbol(program, source.File),
		StartLine: source.StartLine, StartColumn: source.StartColumn,
		EndLine: source.EndLine, EndColumn: source.EndColumn,
	}
}

func associationBaseType(name string) string {
	name = strings.TrimSpace(name)
	if index := strings.IndexByte(name, '<'); index >= 0 {
		name = name[:index]
	}
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		name = name[index+1:]
	}
	return name
}

func associationCurrentOwnerGate(
	program *semanticabi.ProgramImage,
	imageOwner string,
	name string,
	candidate staticCallAssociationCandidate,
) (bool, string, string, string) {
	owner := associationNormalizeProgramOwner(program, associationBaseType(imageOwner))
	selected := associationNormalizeProgramOwner(program, associationBaseType(candidate.Owner))
	qualified := associationBaseType(strings.TrimSuffix(
		candidate.TargetQualifiedName,
		"."+name,
	))
	if owner == "" || owner == "dynamic" || candidate.TargetFunction == semanticabi.NoIndex {
		return true, owner, selected, qualified
	}
	if selected != "" && selected != "dynamic" {
		return owner == selected && strings.Contains(qualified, selected), owner, selected, qualified
	}
	return strings.Contains(qualified, owner), owner, selected, qualified
}

func associationNormalizeProgramOwner(program *semanticabi.ProgramImage, name string) string {
	name = associationBaseType(name)
	seen := make(map[string]bool)
	for name != "" && !seen[name] {
		seen[name] = true
		next := ""
		for _, definition := range program.Definitions {
			if definition.Kind != semanticabi.ProgramDefinitionTypeAlias ||
				definition.TargetType == semanticabi.NoIndex ||
				associationBaseType(programSymbol(program, definition.Name)) != name {
				continue
			}
			candidate := associationBaseType(programType(program, definition.TargetType))
			if next != "" && next != candidate {
				return name
			}
			next = candidate
		}
		if next == "" || next == name {
			break
		}
		name = next
	}
	return name
}
