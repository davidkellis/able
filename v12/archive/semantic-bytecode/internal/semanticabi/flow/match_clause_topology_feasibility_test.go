package flow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

// This test-only model isolates the numeric ownership contract between a match
// site, its contiguous clauses, and the pattern instructions that reference
// them. It deliberately contains no AST, regex, runtime value, or callback.
const matchTopologyModelVersion uint32 = 1

const matchTopologyNoIndex = ^uint32(0)

const (
	matchTopologyPatternTest uint32 = iota + 1
	matchTopologyPatternBind
)

type matchTopologyFunction struct {
	ID         uint32 `json:"id"`
	Name       uint32 `json:"name"`
	SiteStart  uint32 `json:"site_start"`
	SiteCount  uint32 `json:"site_count"`
	BlockStart uint32 `json:"block_start"`
	BlockCount uint32 `json:"block_count"`
}

type matchTopologySite struct {
	ID           uint32 `json:"id"`
	Function     uint32 `json:"function"`
	ClauseStart  uint32 `json:"clause_start"`
	ClauseCount  uint32 `json:"clause_count"`
	FailBlock    uint32 `json:"fail_block"`
	ParentSite   uint32 `json:"parent_site"`
	ParentClause uint32 `json:"parent_clause"`
}

type matchTopologyClause struct {
	ID         uint32 `json:"id"`
	Site       uint32 `json:"site"`
	Offset     uint32 `json:"offset"`
	Function   uint32 `json:"function"`
	TestBlock  uint32 `json:"test_block"`
	GuardBlock uint32 `json:"guard_block"`
	BodyBlock  uint32 `json:"body_block"`
	NextBlock  uint32 `json:"next_block"`
}

type matchTopologyInstruction struct {
	ID           uint32 `json:"id"`
	Kind         uint32 `json:"kind"`
	Function     uint32 `json:"function"`
	Block        uint32 `json:"block"`
	Site         uint32 `json:"site"`
	ClauseOffset uint32 `json:"clause_offset"`
}

type matchTopologyModel struct {
	Version      uint32                     `json:"version"`
	Symbols      []string                   `json:"symbols"`
	Functions    []matchTopologyFunction    `json:"functions"`
	Sites        []matchTopologySite        `json:"sites"`
	Clauses      []matchTopologyClause      `json:"clauses"`
	Instructions []matchTopologyInstruction `json:"instructions"`
}

type matchTopologyClauseShape struct {
	guard  bool
	nested [][]matchTopologyClauseShape
}

type matchTopologyBuilder struct {
	model     matchTopologyModel
	nextBlock uint32
}

func TestMatchClauseTopologyModelProvesReservedRangesForThreePrograms(t *testing.T) {
	model := buildMatchClauseTopologyModel()
	if err := validateMatchClauseTopologyModel(model); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(model)
	if err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 3; run++ {
		again, err := json.Marshal(buildMatchClauseTopologyModel())
		if err != nil || !bytes.Equal(encoded, again) {
			t.Fatalf("run %d deterministic topology encoding: %v", run+1, err)
		}
	}
	var decoded matchTopologyModel
	if err := json.Unmarshal(encoded, &decoded); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, model) {
		t.Fatal("topology model changed across JSON round trip")
	}
	for _, function := range model.Functions {
		if !matchTopologyFunctionNeedsReservation(model, function.ID) {
			t.Fatalf("%s lacks a nested-before-later-clause witness",
				model.Symbols[function.Name])
		}
		interleaved := cloneMatchTopologyModel(t, model)
		interleaveMatchTopologyClauses(t, &interleaved, function.ID)
		if err := validateMatchClauseTopologyModel(interleaved); err == nil {
			t.Fatalf("%s append-as-lowered layout unexpectedly validates",
				model.Symbols[function.Name])
		}
	}
	if len(model.Functions) != 3 || len(model.Sites) != 9 ||
		len(model.Clauses) != 22 || len(model.Instructions) != 44 {
		t.Fatalf("functions=%d sites=%d clauses=%d instructions=%d bytes=%d",
			len(model.Functions), len(model.Sites), len(model.Clauses),
			len(model.Instructions), len(encoded))
	}
	t.Logf("version=%d functions=%d sites=%d clauses=%d instructions=%d encoded_bytes=%d",
		model.Version, len(model.Functions), len(model.Sites), len(model.Clauses),
		len(model.Instructions), len(encoded))
}

