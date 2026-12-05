package semanticruntime

import (
	"strings"

	"able/interpreter-go/internal/semanticabi"
)

// indexLateMemberProgram freezes the exact relation used by nominal calls
// whose receiver type was not fixed while compiling the semantic image. This
// is intentionally separate from nominalMembers: definition-member metadata
// can be ambiguous where the executable function relation is unique.
func (executor *Executor) indexLateMemberProgram() {
	aliasTargets := make(map[string][]string)
	for _, definition := range executor.program.Definitions {
		if definition.Kind != semanticabi.ProgramDefinitionTypeAlias ||
			definition.TargetType == semanticabi.NoIndex {
			continue
		}
		alias := baseTypeName(executor.symbol(definition.Name))
		target := baseTypeName(executor.symbol(
			executor.program.Types[definition.TargetType].Name,
		))
		aliasTargets[alias] = append(aliasTargets[alias], target)
	}

	members := make(map[nominalMemberKey]nominalMemberResolution)
	add := func(owner, name string, function uint32) {
		key := nominalMemberKey{owner: owner, name: name}
		current, exists := members[key]
		if !exists {
			members[key] = nominalMemberResolution{function: function}
			return
		}
		if current.function != function {
			current.ambiguous = true
			members[key] = current
		}
	}
	for functionIndex, function := range executor.program.Functions {
		qualified := executor.symbol(function.QualifiedName)
		for dot := strings.IndexByte(qualified, '.'); dot >= 0; {
			owner := baseTypeName(qualified[:dot])
			name := qualified[dot+1:]
			add(owner, name, uint32(functionIndex))
			for _, target := range aliasTargets[owner] {
				add(target, name, uint32(functionIndex))
			}
			next := strings.IndexByte(qualified[dot+1:], '.')
			if next < 0 {
				break
			}
			dot += next + 1
		}
	}
	executor.lateMembers = members
}

func (executor *Executor) lateMemberFunction(
	owner,
	name string,
) (uint32, bool, bool) {
	member, ok := executor.lateMembers[nominalMemberKey{owner: owner, name: name}]
	if !ok {
		return semanticabi.NoIndex, false, false
	}
	if member.ambiguous {
		return 0, false, true
	}
	return member.function, true, false
}
