package semanticabi

func encodePatterns(
	patterns []PatternRecord,
	edges []PatternEdge,
	bindings []PatternBindingRecord,
	clauses []MatchClauseRecord,
	sites []MatchSiteRecord,
	targets []PatternAssignmentTargetRecord,
) []byte {
	encoder := newEncoder(
		24 + len(patterns)*36 + len(edges)*20 +
			len(bindings)*8 + len(clauses)*36 + len(sites)*24 +
			len(targets)*20,
	)
	encoder.count(len(patterns))
	for _, value := range patterns {
		encoder.u32(uint32(value.Kind))
		encoder.u32(value.Flags)
		encoder.u32(value.Type)
		encoder.u32(value.Constant)
		encoder.u32(value.Binding)
		encoder.u32(value.Child)
		encoder.u32(value.EdgeStart)
		encoder.u32(value.EdgeCount)
		encoder.u32(value.RestBinding)
	}
	encoder.count(len(edges))
	for _, value := range edges {
		encoder.u32(uint32(value.Kind))
		encoder.u32(value.Selector)
		encoder.u32(value.Pattern)
		encoder.u32(value.Binding)
		encoder.u32(value.Type)
	}
	encoder.count(len(bindings))
	for _, value := range bindings {
		encoder.u32(value.Name)
		encoder.u32(value.Type)
	}
	encoder.count(len(clauses))
	for _, value := range clauses {
		encoder.u32(value.Function)
		encoder.u32(value.Pattern)
		encoder.u32(value.BindingStart)
		encoder.u32(value.BindingCount)
		encoder.u32(value.TestBlock)
		encoder.u32(value.GuardBlock)
		encoder.u32(value.BodyBlock)
		encoder.u32(value.NextBlock)
		encoder.u32(value.Flags)
	}
	encoder.count(len(sites))
	for _, value := range sites {
		encoder.u32(value.Function)
		encoder.u32(value.ClauseStart)
		encoder.u32(value.ClauseCount)
		encoder.u32(value.AssignmentTargetStart)
		encoder.u32(value.AssignmentTargetCount)
		encoder.u32(value.Flags)
	}
	encoder.count(len(targets))
	for _, value := range targets {
		encoder.u32(value.Binding)
		encoder.u32(value.Register)
		encoder.u32(value.Type)
		encoder.u32(value.Capture)
		encoder.u32(value.Flags)
	}
	return encoder.data
}

func decodePatterns(data []byte) (
	[]PatternRecord,
	[]PatternEdge,
	[]PatternBindingRecord,
	[]MatchClauseRecord,
	[]MatchSiteRecord,
	[]PatternAssignmentTargetRecord,
	error,
) {
	decoder := newDecoder("patterns", data)
	patternCount, err := decoder.count()
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	var patterns []PatternRecord
	if patternCount != 0 {
		patterns = make([]PatternRecord, patternCount)
	}
	for index := range patterns {
		kind, readErr := decoder.u32()
		if readErr != nil {
			return nil, nil, nil, nil, nil, nil, readErr
		}
		patterns[index].Kind = PatternKind(kind)
		fields := []*uint32{
			&patterns[index].Flags,
			&patterns[index].Type,
			&patterns[index].Constant,
			&patterns[index].Binding,
			&patterns[index].Child,
			&patterns[index].EdgeStart,
			&patterns[index].EdgeCount,
			&patterns[index].RestBinding,
		}
		for _, field := range fields {
			if *field, err = decoder.u32(); err != nil {
				return nil, nil, nil, nil, nil, nil, err
			}
		}
	}
	edgeCount, err := decoder.count()
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	var edges []PatternEdge
	if edgeCount != 0 {
		edges = make([]PatternEdge, edgeCount)
	}
	for index := range edges {
		kind, readErr := decoder.u32()
		if readErr != nil {
			return nil, nil, nil, nil, nil, nil, readErr
		}
		edges[index].Kind = PatternSelectorKind(kind)
		fields := []*uint32{
			&edges[index].Selector,
			&edges[index].Pattern,
			&edges[index].Binding,
			&edges[index].Type,
		}
		for _, field := range fields {
			if *field, err = decoder.u32(); err != nil {
				return nil, nil, nil, nil, nil, nil, err
			}
		}
	}
	bindingCount, err := decoder.count()
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	var bindings []PatternBindingRecord
	if bindingCount != 0 {
		bindings = make([]PatternBindingRecord, bindingCount)
	}
	for index := range bindings {
		if bindings[index].Name, err = decoder.u32(); err != nil {
			return nil, nil, nil, nil, nil, nil, err
		}
		if bindings[index].Type, err = decoder.u32(); err != nil {
			return nil, nil, nil, nil, nil, nil, err
		}
	}
	clauseCount, err := decoder.count()
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	var clauses []MatchClauseRecord
	if clauseCount != 0 {
		clauses = make([]MatchClauseRecord, clauseCount)
	}
	for index := range clauses {
		fields := []*uint32{
			&clauses[index].Function,
			&clauses[index].Pattern,
			&clauses[index].BindingStart,
			&clauses[index].BindingCount,
			&clauses[index].TestBlock,
			&clauses[index].GuardBlock,
			&clauses[index].BodyBlock,
			&clauses[index].NextBlock,
			&clauses[index].Flags,
		}
		for _, field := range fields {
			if *field, err = decoder.u32(); err != nil {
				return nil, nil, nil, nil, nil, nil, err
			}
		}
	}
	siteCount, err := decoder.count()
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	var sites []MatchSiteRecord
	if siteCount != 0 {
		sites = make([]MatchSiteRecord, siteCount)
	}
	for index := range sites {
		fields := []*uint32{
			&sites[index].Function,
			&sites[index].ClauseStart,
			&sites[index].ClauseCount,
			&sites[index].AssignmentTargetStart,
			&sites[index].AssignmentTargetCount,
			&sites[index].Flags,
		}
		for _, field := range fields {
			if *field, err = decoder.u32(); err != nil {
				return nil, nil, nil, nil, nil, nil, err
			}
		}
	}
	targetCount, err := decoder.count()
	if err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	var targets []PatternAssignmentTargetRecord
	if targetCount != 0 {
		targets = make([]PatternAssignmentTargetRecord, targetCount)
	}
	for index := range targets {
		fields := []*uint32{
			&targets[index].Binding,
			&targets[index].Register,
			&targets[index].Type,
			&targets[index].Capture,
			&targets[index].Flags,
		}
		for _, field := range fields {
			if *field, err = decoder.u32(); err != nil {
				return nil, nil, nil, nil, nil, nil, err
			}
		}
	}
	if err := decoder.finish(); err != nil {
		return nil, nil, nil, nil, nil, nil, err
	}
	return patterns, edges, bindings, clauses, sites, targets, nil
}
