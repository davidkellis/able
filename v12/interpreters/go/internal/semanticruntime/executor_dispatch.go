package semanticruntime

import (
	"fmt"
	"strings"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) resolveCallTarget(
	image *semanticabi.Image,
	target semanticabi.CallTarget,
	caller, initializer uint32,
	source uint32,
) (callDispatch, error) {
	name := image.Strings[target.Name]
	if target.Kind == semanticabi.CallTargetBuiltin && supportedBuiltin(name) {
		if strings.HasPrefix(name, "struct_literal|") {
			executor.prepareStructLiteral(name)
		}
		return callDispatch{builtin: name, function: semanticabi.NoIndex}, nil
	}
	var matches []uint32
	var interfaceMatches []uint32
	interfaceDisposition := false
	for _, call := range executor.program.Calls {
		if call.Caller != caller || call.CallerInitializer != initializer {
			continue
		}
		if !executor.callSourceMatches(image, source, call.Source, target.Flags) {
			continue
		}
		switch {
		case target.Flags&semanticabi.CallTargetIndexGet != 0:
			if call.Flags&semanticabi.ProgramCallIndexGet == 0 {
				continue
			}
		case target.Flags&semanticabi.CallTargetIndexSet != 0:
			if call.Flags&semanticabi.ProgramCallIndexSet == 0 {
				continue
			}
		case target.Flags&semanticabi.CallTargetRangeInclusive != 0:
			if call.Flags&semanticabi.ProgramCallRangeInclusive == 0 {
				continue
			}
		case target.Flags&semanticabi.CallTargetRangeExclusive != 0:
			if call.Flags&semanticabi.ProgramCallRangeExclusive == 0 {
				continue
			}
		default:
			if call.Flags&(semanticabi.ProgramCallIndexGet|
				semanticabi.ProgramCallIndexSet|
				semanticabi.ProgramCallRangeInclusive|
				semanticabi.ProgramCallRangeExclusive) != 0 {
				continue
			}
		}
		if executor.symbol(call.Name) != name {
			continue
		}
		if call.Arity != target.Arity &&
			!(target.Kind == semanticabi.CallTargetMember && call.Arity+1 == target.Arity) {
			continue
		}
		if target.OwnerType != semanticabi.NoIndex &&
			call.OwnerType != semanticabi.NoIndex {
			owner := executor.normalizeProgramOwner(baseTypeName(
				image.Strings[image.Types[target.OwnerType].Name],
			))
			selectedOwner := executor.normalizeProgramOwner(baseTypeName(
				executor.symbol(executor.program.Types[call.OwnerType].Name),
			))
			if owner != "" && owner != "dynamic" &&
				selectedOwner != "" && selectedOwner != "dynamic" &&
				owner != selectedOwner {
				continue
			}
		}
		if call.Flags&semanticabi.ProgramCallDynamic != 0 {
			return callDispatch{}, fmt.Errorf(
				"unresolved call target %s/%d",
				name,
				target.Arity,
			)
		}
		if call.Flags&semanticabi.ProgramCallRangeInclusive != 0 {
			return callDispatch{
				builtin:  "__able_range_inclusive",
				function: semanticabi.NoIndex,
			}, nil
		}
		if call.Flags&semanticabi.ProgramCallRangeExclusive != 0 {
			return callDispatch{
				builtin:  "__able_range_exclusive",
				function: semanticabi.NoIndex,
			}, nil
		}
		if call.Flags&semanticabi.ProgramCallInterfaceDispatch != 0 {
			interfaceDisposition = true
			for offset := uint32(0); offset < call.InterfaceUpcastCount; offset++ {
				candidate := call.InterfaceUpcast + offset
				seen := false
				for _, current := range interfaceMatches {
					if current == candidate {
						seen = true
						break
					}
				}
				if !seen {
					interfaceMatches = append(
						interfaceMatches,
						candidate,
					)
				}
			}
			continue
		}
		if call.Flags&semanticabi.ProgramCallIndexNative != 0 {
			if target.OwnerType != semanticabi.NoIndex {
				owner := executor.normalizeProgramOwner(baseTypeName(
					image.Strings[image.Types[target.OwnerType].Name],
				))
				selectedOwner := executor.normalizeProgramOwner(
					baseTypeName(executor.symbol(
						executor.program.Types[call.OwnerType].Name,
					)),
				)
				if owner != "" && owner != "dynamic" &&
					owner != selectedOwner {
					continue
				}
			}
			return callDispatch{
				builtin:  "__able_index_" + name,
				function: semanticabi.NoIndex,
			}, nil
		}
		if function, ok := executor.frozenStaticArrayAssociation(
			image, target, call, source, name,
		); ok {
			matches = append(matches, function)
			continue
		}
		if call.TargetFunction != semanticabi.NoIndex {
			if structural, matched := executor.structuralCallAssociation(
				image, target, call, source, name,
			); structural {
				if !matched {
					continue
				}
			} else if target.OwnerType != semanticabi.NoIndex {
				owner := executor.normalizeProgramOwner(baseTypeName(
					image.Strings[image.Types[target.OwnerType].Name],
				))
				qualified := executor.symbol(
					executor.program.Functions[call.TargetFunction].QualifiedName,
				)
				if owner != "" && owner != "dynamic" {
					selectedOwner := ""
					if call.OwnerType != semanticabi.NoIndex {
						selectedOwner = executor.normalizeProgramOwner(
							baseTypeName(executor.symbol(
								executor.program.Types[call.OwnerType].Name,
							)),
						)
					}
					qualifiedOwner := baseTypeName(strings.TrimSuffix(
						qualified,
						"."+name,
					))
					if selectedOwner != "" && selectedOwner != "dynamic" {
						if owner != selectedOwner ||
							!strings.Contains(qualifiedOwner, selectedOwner) {
							continue
						}
					} else if !strings.Contains(qualifiedOwner, owner) {
						continue
					}
				}
			}
			matches = append(matches, call.TargetFunction)
		}
	}
	if interfaceDisposition {
		return callDispatch{
			function:          semanticabi.NoIndex,
			member:            name,
			interfaceDispatch: true,
			interfaceUpcasts:  interfaceMatches,
		}, nil
	}
	if len(matches) != 0 {
		first := matches[0]
		for _, match := range matches[1:] {
			if match != first {
				return callDispatch{}, fmt.Errorf("ambiguous call target %s/%d", name, target.Arity)
			}
		}
		if err := executor.compileFunction(first); err != nil {
			return callDispatch{}, err
		}
		dropReceiver := false
		if target.Kind == semanticabi.CallTargetMember {
			parameters := executor.program.Functions[first].ParameterCount
			dropReceiver = parameters+1 == target.Arity
		}
		return callDispatch{function: first, dropReceiver: dropReceiver}, nil
	}
	if target.Kind == semanticabi.CallTargetLocal {
		packageName := image.Strings[image.Packages[0].Name]
		found := semanticabi.NoIndex
		for index, function := range executor.program.Functions {
			if executor.symbol(function.Package) != packageName ||
				executor.symbol(function.Name) != name ||
				function.ParameterCount != target.Arity {
				continue
			}
			if found != semanticabi.NoIndex {
				return callDispatch{}, fmt.Errorf(
					"ambiguous local call target %s/%d",
					name,
					target.Arity,
				)
			}
			found = uint32(index)
		}
		if found != semanticabi.NoIndex {
			if err := executor.compileFunction(found); err != nil {
				return callDispatch{}, err
			}
			return callDispatch{function: found}, nil
		}
	}
	if target.Kind == semanticabi.CallTargetMember {
		ownerName := "dynamic"
		if target.OwnerType != semanticabi.NoIndex {
			ownerName = image.Strings[image.Types[target.OwnerType].Name]
		}
		if baseTypeName(ownerName) != "dynamic" {
			if function, ok := executor.staticNominalMember(
				ownerName,
				name,
			); ok {
				if err := executor.compileFunction(function); err != nil {
					return callDispatch{}, err
				}
				parameters := executor.program.Functions[function].ParameterCount
				return callDispatch{
					function:     function,
					dropReceiver: parameters+1 == target.Arity,
				}, nil
			}
			if function, ok := executor.staticMemberFunction(caller, name); ok {
				if err := executor.compileFunction(function); err != nil {
					return callDispatch{}, err
				}
				parameters := executor.program.Functions[function].ParameterCount
				return callDispatch{
					function: function, dropReceiver: parameters+1 == target.Arity,
				}, nil
			}
		}
		return callDispatch{function: semanticabi.NoIndex, member: name}, nil
	}
	return callDispatch{}, fmt.Errorf("unresolved call target %s/%d", name, target.Arity)
}

