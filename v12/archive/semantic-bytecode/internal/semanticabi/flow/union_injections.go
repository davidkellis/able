package flow

import (
	"fmt"
	"strings"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
)

type unionAliasSpec struct {
	parameters []string
	target     string
}

func collectUnionTypeSpecs(
	module *ast.Module,
	provided map[string]UnionTypeSpec,
) map[string]UnionTypeSpec {
	result := make(map[string]UnionTypeSpec, len(provided))
	for name, spec := range provided {
		result[baseFlowTypeName(name)] = cloneUnionTypeSpec(spec)
	}
	for _, statement := range module.Body {
		definition, ok := statement.(*ast.UnionDefinition)
		if !ok || definition.ID == nil {
			continue
		}
		spec := UnionTypeSpec{
			Parameters: genericParameterNames(definition.GenericParams),
			Members:    make([]string, 0, len(definition.Variants)),
		}
		for _, variant := range definition.Variants {
			spec.Members = append(spec.Members, typeName(variant))
		}
		result[baseFlowTypeName(definition.ID.Name)] = spec
	}
	return result
}

func collectUnionAliasSpecs(module *ast.Module) map[string]unionAliasSpec {
	result := make(map[string]unionAliasSpec)
	for _, statement := range module.Body {
		alias, ok := statement.(*ast.TypeAliasDefinition)
		if !ok || alias.ID == nil {
			continue
		}
		result[baseFlowTypeName(alias.ID.Name)] = unionAliasSpec{
			parameters: genericParameterNames(alias.GenericParams),
			target:     typeName(alias.TargetType),
		}
	}
	return result
}

func collectInterfaceConformances(
	module *ast.Module,
	provided map[string][]string,
) map[string][]string {
	result := make(map[string][]string, len(provided))
	for name, targets := range provided {
		result[baseFlowTypeName(name)] = append([]string(nil), targets...)
	}
	for _, statement := range module.Body {
		definition, ok := statement.(*ast.ImplementationDefinition)
		if !ok || definition.InterfaceName == nil {
			continue
		}
		name := baseFlowTypeName(definition.InterfaceName.Name)
		target := typeName(definition.TargetType)
		result[name] = appendUniqueFlowType(result[name], target)
	}
	return result
}

func genericParameterNames(values []*ast.GenericParameter) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value != nil && value.Name != nil {
			result = append(result, value.Name.Name)
		}
	}
	return result
}

func cloneUnionTypeSpec(spec UnionTypeSpec) UnionTypeSpec {
	return UnionTypeSpec{
		Parameters: append([]string(nil), spec.Parameters...),
		Members:    append([]string(nil), spec.Members...),
	}
}

func (lower *lowerer) freezeUnionInjections() error {
	type pair struct{ target, source uint32 }
	pairs := make([]pair, 0)
	for _, instruction := range lower.image.Instructions {
		if instruction.Opcode != semanticabi.OpMoveValue {
			continue
		}
		target := lower.registerTypes[instruction.Operands[0]]
		source := lower.registerTypes[instruction.Operands[1]]
		if target == source ||
			typeNameAtFlow(lower.image, target) == "dynamic" ||
			typeNameAtFlow(lower.image, source) == "dynamic" {
			continue
		}
		pairs = append(pairs, pair{target: target, source: source})
	}
	frozenTargets := make(map[uint32]bool)
	frozenInjections := make(map[[2]uint32]bool)
	for _, current := range pairs {
		targetName := typeNameAtFlow(lower.image, current.target)
		sourceName := typeNameAtFlow(lower.image, current.source)
		members, ok, err := resolveFlowUnionMembers(
			targetName,
			lower.unionTypes,
			lower.unionAliases,
			make(map[string]bool),
		)
		if err != nil {
			return err
		}
		if !ok {
			continue
		}
		matching := make([]string, 0, 1)
		for _, member := range members {
			if flowUnionMemberMatches(sourceName, member) ||
				lower.flowTypeConforms(sourceName, member) {
				matching = append(matching, member)
			}
		}
		if len(matching) != 1 {
			continue
		}
		if !frozenTargets[current.target] {
			start := uint32(len(lower.image.UnionMembers))
			for _, member := range members {
				lower.image.UnionMembers = append(
					lower.image.UnionMembers,
					lower.tables.typeIndex(member),
				)
			}
			lower.image.UnionTypes = append(
				lower.image.UnionTypes,
				semanticabi.UnionTypeRecord{
					Type: current.target, MemberStart: start,
					MemberCount: uint32(len(members)),
				},
			)
			frozenTargets[current.target] = true
		}
		memberType := lower.tables.typeIndex(matching[0])
		key := [2]uint32{current.target, current.source}
		if frozenInjections[key] {
			continue
		}
		lower.image.UnionInjections = append(
			lower.image.UnionInjections,
			semanticabi.UnionInjectionRecord{
				UnionType: current.target, SourceType: current.source,
				MemberType: memberType,
			},
		)
		frozenInjections[key] = true
	}
	return nil
}

// Generic struct literals initially carry their nominal constructor name;
// the checked target union supplies the invariant arguments. A base-name
// match is accepted only in that one direction and only when it selects one
// canonical member.
func flowUnionMemberMatches(source, member string) bool {
	if source == member {
		return true
	}
	sourceBase, _, sourceApplied := parseFlowTypeApplication(source)
	memberBase, _, memberApplied := parseFlowTypeApplication(member)
	return !sourceApplied && memberApplied &&
		baseFlowTypeName(sourceBase) == baseFlowTypeName(memberBase)
}