func TestMatchClauseTopologyModelRejectsMalformedAndNonEquivalentLayouts(t *testing.T) {
	base := buildMatchClauseTopologyModel()
	tests := []struct {
		name   string
		mutate func(*matchTopologyModel)
	}{
		{"append-as-lowered interleaving", func(model *matchTopologyModel) {
			interleaveMatchTopologyClauses(t, model, 0)
		}},
		{"missing clause span", func(model *matchTopologyModel) {
			model.Sites[0].ClauseCount++
		}},
		{"foreign clause function", func(model *matchTopologyModel) {
			model.Clauses[0].Function = 1
		}},
		{"wrong test block", func(model *matchTopologyModel) {
			model.Instructions[0].Block++
		}},
		{"out of range clause offset", func(model *matchTopologyModel) {
			model.Instructions[0].ClauseOffset = model.Sites[0].ClauseCount
		}},
		{"guard bind emitted in body", func(model *matchTopologyModel) {
			for index := range model.Clauses {
				clause := model.Clauses[index]
				if clause.GuardBlock == matchTopologyNoIndex {
					continue
				}
				for instruction := range model.Instructions {
					current := &model.Instructions[instruction]
					if current.Kind == matchTopologyPatternBind &&
						current.Site == clause.Site && current.ClauseOffset == clause.Offset {
						current.Block = clause.BodyBlock
						return
					}
				}
			}
		}},
		{"broken next-clause edge", func(model *matchTopologyModel) {
			model.Clauses[0].NextBlock = model.Sites[0].FailBlock
		}},
		{"overlapping site range", func(model *matchTopologyModel) {
			model.Sites[1].ClauseStart = model.Sites[0].ClauseStart
		}},
		{"foreign parent site", func(model *matchTopologyModel) {
			model.Sites[1].ParentSite = uint32(len(model.Sites))
		}},
		{"unknown pattern instruction", func(model *matchTopologyModel) {
			model.Instructions[0].Kind = 99
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := cloneMatchTopologyModel(t, base)
			test.mutate(&model)
			first := validateMatchClauseTopologyModel(model)
			second := validateMatchClauseTopologyModel(model)
			if first == nil || second == nil || first.Error() != second.Error() {
				t.Fatalf("validation errors = %v and %v", first, second)
			}
		})
	}

	flat := matchTopologyBuilder{model: matchTopologyModel{
		Version: matchTopologyModelVersion, Symbols: []string{"nested-only-in-last-clause"},
	}}
	flat.appendFunction(0, []matchTopologyClauseShape{
		{}, {nested: [][]matchTopologyClauseShape{{{}, {}}}},
	})
	if err := validateMatchClauseTopologyModel(flat.model); err != nil {
		t.Fatal(err)
	}
	if matchTopologyFunctionNeedsReservation(flat.model, 0) {
		t.Fatal("nested match in the final clause was misclassified as an interleaving candidate")
	}
}

func buildMatchClauseTopologyModel() matchTopologyModel {
	builder := matchTopologyBuilder{model: matchTopologyModel{
		Version: matchTopologyModelVersion,
		Symbols: []string{
			"regex-core-streaming-main",
			"regex-literal-replacement-helper",
			"regex-function-replacement-helper",
		},
	}}
	inner := []matchTopologyClauseShape{{}, {}}
	builder.appendFunction(0, []matchTopologyClauseShape{
		{nested: [][]matchTopologyClauseShape{inner, inner}}, {},
	})
	builder.appendFunction(1, []matchTopologyClauseShape{
		{}, {}, {nested: [][]matchTopologyClauseShape{inner}},
		{nested: [][]matchTopologyClauseShape{inner}},
	})
	builder.appendFunction(2, []matchTopologyClauseShape{
		{}, {}, {guard: true, nested: [][]matchTopologyClauseShape{inner}},
		{nested: [][]matchTopologyClauseShape{inner}},
	})
	return builder.model
}

func (builder *matchTopologyBuilder) appendFunction(
	name uint32,
	shape []matchTopologyClauseShape,
) {
	function := uint32(len(builder.model.Functions))
	start := uint32(len(builder.model.Sites))
	blockStart := builder.nextBlock
	builder.appendSite(function, matchTopologyNoIndex, matchTopologyNoIndex, shape)
	builder.model.Functions = append(builder.model.Functions, matchTopologyFunction{
		ID: function, Name: name, SiteStart: start,
		SiteCount:  uint32(len(builder.model.Sites)) - start,
		BlockStart: blockStart, BlockCount: builder.nextBlock - blockStart,
	})
}