// structuralCallAssociation validates the exact whole-program selection
// without inferring semantic ownership from a function's display name. The
// boolean pair reports whether the structural rule governs this site and, if
// so, whether its frozen records agree.
func (executor *Executor) structuralCallAssociation(
	image *semanticabi.Image,
	target semanticabi.CallTarget,
	call semanticabi.ProgramCall,
	source uint32,
	name string,
) (bool, bool) {
	if target.Flags != 0 ||
		(target.Kind != semanticabi.CallTargetLocal &&
			target.Kind != semanticabi.CallTargetImported &&
			target.Kind != semanticabi.CallTargetMember) ||
		!executor.exactCallSourceMatches(image, source, call.Source) {
		return false, false
	}
	if call.Kind != target.Kind ||
		call.Flags&semanticabi.ProgramCallDynamic != 0 ||
		int(call.TargetFunction) >= len(executor.program.Functions) {
		return true, false
	}
	function := executor.program.Functions[call.TargetFunction]
	if executor.symbol(function.Name) != name ||
		function.ParameterCount != call.Arity ||
		!executor.structuralCallOwnersMatch(image, target, call) {
		return true, false
	}
	switch target.Kind {
	case semanticabi.CallTargetLocal:
		if len(image.Packages) == 0 {
			return true, false
		}
		packageName := image.Strings[image.Packages[0].Name]
		return true, packageName != "" &&
			executor.symbol(call.PackageName) == packageName &&
			executor.symbol(function.Package) == packageName
	case semanticabi.CallTargetImported:
		if target.PackageName == semanticabi.NoIndex ||
			int(target.PackageName) >= len(image.Strings) {
			return true, false
		}
		packageName := image.Strings[target.PackageName]
		return true, packageName != "" &&
			executor.symbol(call.PackageName) == packageName &&
			executor.symbol(function.Package) == packageName
	case semanticabi.CallTargetMember:
		return true, executor.symbol(function.Package) != ""
	default:
		return true, false
	}
}

