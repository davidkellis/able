package semanticabi

import "fmt"

func validateProgramUpcasts(program *ProgramImage) error {
	seen := make(map[[3]uint32]bool, len(program.Upcasts))
	for index, record := range program.Upcasts {
		functionOwner := record.OwnerFunction != NoIndex
		initializerOwner := record.OwnerInitializer != NoIndex
		if functionOwner == initializerOwner {
			return fmt.Errorf(
				"semanticabi: program upcast %d must have exactly one owner",
				index,
			)
		}
		if functionOwner && int(record.OwnerFunction) >= len(program.Functions) {
			return fmt.Errorf(
				"semanticabi: program upcast %d function owner out of range",
				index,
			)
		}
		if initializerOwner &&
			int(record.OwnerInitializer) >= len(program.Initializers) {
			return fmt.Errorf(
				"semanticabi: program upcast %d initializer owner out of range",
				index,
			)
		}
		if int(record.Source) >= len(program.Sources) ||
			int(record.SourceType) >= len(program.Types) ||
			int(record.TargetType) >= len(program.Types) {
			return fmt.Errorf(
				"semanticabi: program upcast %d source or type out of range",
				index,
			)
		}
		if int(record.InterfaceDefinition) >= len(program.Definitions) ||
			program.Definitions[record.InterfaceDefinition].Kind !=
				ProgramDefinitionInterface {
			return fmt.Errorf(
				"semanticabi: program upcast %d interface definition is invalid",
				index,
			)
		}
		if err := validateRange(
			"program upcast implementation",
			index,
			record.ImplementationStart,
			record.ImplementationCount,
			len(program.UpcastImplementations),
		); err != nil {
			return err
		}
		builtin := record.Flags&ProgramUpcastBuiltin != 0
		if !builtin && record.ImplementationCount == 0 {
			return fmt.Errorf(
				"semanticabi: program upcast %d has no implementation",
				index,
			)
		}
		if builtin && record.ImplementationCount != 0 {
			return fmt.Errorf(
				"semanticabi: program upcast %d has inconsistent builtin implementation disposition",
				index,
			)
		}
		if err := validateRange(
			"program upcast method",
			index,
			record.MethodStart,
			record.MethodCount,
			len(program.UpcastMethods),
		); err != nil {
			return err
		}
		if record.MethodCount == 0 {
			return fmt.Errorf(
				"semanticabi: program upcast %d has no methods",
				index,
			)
		}
		methodNames := make(map[uint32]bool, record.MethodCount)
		for methodIndex := record.MethodStart; methodIndex < record.MethodStart+record.MethodCount; methodIndex++ {
			method := program.UpcastMethods[methodIndex]
			name := method.Name
			if methodNames[name] {
				return fmt.Errorf(
					"semanticabi: program upcast %d repeats method name %d",
					index,
					name,
				)
			}
			if builtin != (method.Flags&ProgramUpcastMethodBuiltin != 0) {
				return fmt.Errorf(
					"semanticabi: program upcast %d has an inconsistent builtin method",
					index,
				)
			}
			methodNames[name] = true
		}
		if err := validateRange(
			"program upcast type argument",
			index,
			record.TypeArgumentStart,
			record.TypeArgumentCount,
			len(program.UpcastTypeArguments),
		); err != nil {
			return err
		}
		if record.Flags&^ProgramUpcastKnownFlags != 0 {
			return fmt.Errorf(
				"semanticabi: program upcast %d has unknown flags %#x",
				index,
				record.Flags,
			)
		}
		key := [3]uint32{
			record.OwnerFunction,
			record.OwnerInitializer,
			record.Site,
		}
		if seen[key] {
			return fmt.Errorf(
				"semanticabi: duplicate program upcast owner/site at %d",
				index,
			)
		}
		seen[key] = true
	}
	for index, definition := range program.UpcastImplementations {
		if int(definition) >= len(program.Definitions) ||
			program.Definitions[definition].Kind !=
				ProgramDefinitionImplementation {
			return fmt.Errorf(
				"semanticabi: program upcast implementation %d is invalid",
				index,
			)
		}
	}
	for index, method := range program.UpcastMethods {
		if int(method.Name) >= len(program.Strings) ||
			int(method.InterfaceDefinition) >= len(program.Definitions) ||
			program.Definitions[method.InterfaceDefinition].Kind !=
				ProgramDefinitionInterface {
			return fmt.Errorf(
				"semanticabi: program upcast method %d is invalid",
				index,
			)
		}
		builtin := method.Flags&ProgramUpcastMethodBuiltin != 0
		if builtin != (method.Function == NoIndex) ||
			!builtin && int(method.Function) >= len(program.Functions) ||
			builtin && method.Flags&ProgramUpcastMethodDefault != 0 {
			return fmt.Errorf(
				"semanticabi: program upcast method %d has invalid builtin disposition",
				index,
			)
		}
		if method.Flags&^ProgramUpcastMethodKnownFlags != 0 {
			return fmt.Errorf(
				"semanticabi: program upcast method %d has unknown flags %#x",
				index,
				method.Flags,
			)
		}
	}
	for index, typeID := range program.UpcastTypeArguments {
		if int(typeID) >= len(program.Types) {
			return fmt.Errorf(
				"semanticabi: program upcast type argument %d is invalid",
				index,
			)
		}
	}
	return nil
}
