package semanticabi

import "fmt"

func validatePatterns(image *Image) error {
	for index, binding := range image.PatternBinds {
		if int(binding.Name) >= len(image.Strings) ||
			int(binding.Type) >= len(image.Types) {
			return fmt.Errorf(
				"semanticabi: pattern binding %d name or type out of range",
				index,
			)
		}
	}
	for index, pattern := range image.Patterns {
		if pattern.Kind < PatternWildcard || pattern.Kind > PatternArray {
			return fmt.Errorf(
				"semanticabi: pattern %d has invalid kind %d",
				index,
				pattern.Kind,
			)
		}
		if pattern.Flags&^PatternKnownFlags != 0 {
			return fmt.Errorf(
				"semanticabi: pattern %d has unknown flags %#x",
				index,
				pattern.Flags,
			)
		}
		if pattern.Type != NoIndex && int(pattern.Type) >= len(image.Types) {
			return fmt.Errorf(
				"semanticabi: pattern %d type %d out of range",
				index,
				pattern.Type,
			)
		}
		if pattern.Constant != NoIndex &&
			int(pattern.Constant) >= len(image.Constants) {
			return fmt.Errorf(
				"semanticabi: pattern %d constant %d out of range",
				index,
				pattern.Constant,
			)
		}
		if err := validatePatternBindingIndex(
			image,
			"pattern",
			index,
			pattern.Binding,
		); err != nil {
			return err
		}
		if pattern.Child != NoIndex && int(pattern.Child) >= len(image.Patterns) {
			return fmt.Errorf(
				"semanticabi: pattern %d child %d out of range",
				index,
				pattern.Child,
			)
		}
		if err := validateRange(
			"pattern edge",
			index,
			pattern.EdgeStart,
			pattern.EdgeCount,
			len(image.PatternEdges),
		); err != nil {
			return err
		}
		if err := validatePatternBindingIndex(
			image,
			"pattern rest",
			index,
			pattern.RestBinding,
		); err != nil {
			return err
		}
		if err := validatePatternShape(index, pattern); err != nil {
			return err
		}
	}
	for index, edge := range image.PatternEdges {
		if edge.Kind < PatternSelectorNamedField ||
			edge.Kind > PatternSelectorArrayElement {
			return fmt.Errorf(
				"semanticabi: pattern edge %d has invalid kind %d",
				index,
				edge.Kind,
			)
		}
		if edge.Kind == PatternSelectorNamedField &&
			int(edge.Selector) >= len(image.Strings) {
			return fmt.Errorf(
				"semanticabi: pattern edge %d selector %d out of range",
				index,
				edge.Selector,
			)
		}
		if int(edge.Pattern) >= len(image.Patterns) {
			return fmt.Errorf(
				"semanticabi: pattern edge %d child %d out of range",
				index,
				edge.Pattern,
			)
		}
		if err := validatePatternBindingIndex(
			image,
			"pattern edge",
			index,
			edge.Binding,
		); err != nil {
			return err
		}
		if edge.Type != NoIndex && int(edge.Type) >= len(image.Types) {
			return fmt.Errorf(
				"semanticabi: pattern edge %d type %d out of range",
				index,
				edge.Type,
			)
		}
	}
	if err := validatePatternCycles(image); err != nil {
		return err
	}
	ownedClauses := make([]bool, len(image.MatchClauses))
	ownedTargets := make([]bool, len(image.PatternAssignmentTargets))
	for index, site := range image.MatchSites {
		if int(site.Function) >= len(image.Functions) ||
			site.ClauseCount == 0 {
			return fmt.Errorf(
				"semanticabi: match site %d has invalid function or no clauses",
				index,
			)
		}
		if err := validateRange(
			"match site clause",
			index,
			site.ClauseStart,
			site.ClauseCount,
			len(image.MatchClauses),
		); err != nil {
			return err
		}
		for clause := site.ClauseStart; clause < site.ClauseStart+site.ClauseCount; clause++ {
			if ownedClauses[clause] {
				return fmt.Errorf(
					"semanticabi: match clause %d belongs to multiple sites",
					clause,
				)
			}
			ownedClauses[clause] = true
			if image.MatchClauses[clause].Function != site.Function {
				return fmt.Errorf(
					"semanticabi: match site %d crosses function at clause %d",
					index,
					clause,
				)
			}
		}
		if site.Flags&^MatchSiteKnownFlags != 0 {
			return fmt.Errorf(
				"semanticabi: match site %d has unknown flags %#x",
				index,
				site.Flags,
			)
		}
		if site.Flags&MatchSiteFlagAssignment != 0 {
			if site.ClauseCount != 1 {
				return fmt.Errorf(
					"semanticabi: assignment site %d must own one clause",
					index,
				)
			}
			clause := image.MatchClauses[site.ClauseStart]
			if int(clause.Pattern) >= len(image.Patterns) ||
				clause.GuardBlock != NoIndex ||
				image.Patterns[clause.Pattern].Kind != PatternArray {
				return fmt.Errorf(
					"semanticabi: assignment site %d has invalid pattern topology",
					index,
				)
			}
			if site.AssignmentTargetCount != clause.BindingCount {
				return fmt.Errorf(
					"semanticabi: assignment site %d target count differs from bindings",
					index,
				)
			}
			if err := validateRange(
				"assignment site target",
				index,
				site.AssignmentTargetStart,
				site.AssignmentTargetCount,
				len(image.PatternAssignmentTargets),
			); err != nil {
				return err
			}
			function := image.Functions[site.Function]
			for offset := uint32(0); offset < site.AssignmentTargetCount; offset++ {
				targetIndex := site.AssignmentTargetStart + offset
				if ownedTargets[targetIndex] {
					return fmt.Errorf(
						"semanticabi: assignment target %d belongs to multiple sites",
						targetIndex,
					)
				}
				ownedTargets[targetIndex] = true
				target := image.PatternAssignmentTargets[targetIndex]
				if target.Binding != clause.BindingStart+offset ||
					target.Register >= function.RegisterCount ||
					int(target.Type) >= len(image.Types) ||
					image.RegisterTypes[function.RegisterStart+target.Register] != target.Type {
					return fmt.Errorf(
						"semanticabi: assignment target %d has invalid binding, register, or type",
						targetIndex,
					)
				}
				if target.Flags&^PatternAssignmentTargetKnownFlags != 0 ||
					target.Flags&PatternAssignmentTargetNewBinding != 0 &&
						target.Flags&PatternAssignmentTargetCaptured != 0 {
					return fmt.Errorf(
						"semanticabi: assignment target %d has invalid flags %#x",
						targetIndex,
						target.Flags,
					)
				}
				if target.Flags&PatternAssignmentTargetCaptured != 0 {
					if target.Capture >= function.CaptureCount {
						return fmt.Errorf(
							"semanticabi: assignment target %d capture %d out of range",
							targetIndex,
							target.Capture,
						)
					}
				} else if target.Capture != NoIndex {
					return fmt.Errorf(
						"semanticabi: assignment target %d retains a capture without a flag",
						targetIndex,
					)
				}
			}
		} else if site.AssignmentTargetCount != 0 {
			return fmt.Errorf(
				"semanticabi: ordinary match site %d owns assignment targets",
				index,
			)
		}
	}
	for index, owned := range ownedClauses {
		if !owned {
			return fmt.Errorf(
				"semanticabi: match clause %d has no owning site",
				index,
			)
		}
		if err := validateMatchClause(image, index); err != nil {
			return err
		}
	}
	for index, owned := range ownedTargets {
		if !owned {
			return fmt.Errorf(
				"semanticabi: assignment target %d has no owning site",
				index,
			)
		}
	}
	return nil
}

