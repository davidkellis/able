package semanticabi

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

func ValidateProgram(program *ProgramImage) error {
	if program == nil {
		return fmt.Errorf("semanticabi: nil program image")
	}
	if program.Header.FormatVersion != ProgramFormatVersion {
		return fmt.Errorf("semanticabi: unsupported program format %d", program.Header.FormatVersion)
	}
	if program.Header.SemanticIdentity != ManifestIdentity {
		return fmt.Errorf("semanticabi: program semantic identity mismatch")
	}
	if program.Header.ProgramID == 0 {
		return fmt.Errorf("semanticabi: program id zero is invalid")
	}
	for index, value := range program.Strings {
		if strings.IndexByte(value, 0) >= 0 {
			return fmt.Errorf("semanticabi: program string %d contains NUL", index)
		}
	}
	for index, record := range program.Types {
		if err := validateIndex("program type name", index, record.Name, len(program.Strings)); err != nil {
			return err
		}
	}
	for index, record := range program.Sources {
		if err := validateIndex("program source file", index, record.File, len(program.Strings)); err != nil {
			return err
		}
		if record.Callsite != NoIndex && int(record.Callsite) >= len(program.Sources) {
			return fmt.Errorf("semanticabi: program source %d callsite %d out of range", index, record.Callsite)
		}
		if record.EndLine < record.StartLine ||
			record.EndLine == record.StartLine && record.EndColumn < record.StartColumn {
			return fmt.Errorf("semanticabi: program source %d has reversed span", index)
		}
	}
	for index, record := range program.Imports {
		if err := validateIndex("program import path", index, record.Path, len(program.Strings)); err != nil {
			return err
		}
		if err := validateIndex("program import qualifier", index, record.Qualifier, len(program.Strings)); err != nil {
			return err
		}
		if record.ImportedName != NoIndex {
			if err := validateIndex("program import name", index, record.ImportedName, len(program.Strings)); err != nil {
				return err
			}
		}
	}
	for index, record := range program.Definitions {
		if record.Kind < ProgramDefinitionStruct || record.Kind > ProgramDefinitionFunctionSignature {
			return fmt.Errorf("semanticabi: program definition %d has invalid kind %d", index, record.Kind)
		}
		if err := validateProgramNamedSource(program, "definition", index, record.Package, record.Name, record.Source); err != nil {
			return err
		}
		if record.TargetType != NoIndex && int(record.TargetType) >= len(program.Types) {
			return fmt.Errorf("semanticabi: program definition %d target type %d out of range", index, record.TargetType)
		}
		if err := validateRange("program definition member", index, record.MemberStart, record.MemberCount, len(program.DefinitionMembers)); err != nil {
			return err
		}
	}
	for index, record := range program.DefinitionMembers {
		if record.Kind < ProgramDefinitionMemberField || record.Kind > ProgramDefinitionMemberConstraint {
			return fmt.Errorf("semanticabi: program definition member %d has invalid kind %d", index, record.Kind)
		}
		if record.Name != NoIndex && int(record.Name) >= len(program.Strings) {
			return fmt.Errorf("semanticabi: program definition member %d name %d out of range", index, record.Name)
		}
		if record.Type != NoIndex && int(record.Type) >= len(program.Types) {
			return fmt.Errorf("semanticabi: program definition member %d type %d out of range", index, record.Type)
		}
		if record.Definition != NoIndex && int(record.Definition) >= len(program.Definitions) {
			return fmt.Errorf("semanticabi: program definition member %d definition %d out of range", index, record.Definition)
		}
		if record.Function != NoIndex && int(record.Function) >= len(program.Functions) {
			return fmt.Errorf("semanticabi: program definition member %d function %d out of range", index, record.Function)
		}
		if int(record.Source) >= len(program.Sources) {
			return fmt.Errorf("semanticabi: program definition member %d source %d out of range", index, record.Source)
		}
	}
	for index, record := range program.Functions {
		if err := validateProgramFunction(program, index, record); err != nil {
			return err
		}
	}
	for index, parameter := range program.Parameters {
		if int(parameter.Name) >= len(program.Strings) || int(parameter.Type) >= len(program.Types) {
			return fmt.Errorf("semanticabi: program parameter %d name or type out of range", index)
		}
	}
	if err := validateProgramConstraints(program); err != nil {
		return err
	}
	for index, global := range program.Globals {
		if err := validateProgramNamedSource(program, "global", index, global.Package, global.Name, global.Source); err != nil {
			return err
		}
		if int(global.Type) >= len(program.Types) {
			return fmt.Errorf("semanticabi: program global %d type %d out of range", index, global.Type)
		}
		if int(global.Initializer) >= len(program.Initializers) {
			return fmt.Errorf("semanticabi: program global %d initializer %d out of range", index, global.Initializer)
		}
	}
	for index, initializer := range program.Initializers {
		if err := validateProgramInitializer(program, index, initializer); err != nil {
			return err
		}
	}
	for index, record := range program.Capabilities {
		if err := validateIndex("program capability name", index, record.Name, len(program.Strings)); err != nil {
			return err
		}
		if record.EffectKind < ProgramEffectNativeCall || record.EffectKind > ProgramEffectCancellation {
			return fmt.Errorf("semanticabi: program capability %d has invalid effect kind %d", index, record.EffectKind)
		}
	}
	for index, record := range program.Calls {
		if err := validateProgramCall(program, index, record); err != nil {
			return err
		}
	}
	if err := validateProgramFeatures(program); err != nil {
		return err
	}
	if err := validateProgramUpcasts(program); err != nil {
		return err
	}
	return validateCapabilityFeatures(program)
}