func (lower *lowerer) flowTypeConforms(source, target string) bool {
	interfaceName := baseFlowTypeName(target)
	if !lower.interfaceTypes[interfaceName] {
		return false
	}
	for _, candidate := range lower.interfaceConformances[interfaceName] {
		if source == candidate {
			return true
		}
	}
	return false
}

func resolveFlowUnionMembers(
	name string,
	unions map[string]UnionTypeSpec,
	aliases map[string]unionAliasSpec,
	active map[string]bool,
) ([]string, bool, error) {
	name = strings.TrimSpace(name)
	if active[name] {
		return nil, false, fmt.Errorf(
			"semanticabi flow: recursive union or alias type %s",
			name,
		)
	}
	next := copyFlowTypeSet(active)
	next[name] = true
	if members := splitTopLevelFlowTypes(name, '|'); len(members) > 1 {
		return flattenFlowUnionMembers(members, unions, aliases, next)
	}
	if strings.HasSuffix(name, "?") {
		return []string{"nil", strings.TrimSpace(name[:len(name)-1])}, true, nil
	}
	if strings.HasSuffix(name, "!") {
		return []string{"Error", strings.TrimSpace(name[:len(name)-1])}, true, nil
	}
	base, arguments, applied := parseFlowTypeApplication(name)
	if alias, ok := aliases[baseFlowTypeName(base)]; ok {
		if len(arguments) != len(alias.parameters) {
			return nil, false, nil
		}
		bindings := bindFlowTypeArguments(alias.parameters, arguments)
		target := instantiateFlowType(alias.target, bindings)
		return resolveFlowUnionMembers(target, unions, aliases, next)
	}
	spec, ok := unions[baseFlowTypeName(base)]
	if !ok {
		return nil, false, nil
	}
	if !applied && len(spec.Parameters) != 0 ||
		applied && len(arguments) != len(spec.Parameters) {
		return nil, false, nil
	}
	bindings := bindFlowTypeArguments(spec.Parameters, arguments)
	members := make([]string, 0, len(spec.Members))
	for _, member := range spec.Members {
		members = append(members, instantiateFlowType(member, bindings))
	}
	return flattenFlowUnionMembers(members, unions, aliases, next)
}

func flattenFlowUnionMembers(
	members []string,
	unions map[string]UnionTypeSpec,
	aliases map[string]unionAliasSpec,
	active map[string]bool,
) ([]string, bool, error) {
	result := make([]string, 0, len(members))
	for _, member := range members {
		nested, ok, err := resolveFlowUnionMembers(
			member, unions, aliases, active,
		)
		if err != nil {
			return nil, false, err
		}
		if ok {
			for _, value := range nested {
				result = appendUniqueFlowType(result, value)
			}
			continue
		}
		result = appendUniqueFlowType(result, member)
	}
	return result, true, nil
}

func instantiateFlowType(name string, bindings map[string]string) string {
	name = strings.TrimSpace(name)
	if value := bindings[name]; value != "" {
		return value
	}
	if members := splitTopLevelFlowTypes(name, '|'); len(members) > 1 {
		for index := range members {
			members[index] = instantiateFlowType(members[index], bindings)
		}
		return strings.Join(members, "|")
	}
	if strings.HasSuffix(name, "?") || strings.HasSuffix(name, "!") {
		return instantiateFlowType(name[:len(name)-1], bindings) + name[len(name)-1:]
	}
	base, arguments, applied := parseFlowTypeApplication(name)
	if !applied {
		return name
	}
	for index := range arguments {
		arguments[index] = instantiateFlowType(arguments[index], bindings)
	}
	return base + "<" + strings.Join(arguments, ",") + ">"
}

func parseFlowTypeApplication(name string) (string, []string, bool) {
	depth := 0
	start := -1
	for index, current := range name {
		switch current {
		case '<':
			if depth == 0 {
				start = index
			}
			depth++
		case '>':
			depth--
		}
	}
	if start < 0 || depth != 0 || !strings.HasSuffix(name, ">") {
		return strings.TrimSpace(name), nil, false
	}
	return strings.TrimSpace(name[:start]),
		splitTopLevelFlowTypes(name[start+1:len(name)-1], ','), true
}

func splitTopLevelFlowTypes(value string, delimiter rune) []string {
	depth := 0
	start := 0
	result := make([]string, 0, 2)
	for index, current := range value {
		switch current {
		case '<', '(':
			depth++
		case '>', ')':
			depth--
		default:
			if current == delimiter && depth == 0 {
				result = append(result, strings.TrimSpace(value[start:index]))
				start = index + 1
			}
		}
	}
	result = append(result, strings.TrimSpace(value[start:]))
	return result
}

func bindFlowTypeArguments(parameters, arguments []string) map[string]string {
	result := make(map[string]string, len(parameters))
	for index, parameter := range parameters {
		if index < len(arguments) {
			result[parameter] = arguments[index]
		}
	}
	return result
}

func appendUniqueFlowType(values []string, value string) []string {
	for _, current := range values {
		if current == value {
			return values
		}
	}
	return append(values, value)
}

func copyFlowTypeSet(source map[string]bool) map[string]bool {
	result := make(map[string]bool, len(source)+1)
	for key, value := range source {
		result[key] = value
	}
	return result
}

func typeNameAtFlow(image *semanticabi.Image, typeID uint32) string {
	return image.Strings[image.Types[typeID].Name]
}
