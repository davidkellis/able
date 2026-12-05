package programlower

import (
	"fmt"
	"strings"

	"able/interpreter-go/internal/semanticabi"
)

func freezeProgramUpcasts(program *semanticabi.ProgramImage) error {
	program.Upcasts = nil
	program.UpcastImplementations = nil
	program.UpcastMethods = nil
	program.UpcastTypeArguments = nil
	for index, function := range program.Functions {
		if function.Flags&semanticabi.ProgramFunctionFlowValidated == 0 {
			continue
		}
		if err := freezeCodeUpcasts(
			program,
			function.Code,
			uint32(index),
			semanticabi.NoIndex,
			function.Source,
		); err != nil {
			return fmt.Errorf(
				"semanticabi program lowering: function %s upcasts: %w",
				program.Strings[function.QualifiedName],
				err,
			)
		}
	}
	for index, initializer := range program.Initializers {
		if initializer.Flags != semanticabi.ProgramFunctionFlowValidated {
			continue
		}
		if err := freezeCodeUpcasts(
			program,
			initializer.Code,
			semanticabi.NoIndex,
			uint32(index),
			initializer.Source,
		); err != nil {
			return fmt.Errorf(
				"semanticabi program lowering: initializer %d upcasts: %w",
				index,
				err,
			)
		}
	}
	nextCallSite := semanticabi.NoIndex
	for index := range program.Calls {
		call := &program.Calls[index]
		if call.Flags&semanticabi.ProgramCallInterfaceDispatch == 0 {
			continue
		}
		before := uint32(len(program.Upcasts))
		sourceTypes := []uint32{call.InterfaceSourceType}
		if call.Flags&semanticabi.ProgramCallInterfacePolymorphic != 0 {
			sourceTypes = programInterfaceImplementationTypes(
				program,
				call.InterfaceDefinition,
			)
		} else if call.InterfaceSourceType == semanticabi.NoIndex {
			sourceTypes = nil
		}
		interfaceName := program.Strings[program.Definitions[call.InterfaceDefinition].Name]
		for _, sourceType := range sourceTypes {
			if err := freezeOneProgramUpcast(
				program,
				semanticabi.ProgramUpcast{
					OwnerFunction:       call.Caller,
					OwnerInitializer:    call.CallerInitializer,
					Site:                nextCallSite,
					Source:              call.Source,
					SourceType:          sourceType,
					TargetType:          ensureProgramType(program, interfaceName),
					InterfaceDefinition: call.InterfaceDefinition,
				},
			); err != nil {
				return fmt.Errorf(
					"semanticabi program lowering: interface call %s: %w",
					program.Strings[call.Name],
					err,
				)
			}
			nextCallSite--
		}
		if uint32(len(program.Upcasts)) != before {
			call.InterfaceUpcast = before
			call.InterfaceUpcastCount =
				uint32(len(program.Upcasts)) - before
		}
	}
	return nil
}

func programInterfaceImplementationTypes(
	program *semanticabi.ProgramImage,
	interfaceDefinition uint32,
) []uint32 {
	interfaceName := programBaseTypeName(
		program.Strings[program.Definitions[interfaceDefinition].Name],
	)
	seen := make(map[uint32]bool)
	var result []uint32
	for _, definition := range program.Definitions {
		if definition.Kind !=
			semanticabi.ProgramDefinitionImplementation {
			continue
		}
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := program.DefinitionMembers[index]
			if member.Kind !=
				semanticabi.ProgramDefinitionMemberImplementationInterface ||
				programBaseTypeName(program.Strings[member.Name]) !=
					interfaceName ||
				seen[member.Type] {
				continue
			}
			seen[member.Type] = true
			result = append(result, member.Type)
		}
	}
	for _, source := range programBuiltinInterfaceSources(interfaceName) {
		typeID := ensureProgramType(program, source)
		if !seen[typeID] {
			seen[typeID] = true
			result = append(result, typeID)
		}
	}
	return result
}

func programBuiltinInterfaceSources(interfaceName string) []string {
	switch programBaseTypeName(interfaceName) {
	case "Display":
		return []string{"String", "bool", "char", "i32", "f64"}
	case "Clone":
		return []string{"String", "bool", "char", "i32", "f64", "nil"}
	default:
		return nil
	}
}