func validateProgramNamedSource(program *ProgramImage, label string, index int, pkg, name, source uint32) error {
	if int(pkg) >= len(program.Strings) {
		return fmt.Errorf("semanticabi: program %s %d package %d out of range", label, index, pkg)
	}
	if int(name) >= len(program.Strings) {
		return fmt.Errorf("semanticabi: program %s %d name %d out of range", label, index, name)
	}
	if int(source) >= len(program.Sources) {
		return fmt.Errorf("semanticabi: program %s %d source %d out of range", label, index, source)
	}
	return nil
}

func validateProgramFunction(program *ProgramImage, index int, record ProgramFunction) error {
	if err := validateProgramNamedSource(program, "function", index, record.Package, record.Name, record.Source); err != nil {
		return err
	}
	if int(record.QualifiedName) >= len(program.Strings) {
		return fmt.Errorf("semanticabi: program function %d qualified name %d out of range", index, record.QualifiedName)
	}
	if int(record.ReturnType) >= len(program.Types) {
		return fmt.Errorf("semanticabi: program function %d return type %d out of range", index, record.ReturnType)
	}
	if err := validateRange("program function parameter", index, record.ParameterStart, record.ParameterCount, len(program.Parameters)); err != nil {
		return err
	}
	mode := record.Flags & ProgramFunctionModeMask
	if record.Flags&^ProgramFunctionKnownFlags != 0 ||
		mode != ProgramFunctionFlowValidated && mode != ProgramFunctionPreflightOnly {
		return fmt.Errorf("semanticabi: program function %d has invalid flags %d", index, record.Flags)
	}
	identity := sha256.Sum256(record.Code)
	if identity != record.CodeIdentity {
		return fmt.Errorf("semanticabi: program function %d code identity mismatch", index)
	}
	code, err := Decode(record.Code)
	if err != nil {
		return fmt.Errorf("semanticabi: program function %d code: %w", index, err)
	}
	if code.Header.ProgramID != program.Header.ProgramID || len(code.Functions) != 1 {
		return fmt.Errorf("semanticabi: program function %d code has wrong program or function count", index)
	}
	codeFunction := code.Functions[0]
	if code.Strings[codeFunction.Name] != program.Strings[record.Name] {
		return fmt.Errorf("semanticabi: program function %d code name mismatch", index)
	}
	flow := codeFunction.Flags&FunctionFlagFlowValidated != 0
	if flow != (mode == ProgramFunctionFlowValidated) {
		return fmt.Errorf("semanticabi: program function %d flow flag mismatch", index)
	}
	return nil
}

