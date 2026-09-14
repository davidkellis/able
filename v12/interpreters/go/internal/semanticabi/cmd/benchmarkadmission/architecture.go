package main

import (
	"fmt"
	"sort"
	"strings"

	"able/interpreter-go/internal/semanticabi"
)

func collectBoundaries(
	program *semanticabi.ProgramImage,
	programArgs []string,
	baselineExecutorError string,
	currentExecutorError string,
	baseline []semanticabi.ProgramFeatureSupport,
	current []semanticabi.ProgramFeatureSupport,
) []boundary {
	byKey := make(map[string]*boundary)
	add := func(kind, name, owner string, blocksBaseline, blocksCurrent bool) {
		key := kind + "\x00" + name
		if existing := byKey[key]; existing != nil {
			existing.Occurrences++
			existing.BlocksBaseline = existing.BlocksBaseline || blocksBaseline
			existing.BlocksCurrent = existing.BlocksCurrent || blocksCurrent
			return
		}
		byKey[key] = &boundary{
			Kind: kind, Name: name, Owner: owner, Occurrences: 1,
			BlocksBaseline: blocksBaseline, BlocksCurrent: blocksCurrent,
		}
	}
	for _, function := range program.Functions {
		if function.Flags&semanticabi.ProgramFunctionReachable == 0 ||
			function.Flags&semanticabi.ProgramFunctionModeMask != semanticabi.ProgramFunctionPreflightOnly {
			continue
		}
		add(
			"preflight-function", program.Strings[function.QualifiedName],
			"residual-flow-lowering", true, true,
		)
	}
	for index, initializer := range program.Initializers {
		if initializer.Flags != semanticabi.ProgramFunctionPreflightOnly {
			continue
		}
		add(
			"preflight-initializer", fmt.Sprintf("initializer:%d", index),
			"residual-flow-lowering", true, true,
		)
	}
	for _, feature := range program.Features {
		if feature.Flags&semanticabi.ProgramFeatureRequired == 0 {
			continue
		}
		name := program.Strings[feature.Name]
		baselineSupported := supportsFeature(baseline, feature.Kind, name)
		currentSupported := supportsFeature(current, feature.Kind, name)
		add(
			featureKindName(feature.Kind), name,
			featureOwner(feature.Kind, name, currentSupported),
			!baselineSupported, !currentSupported,
		)
	}
	for _, constraint := range program.Constraints {
		if program.Functions[constraint.OwnerFunction].Flags&semanticabi.ProgramFunctionReachable == 0 ||
			constraint.Flags&semanticabi.ProgramConstraintResolved != 0 {
			continue
		}
		name := program.Strings[program.GenericParameters[constraint.GenericParameter].Name] + ":" +
			program.Strings[program.Types[constraint.InterfaceType].Name]
		add("unresolved-constraint", name, "unresolved-generic-constraints", true, true)
	}
	if len(programArgs) > 0 {
		add(
			"selection-boundary", "program-arguments", "program-argument-services",
			true, false,
		)
	}
	if baselineExecutorError != "" {
		add(
			"executor-preflight", baselineExecutorError,
			executorBoundaryOwner(baselineExecutorError), true, false,
		)
	}
	if currentExecutorError != "" {
		add(
			"executor-preflight", currentExecutorError,
			executorBoundaryOwner(currentExecutorError), false, true,
		)
	}
	result := make([]boundary, 0, len(byKey))
	for _, current := range byKey {
		result = append(result, *current)
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].BlocksCurrent != result[j].BlocksCurrent {
			return result[i].BlocksCurrent
		}
		if result[i].Owner != result[j].Owner {
			return result[i].Owner < result[j].Owner
		}
		if result[i].Kind != result[j].Kind {
			return result[i].Kind < result[j].Kind
		}
		return result[i].Name < result[j].Name
	})
	return result
}

func executorBoundaryOwner(message string) string {
	const unresolved = "unresolved call target "
	if offset := strings.LastIndex(message, unresolved); offset >= 0 {
		target := strings.TrimSpace(message[offset+len(unresolved):])
		if fields := strings.Fields(target); len(fields) > 0 {
			target = fields[0]
		}
		switch target {
		case "__able_os_args/0":
			return "program-argument-services"
		case "__able_channel_await_try_recv/2":
			return "semantic-channel-await-service"
		case "__able_mutex_await_lock/2":
			return "semantic-mutex-await-service"
		case "__able_String_from_builtin/1":
			return "semantic-string-native-construction"
		case "__able_f64_sqrt/1":
			return "semantic-primitive-native-calls"
		case "__able_hash_map_set/3":
			return "named-container-native-call"
		default:
			return "semantic-static-call-resolution:" + target
		}
	}
	switch {
	case strings.Contains(message, "unsupported"):
		return "semantic-executor-operation-support"
	default:
		return "semantic-executor-preparation"
	}
}