func programBuiltinInterfaceMethod(interfaceName, sourceName, methodName string) bool {
	sourceName = programBaseTypeName(sourceName)
	allowedSource := false
	for _, candidate := range programBuiltinInterfaceSources(interfaceName) {
		if candidate == sourceName {
			allowedSource = true
			break
		}
	}
	if !allowedSource {
		return false
	}
	switch programBaseTypeName(interfaceName) {
	case "Display":
		return methodName == "to_string"
	case "Clone":
		return methodName == "clone"
	default:
		return false
	}
}

func freezeCodeUpcasts(
	program *semanticabi.ProgramImage,
	encoded []byte,
	ownerFunction uint32,
	ownerInitializer uint32,
	source uint32,
) error {
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		return err
	}
	if len(image.Functions) != 1 {
		return fmt.Errorf("code image has %d functions", len(image.Functions))
	}
	function := image.Functions[0]
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpInterfaceUpcast {
			continue
		}
		targetLocal := instruction.Operands[1]
		sourceRegister := instruction.Operands[2]
		sourceLocal := image.RegisterTypes[function.RegisterStart+sourceRegister]
		targetName := image.Strings[image.Types[targetLocal].Name]
		sourceName := image.Strings[image.Types[sourceLocal].Name]
		targetType := ensureProgramType(program, targetName)
		sourceType := ensureProgramType(program, sourceName)
		if err := freezeOneProgramUpcast(
			program,
			semanticabi.ProgramUpcast{
				OwnerFunction:    ownerFunction,
				OwnerInitializer: ownerInitializer,
				Site:             instruction.Operands[3],
				Source:           source,
				SourceType:       sourceType,
				TargetType:       targetType,
			},
		); err != nil {
			return err
		}
	}
	return nil
}

func freezeOneProgramUpcast(
	program *semanticabi.ProgramImage,
	record semanticabi.ProgramUpcast,
) error {
	targetName := programTypeName(program, record.TargetType)
	sourceName := programTypeName(program, record.SourceType)
	interfaceDefinition, err := findProgramInterface(
		program,
		targetName,
		semanticabi.NoIndex,
	)
	if err != nil {
		return err
	}
	record.InterfaceDefinition = interfaceDefinition
	closure, err := programInterfaceClosure(
		program,
		interfaceDefinition,
		nil,
	)
	if err != nil {
		return err
	}
	record.ImplementationStart = uint32(
		len(program.UpcastImplementations),
	)
	record.MethodStart = uint32(len(program.UpcastMethods))
	builtin := false
	if sources := programBuiltinInterfaceSources(targetName); len(sources) != 0 {
		for _, source := range sources {
			if programBaseTypeName(sourceName) == source {
				builtin = true
				break
			}
		}
	}
	for _, interfaceID := range closure {
		signatures := programInterfaceSignatures(program, interfaceID)
		if len(signatures) == 0 {
			continue
		}
		if builtin {
			for _, signature := range signatures {
				methodName := program.Strings[signature.Name]
				if !programBuiltinInterfaceMethod(targetName, sourceName, methodName) {
					return fmt.Errorf(
						"no builtin %s implementation accepts %s.%s",
						targetName, sourceName, methodName,
					)
				}
				flags := semanticabi.ProgramUpcastMethodBuiltin
				if programBaseTypeName(programTypeName(program, signature.Type)) == "Self" {
					flags |= semanticabi.ProgramUpcastMethodReturnsSelf
				}
				program.UpcastMethods = append(
					program.UpcastMethods,
					semanticabi.ProgramUpcastMethod{
						Name: signature.Name, InterfaceDefinition: interfaceID,
						Function: semanticabi.NoIndex, Flags: flags,
					},
				)
			}
			continue
		}
		implementation, err := selectProgramImplementation(
			program,
			interfaceID,
			sourceName,
		)
		if err != nil {
			return err
		}
		program.UpcastImplementations = append(
			program.UpcastImplementations,
			implementation,
		)
		for _, signature := range signatures {
			function, flags, err := selectProgramUpcastMethod(
				program,
				implementation,
				signature,
			)
			if err != nil {
				return err
			}
			if programBaseTypeName(
				programTypeName(program, signature.Type),
			) == "Self" {
				flags |= semanticabi.ProgramUpcastMethodReturnsSelf
			}
			program.UpcastMethods = append(
				program.UpcastMethods,
				semanticabi.ProgramUpcastMethod{
					Name:                signature.Name,
					InterfaceDefinition: interfaceID,
					Function:            function,
					Flags:               flags,
				},
			)
		}
	}
	if builtin {
		record.Flags |= semanticabi.ProgramUpcastBuiltin
	} else {
		appendProgramSourceImplementationMethods(
			program,
			sourceName,
			record.MethodStart,
		)
	}
	record.ImplementationCount = uint32(
		len(program.UpcastImplementations),
	) - record.ImplementationStart
	record.MethodCount = uint32(
		len(program.UpcastMethods),
	) - record.MethodStart
	record.TypeArgumentStart = uint32(
		len(program.UpcastTypeArguments),
	)
	for _, name := range programGenericArguments(targetName) {
		typeID, ok := programTypeID(program, name)
		if !ok {
			return fmt.Errorf(
				"interface type argument %s is not catalogued",
				name,
			)
		}
		program.UpcastTypeArguments = append(
			program.UpcastTypeArguments,
			typeID,
		)
	}
	record.TypeArgumentCount = uint32(
		len(program.UpcastTypeArguments),
	) - record.TypeArgumentStart
	if record.MethodCount == 0 {
		return fmt.Errorf(
			"interface %s has no frozen method dictionary",
			targetName,
		)
	}
	program.Upcasts = append(program.Upcasts, record)
	return nil
}