func (executor *Executor) structuralCallOwnersMatch(
	image *semanticabi.Image,
	target semanticabi.CallTarget,
	call semanticabi.ProgramCall,
) bool {
	imageOwner := ""
	if target.OwnerType != semanticabi.NoIndex {
		if int(target.OwnerType) >= len(image.Types) ||
			int(image.Types[target.OwnerType].Name) >= len(image.Strings) {
			return false
		}
		imageOwner = executor.normalizeProgramOwner(baseTypeName(
			image.Strings[image.Types[target.OwnerType].Name],
		))
	}
	selectedOwner := ""
	if call.OwnerType != semanticabi.NoIndex {
		if int(call.OwnerType) >= len(executor.program.Types) {
			return false
		}
		selectedOwner = executor.normalizeProgramOwner(baseTypeName(
			executor.symbol(executor.program.Types[call.OwnerType].Name),
		))
	}
	imageConcrete := imageOwner != "" && imageOwner != "dynamic"
	selectedConcrete := selectedOwner != "" && selectedOwner != "dynamic"
	if imageConcrete != selectedConcrete {
		return false
	}
	return !imageConcrete || imageOwner == selectedOwner
}

func (executor *Executor) exactCallSourceMatches(
	image *semanticabi.Image,
	imageSource, programSource uint32,
) bool {
	if imageSource == semanticabi.NoIndex ||
		int(imageSource) >= len(image.Sources) ||
		programSource == semanticabi.NoIndex ||
		int(programSource) >= len(executor.program.Sources) {
		return false
	}
	local := image.Sources[imageSource]
	whole := executor.program.Sources[programSource]
	return int(local.File) < len(image.Strings) &&
		image.Strings[local.File] == executor.symbol(whole.File) &&
		local.StartLine == whole.StartLine &&
		local.StartColumn == whole.StartColumn &&
		local.EndLine == whole.EndLine &&
		local.EndColumn == whole.EndColumn
}

