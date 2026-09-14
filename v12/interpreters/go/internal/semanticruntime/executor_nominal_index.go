package semanticruntime

import "able/interpreter-go/internal/semanticabi"

type nominalMemberKey struct {
	owner string
	name  string
}

type nominalMemberResolution struct {
	function  uint32
	ambiguous bool
}

// indexNominalProgram prepares the immutable owner/member relation before any
// reachable code is compiled. Program images are frozen for an Executor, so
// the tables need no invalidation or synchronization during execution.
func (executor *Executor) indexNominalProgram() {
	aliasCount := 0
	for _, definition := range executor.program.Definitions {
		if definition.Kind == semanticabi.ProgramDefinitionTypeAlias &&
			definition.TargetType != semanticabi.NoIndex {
			aliasCount++
		}
	}
	owners := make(map[string]string, aliasCount)
	for _, definition := range executor.program.Definitions {
		if definition.Kind != semanticabi.ProgramDefinitionTypeAlias ||
			definition.TargetType == semanticabi.NoIndex {
			continue
		}
		name := baseTypeName(executor.symbol(definition.Name))
		if name != "" {
			owners[name] = executor.scanProgramOwner(name)
		}
	}
	executor.nominalOwners = owners

	members := make(map[nominalMemberKey]nominalMemberResolution)
	for _, definition := range executor.program.Definitions {
		if definition.TargetType == semanticabi.NoIndex {
			continue
		}
		owner := executor.normalizeProgramOwner(executor.symbol(
			executor.program.Types[definition.TargetType].Name,
		))
		for offset := uint32(0); offset < definition.MemberCount; offset++ {
			member := executor.program.DefinitionMembers[definition.MemberStart+offset]
			if member.Kind != semanticabi.ProgramDefinitionMemberMethod ||
				member.Function == semanticabi.NoIndex {
				continue
			}
			key := nominalMemberKey{owner: owner, name: executor.symbol(member.Name)}
			current, exists := members[key]
			if !exists {
				members[key] = nominalMemberResolution{function: member.Function}
				continue
			}
			if current.function != member.Function {
				current.ambiguous = true
				members[key] = current
			}
		}
	}
	executor.nominalMembers = members
}