func validatePatternBindingIndex(
	image *Image,
	label string,
	owner int,
	binding uint32,
) error {
	if binding != NoIndex && int(binding) >= len(image.PatternBinds) {
		return fmt.Errorf(
			"semanticabi: %s %d binding %d out of range",
			label,
			owner,
			binding,
		)
	}
	return nil
}

func validatePatternShape(index int, pattern PatternRecord) error {
	switch pattern.Kind {
	case PatternWildcard:
		if pattern.Constant != NoIndex ||
			pattern.Child != NoIndex ||
			pattern.EdgeCount != 0 ||
			pattern.Binding != NoIndex {
			return fmt.Errorf(
				"semanticabi: scalar pattern %d has composite fields",
				index,
			)
		}
	case PatternBinding:
		if pattern.Constant != NoIndex ||
			pattern.Child != NoIndex ||
			pattern.EdgeCount != 0 ||
			pattern.Binding == NoIndex {
			return fmt.Errorf(
				"semanticabi: binding pattern %d has invalid shape",
				index,
			)
		}
	case PatternLiteral:
		if pattern.Constant == NoIndex ||
			pattern.Child != NoIndex ||
			pattern.EdgeCount != 0 {
			return fmt.Errorf(
				"semanticabi: literal pattern %d has invalid shape",
				index,
			)
		}
	case PatternTyped:
		if pattern.Type == NoIndex || pattern.Child == NoIndex ||
			pattern.EdgeCount != 0 {
			return fmt.Errorf(
				"semanticabi: typed pattern %d has invalid shape",
				index,
			)
		}
	case PatternStruct:
		if pattern.Child != NoIndex || pattern.Constant != NoIndex {
			return fmt.Errorf(
				"semanticabi: struct pattern %d has invalid scalar fields",
				index,
			)
		}
	case PatternArray:
		if pattern.Child != NoIndex || pattern.Constant != NoIndex {
			return fmt.Errorf(
				"semanticabi: Array pattern %d has invalid scalar fields",
				index,
			)
		}
		if pattern.Flags&PatternFlagHasRest == 0 &&
			pattern.RestBinding != NoIndex {
			return fmt.Errorf(
				"semanticabi: Array pattern %d binds an absent rest",
				index,
			)
		}
	}
	return nil
}