func (executor *Executor) callSourceMatches(
	image *semanticabi.Image,
	imageSource, programSource uint32,
	targetFlags uint32,
) bool {
	if imageSource == semanticabi.NoIndex ||
		int(imageSource) >= len(image.Sources) ||
		programSource == semanticabi.NoIndex ||
		int(programSource) >= len(executor.program.Sources) {
		return true
	}
	local := image.Sources[imageSource]
	whole := executor.program.Sources[programSource]
	if int(local.File) >= len(image.Strings) {
		return false
	}
	if image.Strings[local.File] != executor.symbol(whole.File) {
		return false
	}
	exact := local.StartLine == whole.StartLine &&
		local.StartColumn == whole.StartColumn &&
		local.EndLine == whole.EndLine &&
		local.EndColumn == whole.EndColumn
	if exact {
		return true
	}
	return targetFlags&semanticabi.CallTargetIndexGet != 0 &&
		sourceContains(local, whole)
}

func sourceContains(outer semanticabi.SourceRecord, inner semanticabi.ProgramSource) bool {
	startsBefore := outer.StartLine < inner.StartLine ||
		(outer.StartLine == inner.StartLine && outer.StartColumn <= inner.StartColumn)
	endsAfter := outer.EndLine > inner.EndLine ||
		(outer.EndLine == inner.EndLine && outer.EndColumn >= inner.EndColumn)
	return startsBefore && endsAfter
}

func (executor *Executor) normalizeProgramOwner(name string) string {
	name = baseTypeName(name)
	if executor.nominalOwners == nil {
		return executor.scanProgramOwner(name)
	}
	if normalized, ok := executor.nominalOwners[name]; ok {
		return normalized
	}
	return name
}