func validateProgramInitializer(program *ProgramImage, index int, record ProgramInitializer) error {
	if int(record.Package) >= len(program.Strings) || int(record.Source) >= len(program.Sources) {
		return fmt.Errorf("semanticabi: program initializer %d package or source out of range", index)
	}
	if record.Global != NoIndex && int(record.Global) >= len(program.Globals) {
		return fmt.Errorf("semanticabi: program initializer %d global %d out of range", index, record.Global)
	}
	if record.Flags != ProgramFunctionFlowValidated && record.Flags != ProgramFunctionPreflightOnly {
		return fmt.Errorf("semanticabi: program initializer %d has invalid flags %d", index, record.Flags)
	}
	identity := sha256.Sum256(record.Code)
	if identity != record.CodeIdentity {
		return fmt.Errorf("semanticabi: program initializer %d code identity mismatch", index)
	}
	code, err := Decode(record.Code)
	if err != nil {
		return fmt.Errorf("semanticabi: program initializer %d code: %w", index, err)
	}
	if code.Header.ProgramID != program.Header.ProgramID || len(code.Functions) != 1 {
		return fmt.Errorf("semanticabi: program initializer %d code has wrong program or function count", index)
	}
	flow := code.Functions[0].Flags&FunctionFlagFlowValidated != 0
	if flow != (record.Flags == ProgramFunctionFlowValidated) {
		return fmt.Errorf("semanticabi: program initializer %d flow flag mismatch", index)
	}
	return nil
}