func appendProgramSourceImplementationMethods(
	program *semanticabi.ProgramImage,
	sourceName string,
	methodStart uint32,
) {
	seen := make(map[uint32]bool)
	for index := methodStart; index < uint32(len(program.UpcastMethods)); index++ {
		seen[program.UpcastMethods[index].Name] = true
	}
	for _, definition := range program.Definitions {
		if definition.Kind !=
			semanticabi.ProgramDefinitionImplementation {
			continue
		}
		interfaceDefinition := semanticabi.NoIndex
		targetMatches := false
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := program.DefinitionMembers[index]
			if member.Kind !=
				semanticabi.ProgramDefinitionMemberImplementationInterface ||
				!programTypeAssignable(
					sourceName,
					programTypeName(program, member.Type),
				) {
				continue
			}
			targetMatches = true
			if found, err := findProgramInterface(
				program,
				program.Strings[member.Name],
				definition.Package,
			); err == nil {
				interfaceDefinition = found
			}
		}
		if !targetMatches ||
			interfaceDefinition == semanticabi.NoIndex {
			continue
		}
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := program.DefinitionMembers[index]
			if member.Kind !=
				semanticabi.ProgramDefinitionMemberMethod ||
				member.Function == semanticabi.NoIndex ||
				seen[member.Name] {
				continue
			}
			flags := uint32(0)
			if programBaseTypeName(programTypeName(
				program,
				program.Functions[member.Function].ReturnType,
			)) == "Self" {
				flags |= semanticabi.ProgramUpcastMethodReturnsSelf
			}
			program.UpcastMethods = append(
				program.UpcastMethods,
				semanticabi.ProgramUpcastMethod{
					Name:                member.Name,
					InterfaceDefinition: interfaceDefinition,
					Function:            member.Function,
					Flags:               flags,
				},
			)
			seen[member.Name] = true
		}
	}
}

func programInterfaceClosure(
	program *semanticabi.ProgramImage,
	definition uint32,
	path map[uint32]bool,
) ([]uint32, error) {
	if path == nil {
		path = make(map[uint32]bool)
	}
	if path[definition] {
		return nil, fmt.Errorf(
			"cyclic interface definition %d",
			definition,
		)
	}
	next := make(map[uint32]bool, len(path)+1)
	for current := range path {
		next[current] = true
	}
	next[definition] = true
	result := []uint32{definition}
	record := program.Definitions[definition]
	for index := record.MemberStart; index < record.MemberStart+record.MemberCount; index++ {
		member := program.DefinitionMembers[index]
		if member.Kind !=
			semanticabi.ProgramDefinitionMemberBaseInterface {
			continue
		}
		base, err := findProgramInterface(
			program,
			programTypeName(program, member.Type),
			record.Package,
		)
		if err != nil {
			return nil, err
		}
		nested, err := programInterfaceClosure(program, base, next)
		if err != nil {
			return nil, err
		}
		result = append(result, nested...)
	}
	return result, nil
}

func programInterfaceSignatures(
	program *semanticabi.ProgramImage,
	definition uint32,
) []semanticabi.ProgramDefinitionMember {
	record := program.Definitions[definition]
	result := make([]semanticabi.ProgramDefinitionMember, 0)
	for index := record.MemberStart; index < record.MemberStart+record.MemberCount; index++ {
		member := program.DefinitionMembers[index]
		if member.Kind ==
			semanticabi.ProgramDefinitionMemberInterfaceSignature {
			result = append(result, member)
		}
	}
	return result
}