func (executor *Executor) scanProgramOwner(name string) string {
	name = baseTypeName(name)
	seen := make(map[string]bool)
	for name != "" && !seen[name] {
		seen[name] = true
		next := ""
		for _, definition := range executor.program.Definitions {
			if definition.Kind != semanticabi.ProgramDefinitionTypeAlias ||
				definition.TargetType == semanticabi.NoIndex ||
				baseTypeName(executor.symbol(definition.Name)) != name {
				continue
			}
			candidate := baseTypeName(executor.symbol(
				executor.program.Types[definition.TargetType].Name,
			))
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

func (executor *Executor) staticMemberFunction(caller uint32, name string) (uint32, bool) {
	if caller == semanticabi.NoIndex || int(caller) >= len(executor.program.Functions) {
		return 0, false
	}
	qualified := executor.symbol(executor.program.Functions[caller].QualifiedName)
	dot := strings.LastIndexByte(qualified, '.')
	if dot < 0 {
		return 0, false
	}
	owner := baseTypeName(qualified[:dot])
	found := semanticabi.NoIndex
	for index, function := range executor.program.Functions {
		candidate := executor.symbol(function.QualifiedName)
		candidateDot := strings.LastIndexByte(candidate, '.')
		if candidateDot < 0 || candidate[candidateDot+1:] != name ||
			baseTypeName(candidate[:candidateDot]) != owner {
			continue
		}
		if found != semanticabi.NoIndex && found != uint32(index) {
			return 0, false
		}
		found = uint32(index)
	}
	return found, found != semanticabi.NoIndex
}

func (executor *Executor) staticNominalMember(
	owner,
	name string,
) (uint32, bool) {
	if executor.nominalMembers == nil {
		return executor.scanStaticNominalMember(owner, name)
	}
	owner = executor.normalizeProgramOwner(baseTypeName(owner))
	if owner == "" || owner == "dynamic" || name == "" {
		return 0, false
	}
	member, ok := executor.nominalMembers[nominalMemberKey{owner: owner, name: name}]
	if !ok {
		return semanticabi.NoIndex, false
	}
	if member.ambiguous {
		return 0, false
	}
	return member.function, true
}

func (executor *Executor) scanStaticNominalMember(
	owner,
	name string,
) (uint32, bool) {
	owner = executor.scanProgramOwner(baseTypeName(owner))
	if owner == "" || owner == "dynamic" || name == "" {
		return 0, false
	}
	found := semanticabi.NoIndex
	for _, definition := range executor.program.Definitions {
		if definition.TargetType == semanticabi.NoIndex {
			continue
		}
		target := executor.scanProgramOwner(baseTypeName(
			executor.symbol(executor.program.Types[definition.TargetType].Name),
		))
		if target != owner {
			continue
		}
		for index := definition.MemberStart; index < definition.MemberStart+definition.MemberCount; index++ {
			member := executor.program.DefinitionMembers[index]
			if member.Kind != semanticabi.ProgramDefinitionMemberMethod ||
				member.Function == semanticabi.NoIndex ||
				executor.symbol(member.Name) != name {
				continue
			}
			if found != semanticabi.NoIndex && found != member.Function {
				return 0, false
			}
			found = member.Function
		}
	}
	return found, found != semanticabi.NoIndex
}

func binaryProtocolMethod(operator string) string {
	switch operator {
	case "+":
		return "add"
	case "-":
		return "sub"
	case "*":
		return "mul"
	case "/":
		return "div"
	case "%":
		return "rem"
	case ".&", "&":
		return "bit_and"
	case ".|", "|":
		return "bit_or"
	case ".^", "^":
		return "bit_xor"
	case ".<<", "<<":
		return "shl"
	case ".>>", ">>":
		return "shr"
	default:
		return ""
	}
}

func supportedBuiltin(name string) bool {
	switch name {
	case "array_literal", "string_interpolation",
		"__able_os_args",
		"__able_String_from_builtin", "__able_String_to_builtin",
		"__able_char_from_codepoint",
		"__able_range_inclusive", "__able_range_exclusive",
		"__able_array_new", "__able_array_with_capacity",
		"__able_array_size", "__able_array_capacity",
		"__able_array_set_len", "__able_array_read",
		"__able_array_write", "__able_array_reserve",
		"__able_array_clone":
		return true
	}
	return strings.HasPrefix(name, "struct_literal|") ||
		strings.HasPrefix(name, "set_member|")
}

func (executor *Executor) resolveMember(receiver executionValue, name string) (uint32, error) {
	owner, err := executor.nominalName(receiver)
	if err != nil {
		return 0, err
	}
	found, ok, ambiguous := executor.lateMemberFunction(owner, name)
	if ambiguous {
		return 0, fmt.Errorf("ambiguous nominal method %s.%s", owner, name)
	}
	if !ok {
		return 0, fmt.Errorf("nominal method %s.%s is missing", owner, name)
	}
	if executor.functions[found] == nil {
		if err := executor.compileFunction(found); err != nil {
			return 0, err
		}
	}
	return found, nil
}

func (executor *Executor) nominalName(value executionValue) (string, error) {
	switch value.tag() {
	case semanticabi.TagKindString:
		return "String", nil
	case semanticabi.TagKindArray:
		return "Array", nil
	}
	if value.tag() == semanticabi.TagKindStructInstance {
		definition, err := executor.cellDefinition(value)
		if err != nil {
			return "", err
		}
		return baseTypeName(executor.symbol(executor.program.Definitions[definition].Name)), nil
	}
	if value.tag() == semanticabi.TagKindTypeRef {
		slot, err := executor.instance.Heap().resolveSlot(semanticabi.ObjectID(value.payload()))
		if err != nil {
			return "", err
		}
		if slot.object.LayoutID != semanticabi.LayoutTypeRef {
			return "", fmt.Errorf("semanticruntime: type reference layout %d is invalid", slot.object.LayoutID)
		}
		return baseTypeName(string(slot.object.Fields[0].Bytes)), nil
	}
	return "", fmt.Errorf("semanticruntime: value is not a nominal receiver")
}