func validateMatchClause(image *Image, index int) error {
	clause := image.MatchClauses[index]
	if int(clause.Function) >= len(image.Functions) ||
		int(clause.Pattern) >= len(image.Patterns) {
		return fmt.Errorf(
			"semanticabi: match clause %d function or pattern out of range",
			index,
		)
	}
	if err := validateRange(
		"match clause binding",
		index,
		clause.BindingStart,
		clause.BindingCount,
		len(image.PatternBinds),
	); err != nil {
		return err
	}
	function := image.Functions[clause.Function]
	for _, block := range []uint32{
		clause.TestBlock,
		clause.BodyBlock,
		clause.NextBlock,
	} {
		if block >= function.BlockCount {
			return fmt.Errorf(
				"semanticabi: match clause %d block %d out of range",
				index,
				block,
			)
		}
	}
	if clause.GuardBlock != NoIndex &&
		clause.GuardBlock >= function.BlockCount {
		return fmt.Errorf(
			"semanticabi: match clause %d guard block %d out of range",
			index,
			clause.GuardBlock,
		)
	}
	if clause.Flags != 0 {
		return fmt.Errorf(
			"semanticabi: match clause %d has unknown flags %#x",
			index,
			clause.Flags,
		)
	}
	return walkPattern(
		image,
		clause.Pattern,
		func(binding uint32) error {
			if binding == NoIndex {
				return nil
			}
			if binding < clause.BindingStart ||
				binding >= clause.BindingStart+clause.BindingCount {
				return fmt.Errorf(
					"semanticabi: match clause %d uses foreign binding %d",
					index,
					binding,
				)
			}
			return nil
		},
	)
}

func walkPattern(
	image *Image,
	patternID uint32,
	binding func(uint32) error,
) error {
	pattern := image.Patterns[patternID]
	if err := binding(pattern.Binding); err != nil {
		return err
	}
	if err := binding(pattern.RestBinding); err != nil {
		return err
	}
	if pattern.Child != NoIndex {
		if err := walkPattern(image, pattern.Child, binding); err != nil {
			return err
		}
	}
	for index := pattern.EdgeStart; index < pattern.EdgeStart+pattern.EdgeCount; index++ {
		edge := image.PatternEdges[index]
		if err := binding(edge.Binding); err != nil {
			return err
		}
		if err := walkPattern(image, edge.Pattern, binding); err != nil {
			return err
		}
	}
	return nil
}

func validatePatternCycles(image *Image) error {
	state := make([]uint8, len(image.Patterns))
	var visit func(uint32) error
	visit = func(patternID uint32) error {
		switch state[patternID] {
		case 1:
			return fmt.Errorf(
				"semanticabi: pattern %d participates in a cycle",
				patternID,
			)
		case 2:
			return nil
		}
		state[patternID] = 1
		pattern := image.Patterns[patternID]
		if pattern.Child != NoIndex {
			if err := visit(pattern.Child); err != nil {
				return err
			}
		}
		for index := pattern.EdgeStart; index < pattern.EdgeStart+pattern.EdgeCount; index++ {
			if err := visit(image.PatternEdges[index].Pattern); err != nil {
				return err
			}
		}
		state[patternID] = 2
		return nil
	}
	for index := range image.Patterns {
		if err := visit(uint32(index)); err != nil {
			return err
		}
	}
	return nil
}