func (builder *matchTopologyBuilder) appendSite(
	function, parentSite, parentClause uint32,
	shape []matchTopologyClauseShape,
) uint32 {
	siteID := uint32(len(builder.model.Sites))
	clauseStart := uint32(len(builder.model.Clauses))
	builder.model.Sites = append(builder.model.Sites, matchTopologySite{
		ID: siteID, Function: function, ClauseStart: clauseStart,
		ClauseCount: uint32(len(shape)), ParentSite: parentSite,
		ParentClause: parentClause,
	})
	for range shape {
		builder.model.Clauses = append(builder.model.Clauses, matchTopologyClause{})
	}
	testBlocks := make([]uint32, len(shape))
	for index := range testBlocks {
		testBlocks[index] = builder.newBlock()
	}
	failBlock := builder.newBlock()
	builder.model.Sites[siteID].FailBlock = failBlock
	for offset, clauseShape := range shape {
		guardBlock := uint32(matchTopologyNoIndex)
		if clauseShape.guard {
			guardBlock = builder.newBlock()
		}
		bodyBlock := builder.newBlock()
		nextBlock := failBlock
		if offset+1 < len(testBlocks) {
			nextBlock = testBlocks[offset+1]
		}
		clauseID := clauseStart + uint32(offset)
		clause := matchTopologyClause{
			ID: clauseID, Site: siteID, Offset: uint32(offset), Function: function,
			TestBlock: testBlocks[offset], GuardBlock: guardBlock,
			BodyBlock: bodyBlock, NextBlock: nextBlock,
		}
		builder.model.Clauses[clauseID] = clause
		builder.appendInstruction(matchTopologyPatternTest, clause.TestBlock, clause)
		bindBlock := clause.BodyBlock
		if clause.GuardBlock != matchTopologyNoIndex {
			bindBlock = clause.GuardBlock
		}
		builder.appendInstruction(matchTopologyPatternBind, bindBlock, clause)
		for _, nested := range clauseShape.nested {
			builder.appendSite(function, siteID, uint32(offset), nested)
		}
	}
	return siteID
}

func (builder *matchTopologyBuilder) appendInstruction(
	kind, block uint32,
	clause matchTopologyClause,
) {
	builder.model.Instructions = append(
		builder.model.Instructions,
		matchTopologyInstruction{
			ID: uint32(len(builder.model.Instructions)), Kind: kind,
			Function: clause.Function, Block: block, Site: clause.Site,
			ClauseOffset: clause.Offset,
		},
	)
}

func (builder *matchTopologyBuilder) newBlock() uint32 {
	result := builder.nextBlock
	builder.nextBlock++
	return result
}