func validateProgramCall(program *ProgramImage, index int, record ProgramCall) error {
	functionCaller := record.Caller != NoIndex
	initializerCaller := record.CallerInitializer != NoIndex
	if functionCaller == initializerCaller {
		return fmt.Errorf("semanticabi: program call %d must have exactly one caller", index)
	}
	if functionCaller && int(record.Caller) >= len(program.Functions) {
		return fmt.Errorf("semanticabi: program call %d function caller out of range", index)
	}
	if initializerCaller && int(record.CallerInitializer) >= len(program.Initializers) {
		return fmt.Errorf("semanticabi: program call %d initializer caller out of range", index)
	}
	if int(record.Source) >= len(program.Sources) {
		return fmt.Errorf("semanticabi: program call %d source out of range", index)
	}
	if record.Kind < CallTargetLocal || record.Kind > CallTargetBuiltin {
		return fmt.Errorf("semanticabi: program call %d has invalid kind %d", index, record.Kind)
	}
	if record.PackageName != NoIndex && int(record.PackageName) >= len(program.Strings) {
		return fmt.Errorf("semanticabi: program call %d package %d out of range", index, record.PackageName)
	}
	if record.Name == NoIndex {
		return fmt.Errorf("semanticabi: program call %d has no name", index)
	}
	if int(record.Name) >= len(program.Strings) {
		return fmt.Errorf("semanticabi: program call %d name %d out of range", index, record.Name)
	}
	if record.OwnerType != NoIndex && int(record.OwnerType) >= len(program.Types) {
		return fmt.Errorf("semanticabi: program call %d owner type %d out of range", index, record.OwnerType)
	}
	if record.TargetFunction != NoIndex && int(record.TargetFunction) >= len(program.Functions) {
		return fmt.Errorf("semanticabi: program call %d target function %d out of range", index, record.TargetFunction)
	}
	if record.Kind == CallTargetLocal && record.TargetFunction == NoIndex {
		return fmt.Errorf("semanticabi: program local call %d is unresolved", index)
	}
	if record.Capability != NoIndex && int(record.Capability) >= len(program.Capabilities) {
		return fmt.Errorf("semanticabi: program call %d capability %d out of range", index, record.Capability)
	}
	if record.Flags&^ProgramCallKnownFlags != 0 {
		return fmt.Errorf("semanticabi: program call %d has invalid flags %d", index, record.Flags)
	}
	if record.Flags&ProgramCallIndexGet != 0 &&
		record.Flags&ProgramCallIndexSet != 0 {
		return fmt.Errorf("semanticabi: program call %d has multiple index modes", index)
	}
	if record.Flags&ProgramCallRangeInclusive != 0 &&
		record.Flags&ProgramCallRangeExclusive != 0 {
		return fmt.Errorf("semanticabi: program call %d has multiple range modes", index)
	}
	if record.Flags&ProgramCallDynamic != 0 &&
		(record.TargetFunction != NoIndex || record.Capability != NoIndex) {
		return fmt.Errorf("semanticabi: dynamic program call %d has a static disposition", index)
	}
	if record.Flags&ProgramCallInterfaceDispatch != 0 {
		if int(record.InterfaceDefinition) >= len(program.Definitions) ||
			program.Definitions[record.InterfaceDefinition].Kind !=
				ProgramDefinitionInterface {
			return fmt.Errorf(
				"semanticabi: program interface call %d has invalid interface",
				index,
			)
		}
		if record.InterfaceSourceType != NoIndex &&
			int(record.InterfaceSourceType) >= len(program.Types) {
			return fmt.Errorf(
				"semanticabi: program interface call %d source type is invalid",
				index,
			)
		}
		if record.InterfaceUpcastCount != 0 &&
			(record.InterfaceUpcast == NoIndex ||
				uint64(record.InterfaceUpcast)+
					uint64(record.InterfaceUpcastCount) >
					uint64(len(program.Upcasts))) {
			return fmt.Errorf(
				"semanticabi: program interface call %d upcast range is invalid",
				index,
			)
		}
		if record.TargetFunction != NoIndex ||
			record.Capability != NoIndex ||
			record.Flags&ProgramCallDynamic != 0 {
			return fmt.Errorf(
				"semanticabi: program interface call %d has conflicting disposition",
				index,
			)
		}
	}
	if record.Flags&ProgramCallInterfacePolymorphic != 0 &&
		record.Flags&ProgramCallInterfaceDispatch == 0 {
		return fmt.Errorf(
			"semanticabi: polymorphic interface call %d lacks interface dispatch",
			index,
		)
	}
	if record.Constraint != NoIndex {
		if int(record.Constraint) >= len(program.Constraints) {
			return fmt.Errorf("semanticabi: program call %d constraint is out of range", index)
		}
		constraint := program.Constraints[record.Constraint]
		if record.Flags&ProgramCallInterfacePolymorphic == 0 ||
			record.Caller != constraint.OwnerFunction ||
			record.InterfaceDefinition != constraint.InterfaceDefinition {
			return fmt.Errorf("semanticabi: program call %d constraint disposition is invalid", index)
		}
	} else if record.Flags&ProgramCallInterfacePolymorphic != 0 {
		return fmt.Errorf("semanticabi: polymorphic interface call %d lacks a constraint witness", index)
	}
	return nil
}