func supportsFeature(
	supported []semanticabi.ProgramFeatureSupport,
	kind semanticabi.ProgramFeatureKind,
	name string,
) bool {
	for _, current := range supported {
		if current.Kind == kind && (current.Name == name || current.Name == "") {
			return true
		}
	}
	return false
}

func featureKindName(kind semanticabi.ProgramFeatureKind) string {
	switch kind {
	case semanticabi.ProgramFeatureHostEffect:
		return "host-effect"
	case semanticabi.ProgramFeatureDynamic:
		return "dynamic-call"
	case semanticabi.ProgramFeatureExtern:
		return "extern-call"
	case semanticabi.ProgramFeatureConcurrency:
		return "concurrency-effect"
	default:
		return fmt.Sprintf("feature-%d", kind)
	}
}

func featureOwner(kind semanticabi.ProgramFeatureKind, name string, supported bool) string {
	if supported {
		if kind == semanticabi.ProgramFeatureConcurrency {
			return "retained-structured-concurrency"
		}
		return "retained-scalar-host-effects"
	}
	switch {
	case strings.HasPrefix(name, "fs_"):
		return "structured-filesystem-effects"
	case strings.HasPrefix(name, "io_"):
		return "structured-io-effects"
	case strings.HasPrefix(name, "bigint_native_"):
		return "structured-bigint-effects"
	}
	switch kind {
	case semanticabi.ProgramFeatureDynamic:
		return "dynamic-call-dispatch"
	case semanticabi.ProgramFeatureExtern:
		return "structured-extern-effects"
	case semanticabi.ProgramFeatureHostEffect:
		return "structured-host-effects"
	case semanticabi.ProgramFeatureConcurrency:
		return "structured-concurrency-effects"
	default:
		return "unknown-program-feature"
	}
}

func architectureOwners(applications []application) []ownerProjection {
	blocking := make(map[string]map[string]bool)
	projected := make(map[string]map[string]bool)
	retainedAdmissions := make([]string, 0)
	for _, entry := range applications {
		if entry.AuditError != "" {
			continue
		}
		if entry.SelectionAdmitted && !entry.BaselineSelectionAdmitted {
			retainedAdmissions = append(retainedAdmissions, entry.Name)
		}
		if entry.SelectionAdmitted {
			continue
		}
		owners := make(map[string]bool)
		for _, boundary := range entry.Boundaries {
			if !boundary.BlocksCurrent {
				continue
			}
			owners[boundary.Owner] = true
			if blocking[boundary.Owner] == nil {
				blocking[boundary.Owner] = make(map[string]bool)
			}
			blocking[boundary.Owner][entry.Name] = true
		}
		if len(owners) == 1 {
			for owner := range owners {
				if projected[owner] == nil {
					projected[owner] = make(map[string]bool)
				}
				projected[owner][entry.Name] = true
			}
		}
	}
	sort.Strings(retainedAdmissions)
	result := make([]ownerProjection, 0, len(blocking)+1)
	if len(retainedAdmissions) > 0 {
		result = append(result, ownerProjection{
			Owner: "retained-structured-concurrency", Retained: true,
			ProjectedAdmissions: retainedAdmissions,
			QualifiesBroadGate:  len(retainedAdmissions) >= 3,
		})
	}
	for owner, names := range blocking {
		blockingNames := sortedSet(names)
		projectedNames := sortedSet(projected[owner])
		candidate := generalRuleCandidate(owner)
		result = append(result, ownerProjection{
			Owner: owner, GeneralRuleCandidate: candidate,
			BlockingApplications: blockingNames,
			ProjectedAdmissions:  projectedNames,
			QualifiesBroadGate:   candidate && len(projectedNames) >= 3,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Retained != result[j].Retained {
			return result[i].Retained
		}
		if len(result[i].ProjectedAdmissions) != len(result[j].ProjectedAdmissions) {
			return len(result[i].ProjectedAdmissions) > len(result[j].ProjectedAdmissions)
		}
		if len(result[i].BlockingApplications) != len(result[j].BlockingApplications) {
			return len(result[i].BlockingApplications) > len(result[j].BlockingApplications)
		}
		return result[i].Owner < result[j].Owner
	})
	return result
}

func sortedSet(values map[string]bool) []string {
	if len(values) == 0 {
		return nil
	}
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func generalRuleCandidate(owner string) bool {
	switch owner {
	case "structured-filesystem-effects", "structured-io-effects",
		"structured-bigint-effects", "structured-extern-effects",
		"structured-host-effects", "structured-concurrency-effects",
		"program-argument-services", "semantic-channel-await-service",
		"semantic-mutex-await-service", "semantic-string-native-construction",
		"semantic-primitive-native-calls", "semantic-executor-operation-support":
		return true
	default:
		return false
	}
}

func hasQualifiedCandidate(owners []ownerProjection) bool {
	for _, owner := range owners {
		if !owner.Retained && owner.QualifiesBroadGate {
			return true
		}
	}
	return false
}