func selectProgramImplementation(
	program *semanticabi.ProgramImage,
	interfaceDefinition uint32,
	sourceName string,
) (uint32, error) {
	interfaceName := programBaseTypeName(
		program.Strings[program.Definitions[interfaceDefinition].Name],
	)
	found := semanticabi.NoIndex
	for index, definition := range program.Definitions {
		if definition.Kind !=
			semanticabi.ProgramDefinitionImplementation {
			continue
		}
		for memberIndex := definition.MemberStart; memberIndex < definition.MemberStart+definition.MemberCount; memberIndex++ {
			member := program.DefinitionMembers[memberIndex]
			if member.Kind !=
				semanticabi.ProgramDefinitionMemberImplementationInterface ||
				programBaseTypeName(program.Strings[member.Name]) !=
					interfaceName ||
				!programTypeAssignable(
					sourceName,
					programTypeName(program, member.Type),
				) {
				continue
			}
			if found != semanticabi.NoIndex &&
				found != uint32(index) {
				return 0, fmt.Errorf(
					"ambiguous %s implementation for %s",
					interfaceName,
					sourceName,
				)
			}
			found = uint32(index)
		}
	}
	if found == semanticabi.NoIndex {
		return 0, fmt.Errorf(
			"no %s implementation accepts %s",
			interfaceName,
			sourceName,
		)
	}
	return found, nil
}

func selectProgramUpcastMethod(
	program *semanticabi.ProgramImage,
	implementation uint32,
	signature semanticabi.ProgramDefinitionMember,
) (uint32, uint32, error) {
	record := program.Definitions[implementation]
	for index := record.MemberStart; index < record.MemberStart+record.MemberCount; index++ {
		member := program.DefinitionMembers[index]
		if member.Kind ==
			semanticabi.ProgramDefinitionMemberMethod &&
			member.Name == signature.Name &&
			member.Function != semanticabi.NoIndex {
			return member.Function, 0, nil
		}
	}
	if signature.Function != semanticabi.NoIndex {
		return signature.Function,
			semanticabi.ProgramUpcastMethodDefault,
			nil
	}
	return 0, 0, fmt.Errorf(
		"implementation %d has no method %s and no default exists",
		implementation,
		program.Strings[signature.Name],
	)
}

func findProgramInterface(
	program *semanticabi.ProgramImage,
	name string,
	preferredPackage uint32,
) (uint32, error) {
	name = programBaseTypeName(name)
	found := semanticabi.NoIndex
	for index, definition := range program.Definitions {
		if definition.Kind != semanticabi.ProgramDefinitionInterface ||
			programBaseTypeName(program.Strings[definition.Name]) != name {
			continue
		}
		if preferredPackage != semanticabi.NoIndex &&
			definition.Package == preferredPackage {
			return uint32(index), nil
		}
		if found != semanticabi.NoIndex {
			return 0, fmt.Errorf(
				"ambiguous interface definition %s",
				name,
			)
		}
		found = uint32(index)
	}
	if found == semanticabi.NoIndex {
		return 0, fmt.Errorf(
			"interface definition %s is missing",
			name,
		)
	}
	return found, nil
}

func programTypeAssignable(source, target string) bool {
	if programBaseTypeName(source) == programBaseTypeName(target) {
		return true
	}
	for _, member := range strings.Split(target, "|") {
		if programBaseTypeName(source) ==
			programBaseTypeName(member) {
			return true
		}
	}
	return false
}

func programTypeID(
	program *semanticabi.ProgramImage,
	name string,
) (uint32, bool) {
	for index, record := range program.Types {
		if program.Strings[record.Name] == name {
			return uint32(index), true
		}
	}
	return 0, false
}

func programTypeName(
	program *semanticabi.ProgramImage,
	typeID uint32,
) string {
	if int(typeID) >= len(program.Types) {
		return ""
	}
	return program.Strings[program.Types[typeID].Name]
}

func programGenericArguments(name string) []string {
	start := strings.IndexByte(name, '<')
	if start < 0 || !strings.HasSuffix(name, ">") {
		return nil
	}
	body := name[start+1 : len(name)-1]
	if strings.TrimSpace(body) == "" {
		return nil
	}
	// Nested generic commas are not needed for the current interface surface;
	// rejecting them here is safer than freezing an ambiguous substitution.
	if strings.Contains(body, "<") {
		return nil
	}
	parts := strings.Split(body, ",")
	for index := range parts {
		parts[index] = strings.TrimSpace(parts[index])
	}
	return parts
}