func validateProgramFeatures(program *ProgramImage) error {
	seen := make(map[string]bool, len(program.Features))
	for index, record := range program.Features {
		if record.Kind < ProgramFeatureHostEffect || record.Kind > ProgramFeatureConcurrency {
			return fmt.Errorf("semanticabi: program feature %d has invalid kind %d", index, record.Kind)
		}
		if int(record.Name) >= len(program.Strings) || int(record.Source) >= len(program.Sources) {
			return fmt.Errorf("semanticabi: program feature %d name or source out of range", index)
		}
		if record.OwnerFunction != NoIndex && int(record.OwnerFunction) >= len(program.Functions) {
			return fmt.Errorf("semanticabi: program feature %d owner function %d out of range", index, record.OwnerFunction)
		}
		if record.OwnerInitializer != NoIndex && int(record.OwnerInitializer) >= len(program.Initializers) {
			return fmt.Errorf("semanticabi: program feature %d owner initializer %d out of range", index, record.OwnerInitializer)
		}
		if record.OwnerFunction != NoIndex && record.OwnerInitializer != NoIndex {
			return fmt.Errorf("semanticabi: program feature %d has multiple owners", index)
		}
		if record.Flags&^ProgramFeatureRequired != 0 {
			return fmt.Errorf("semanticabi: program feature %d has invalid flags %d", index, record.Flags)
		}
		if record.Flags&ProgramFeatureRequired != 0 && record.OwnerFunction != NoIndex &&
			program.Functions[record.OwnerFunction].Flags&ProgramFunctionReachable == 0 {
			return fmt.Errorf("semanticabi: program feature %d is required by unreachable function %d", index, record.OwnerFunction)
		}
		if record.OwnerInitializer != NoIndex && record.Flags&ProgramFeatureRequired == 0 {
			return fmt.Errorf("semanticabi: program feature %d owned by initializer is not required", index)
		}
		key := fmt.Sprintf(
			"%d:%d:%d:%d:%d",
			record.Kind, record.Name, record.Source, record.OwnerFunction, record.OwnerInitializer,
		)
		if seen[key] {
			return fmt.Errorf("semanticabi: duplicate program feature %s", key)
		}
		seen[key] = true
	}
	return nil
}

func validateCapabilityFeatures(program *ProgramImage) error {
	features := make(map[uint32]bool)
	for _, feature := range program.Features {
		if feature.Kind == ProgramFeatureHostEffect || feature.Kind == ProgramFeatureConcurrency {
			features[feature.Name] = true
		}
	}
	for index, capability := range program.Capabilities {
		if !features[capability.Name] {
			return fmt.Errorf("semanticabi: program capability %d has no host-effect feature", index)
		}
	}
	return nil
}

func PreflightProgram(program *ProgramImage, supported []ProgramFeatureSupport) error {
	if err := ValidateProgram(program); err != nil {
		return err
	}
	return preflightValidatedProgram(program, supported)
}

func preflightValidatedProgram(program *ProgramImage, supported []ProgramFeatureSupport) error {
	missing := make([]string, 0)
	seen := make(map[string]bool)
	for _, function := range program.Functions {
		if function.Flags&ProgramFunctionReachable != 0 &&
			function.Flags&ProgramFunctionModeMask == ProgramFunctionPreflightOnly {
			key := "preflight-only:" + program.Strings[function.QualifiedName]
			seen[key] = true
			missing = append(missing, key)
		}
	}
	for index, initializer := range program.Initializers {
		if initializer.Flags == ProgramFunctionPreflightOnly {
			key := fmt.Sprintf("preflight-only:initializer:%d", index)
			seen[key] = true
			missing = append(missing, key)
		}
	}
	for _, feature := range program.Features {
		if feature.Flags&ProgramFeatureRequired == 0 {
			continue
		}
		name := program.Strings[feature.Name]
		if !supportsProgramFeature(supported, feature.Kind, name) {
			key := fmt.Sprintf("%d:%s", feature.Kind, name)
			if !seen[key] {
				seen[key] = true
				missing = append(missing, key)
			}
		}
	}
	for _, constraint := range program.Constraints {
		if program.Functions[constraint.OwnerFunction].Flags&ProgramFunctionReachable == 0 ||
			constraint.Flags&ProgramConstraintResolved != 0 {
			continue
		}
		key := "unresolved-constraint:" +
			program.Strings[program.GenericParameters[constraint.GenericParameter].Name] + ":" +
			program.Strings[program.Types[constraint.InterfaceType].Name]
		if !seen[key] {
			seen[key] = true
			missing = append(missing, key)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	sort.Strings(missing)
	return fmt.Errorf("semanticabi: unsupported program features: %s", strings.Join(missing, ", "))
}

func supportsProgramFeature(supported []ProgramFeatureSupport, kind ProgramFeatureKind, name string) bool {
	for _, current := range supported {
		if current.Kind == kind && (current.Name == name || current.Name == "") {
			return true
		}
	}
	return false
}