func validateMatchClauseTopologyModel(model matchTopologyModel) error {
	if model.Version != matchTopologyModelVersion || len(model.Functions) == 0 ||
		len(model.Sites) == 0 || len(model.Clauses) == 0 {
		return fmt.Errorf("match topology model has invalid header or empty tables")
	}
	for index, function := range model.Functions {
		if function.ID != uint32(index) || int(function.Name) >= len(model.Symbols) ||
			function.SiteCount == 0 ||
			int(function.SiteStart+function.SiteCount) > len(model.Sites) ||
			function.BlockCount == 0 {
			return fmt.Errorf("function %d has invalid identity or ranges", index)
		}
		for site := function.SiteStart; site < function.SiteStart+function.SiteCount; site++ {
			if model.Sites[site].Function != function.ID {
				return fmt.Errorf("function %d owns foreign site %d", index, site)
			}
		}
	}
	owners := make([]uint32, len(model.Clauses))
	for index := range owners {
		owners[index] = matchTopologyNoIndex
	}
	for index, site := range model.Sites {
		if site.ID != uint32(index) || int(site.Function) >= len(model.Functions) ||
			site.ClauseCount == 0 || int(site.ClauseStart+site.ClauseCount) > len(model.Clauses) {
			return fmt.Errorf("site %d has invalid identity or clause range", index)
		}
		function := model.Functions[site.Function]
		if !matchTopologyBlockOwned(function, site.FailBlock) {
			return fmt.Errorf("site %d fail block is foreign", index)
		}
		if site.ParentSite == matchTopologyNoIndex {
			if site.ParentClause != matchTopologyNoIndex {
				return fmt.Errorf("site %d has partial parent identity", index)
			}
		} else {
			if site.ParentSite >= uint32(len(model.Sites)) || site.ParentSite >= site.ID {
				return fmt.Errorf("site %d has invalid parent", index)
			}
			parent := model.Sites[site.ParentSite]
			if parent.Function != site.Function || site.ParentClause >= parent.ClauseCount {
				return fmt.Errorf("site %d has foreign parent clause", index)
			}
		}
		for offset := uint32(0); offset < site.ClauseCount; offset++ {
			clauseIndex := site.ClauseStart + offset
			if owners[clauseIndex] != matchTopologyNoIndex {
				return fmt.Errorf("clause %d is owned by overlapping sites", clauseIndex)
			}
			owners[clauseIndex] = site.ID
			clause := model.Clauses[clauseIndex]
			if clause.ID != clauseIndex || clause.Site != site.ID || clause.Offset != offset ||
				clause.Function != site.Function {
				return fmt.Errorf("site %d clause %d topology mismatch", site.ID, offset)
			}
			if !matchTopologyBlockOwned(function, clause.TestBlock) ||
				!matchTopologyBlockOwned(function, clause.BodyBlock) ||
				clause.GuardBlock != matchTopologyNoIndex &&
					!matchTopologyBlockOwned(function, clause.GuardBlock) {
				return fmt.Errorf("site %d clause %d owns foreign block", site.ID, offset)
			}
			wantNext := site.FailBlock
			if offset+1 < site.ClauseCount {
				wantNext = model.Clauses[site.ClauseStart+offset+1].TestBlock
			}
			if clause.NextBlock != wantNext {
				return fmt.Errorf("site %d clause %d next edge mismatch", site.ID, offset)
			}
		}
	}
	for index, owner := range owners {
		if owner == matchTopologyNoIndex {
			return fmt.Errorf("clause %d has no site owner", index)
		}
	}
	counts := make([][2]uint32, len(model.Clauses))
	for index, instruction := range model.Instructions {
		if instruction.ID != uint32(index) || instruction.Site >= uint32(len(model.Sites)) {
			return fmt.Errorf("instruction %d has invalid identity or site", index)
		}
		site := model.Sites[instruction.Site]
		if instruction.ClauseOffset >= site.ClauseCount {
			return fmt.Errorf("instruction %d clause offset is out of range", index)
		}
		clause := model.Clauses[site.ClauseStart+instruction.ClauseOffset]
		if instruction.Function != clause.Function {
			return fmt.Errorf("instruction %d function differs from clause", index)
		}
		clauseIndex := site.ClauseStart + instruction.ClauseOffset
		switch instruction.Kind {
		case matchTopologyPatternTest:
			counts[clauseIndex][0]++
			if instruction.Block != clause.TestBlock {
				return fmt.Errorf("instruction %d pattern-test clause topology mismatch", index)
			}
		case matchTopologyPatternBind:
			counts[clauseIndex][1]++
			want := clause.BodyBlock
			if clause.GuardBlock != matchTopologyNoIndex {
				want = clause.GuardBlock
			}
			if instruction.Block != want {
				return fmt.Errorf("instruction %d pattern-bind clause topology mismatch", index)
			}
		default:
			return fmt.Errorf("instruction %d has unknown pattern kind", index)
		}
	}
	for clause, count := range counts {
		if count != [2]uint32{1, 1} {
			return fmt.Errorf("clause %d pattern instruction count = %v", clause, count)
		}
	}
	return nil
}

func matchTopologyBlockOwned(function matchTopologyFunction, block uint32) bool {
	return block >= function.BlockStart && block < function.BlockStart+function.BlockCount
}

func matchTopologyFunctionNeedsReservation(model matchTopologyModel, function uint32) bool {
	for _, site := range model.Sites {
		if site.Function != function || site.ParentSite == matchTopologyNoIndex {
			continue
		}
		parent := model.Sites[site.ParentSite]
		if site.ParentClause+1 < parent.ClauseCount {
			return true
		}
	}
	return false
}

func interleaveMatchTopologyClauses(t *testing.T, model *matchTopologyModel, function uint32) {
	t.Helper()
	for _, nested := range model.Sites {
		if nested.Function != function || nested.ParentSite == matchTopologyNoIndex {
			continue
		}
		parent := model.Sites[nested.ParentSite]
		if nested.ParentClause+1 >= parent.ClauseCount {
			continue
		}
		outerNext := parent.ClauseStart + nested.ParentClause + 1
		model.Clauses[outerNext], model.Clauses[nested.ClauseStart] =
			model.Clauses[nested.ClauseStart], model.Clauses[outerNext]
		model.Clauses[outerNext].ID = outerNext
		model.Clauses[nested.ClauseStart].ID = nested.ClauseStart
		return
	}
	t.Fatalf("function %d has no interleaving witness", function)
}

func cloneMatchTopologyModel(t *testing.T, model matchTopologyModel) matchTopologyModel {
	t.Helper()
	encoded, err := json.Marshal(model)
	if err != nil {
		t.Fatal(err)
	}
	var result matchTopologyModel
	if err := json.Unmarshal(encoded, &result); err != nil {
		t.Fatal(err)
	}
	return result
}
