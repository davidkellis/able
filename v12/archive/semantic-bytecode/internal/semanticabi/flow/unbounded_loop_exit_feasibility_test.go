package flow

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/parser"
)

// This test-only model proves the production control-flow rule independently:
// an unbounded loop without a loop-scoped break has no continuation edge. It
// deliberately models numeric blocks and edges only.
const loopExitModelVersion uint32 = 1

const (
	loopExitBlockJump uint32 = iota + 1
	loopExitBlockBranch
	loopExitBlockReturn
	loopExitBlockRaise
	loopExitBlockContinue
)

const (
	loopExitBlockDead uint32 = 1 << iota
	loopExitBlockEffect
	loopExitBlockKnownFlags = loopExitBlockDead | loopExitBlockEffect
)

type loopExitProgram struct {
	ID         uint32
	Name       uint32
	BlockStart uint32
	BlockCount uint32
	Entry      uint32
	LoopHeader uint32
	Exit       uint32
	DeadStart  uint32
	DeadCount  uint32
}

type loopExitBlock struct {
	ID        uint32
	EdgeStart uint32
	EdgeCount uint32
	Kind      uint32
	Flags     uint32
}

type loopExitModel struct {
	Symbols  []string
	Programs []loopExitProgram
	Blocks   []loopExitBlock
	Edges    []uint32
}

func TestUnboundedLoopExitModelProvesThreeUnlikeDeadContinuations(t *testing.T) {
	model := buildLoopExitModel()
	if err := validateLoopExitModel(model); err != nil {
		t.Fatal(err)
	}
	encoded, err := encodeLoopExitModel(model)
	if err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 3; run++ {
		again, err := encodeLoopExitModel(buildLoopExitModel())
		if err != nil || !bytes.Equal(encoded, again) {
			t.Fatalf("run %d deterministic encoding: %v", run+1, err)
		}
	}
	decoded, err := decodeLoopExitModel(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(decoded, model) {
		t.Fatal("numeric loop-exit model changed across round trip")
	}
	if len(model.Programs) != 3 || len(model.Blocks) != 17 || len(model.Edges) != 13 {
		t.Fatalf("model census programs=%d blocks=%d edges=%d bytes=%d",
			len(model.Programs), len(model.Blocks), len(model.Edges), len(encoded))
	}
	for _, program := range model.Programs {
		reachable := loopExitReachable(model, program)
		if reachable[program.Exit] {
			t.Fatalf("%s exit %d is reachable", model.Symbols[program.Name], program.Exit)
		}
		for block := program.DeadStart; block < program.DeadStart+program.DeadCount; block++ {
			if reachable[block] {
				t.Fatalf("%s dead continuation %d is reachable", model.Symbols[program.Name], block)
			}
		}
	}
}

func TestUnboundedLoopExitModelRejectsBreaksMissingEdgesAndMalformedOwnership(t *testing.T) {
	base := buildLoopExitModel()
	tests := []struct {
		name   string
		mutate func(*loopExitModel)
	}{
		{"break reaches exit", func(model *loopExitModel) { model.Edges[2] = model.Programs[0].Exit }},
		{"missing branch edge", func(model *loopExitModel) { model.Blocks[1].EdgeCount = 1 }},
		{"unowned unreachable block", func(model *loopExitModel) { model.Blocks[4].Flags = 0 }},
		{"dead block owns reachable effect", func(model *loopExitModel) { model.Blocks[2].Flags |= loopExitBlockDead }},
		{"invalid edge target", func(model *loopExitModel) { model.Edges[0] = 999 }},
		{"noncontiguous block id", func(model *loopExitModel) { model.Blocks[0].ID = 2 }},
		{"invalid symbol", func(model *loopExitModel) { model.Programs[0].Name = 99 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			model := cloneLoopExitModel(base)
			test.mutate(&model)
			first := validateLoopExitModel(model)
			second := validateLoopExitModel(model)
			if first == nil || second == nil || first.Error() != second.Error() {
				t.Fatalf("validation errors = %v and %v", first, second)
			}
		})
	}
}

func TestUnboundedLoopExitLiveLoweringAdmitsUnlikeShapesAndPreservesBreaks(t *testing.T) {
	source := []byte(`package loop_exit_witness

fn branch_returns(flag: bool) -> i32 {
  loop {
    if flag { return 1 }
    return 2
  }
  3
}

fn return_or_continue(flag: bool) -> i32 {
  loop {
    if flag { return 4 }
    continue
  }
  5
}

fn nested_returns_or_continues(first: bool, second: bool) -> i32 {
  loop {
    if first {
      if second { return 6 }
      return 7
    }
    continue
  }
  8
}

fn nested_break_belongs_to_inner_loop(flag: bool) -> i32 {
  loop {
    loop { break }
    if flag { return 10 }
    continue
  }
  11
}

fn callable_break_belongs_to_callable(flag: bool) -> i32 {
  loop {
    fn() -> i32 { loop { break 12 } }
    if flag { return 13 }
    continue
  }
  14
}

fn unreachable_break_creates_no_exit(flag: bool) -> i32 {
  loop {
    if flag { return 15 }
    continue
    break
  }
  16
}

fn break_reaches_continuation(flag: bool) -> i32 {
  loop {
    if flag { break }
    continue
  }
  9
}
`)
	moduleParser, err := parser.NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer moduleParser.Close()
	module, err := moduleParser.ParseModule(source)
	if err != nil {
		t.Fatal(err)
	}
	for index, name := range []string{
		"branch_returns", "return_or_continue", "nested_returns_or_continues",
		"nested_break_belongs_to_inner_loop", "callable_break_belongs_to_callable",
	} {
		function := loopExitFunction(module, name)
		loop, trailing := loopExitCandidate(function)
		if loop == nil || !trailing || loopScopedBreaks(loop.Body) != 0 {
			t.Fatalf("%s candidate loop=%p trailing=%t breaks=%d",
				name, loop, trailing, loopScopedBreaks(loop.Body))
		}
		image, coverage, err := LowerFunction(
			module, name, "loop_exit_witness.able", uint64(9_600+index),
		)
		if err != nil || !coverage.Complete() || len(image.Functions) != 1 ||
			image.Functions[0].Flags&semanticabi.FunctionFlagFlowValidated == 0 {
			t.Fatalf("%s lowering: image=%p coverage=%+v err=%v", name, image, coverage, err)
		}
		trailingLine := function.Body.Body[len(function.Body.Body)-1].Span().Start.Line
		if imageHasLoadAtLine(image, trailingLine) {
			t.Fatalf("%s emitted dead post-loop expression on line %d", name, trailingLine)
		}
	}
	unreachableBreak := loopExitFunction(module, "unreachable_break_creates_no_exit")
	loop, trailing := loopExitCandidate(unreachableBreak)
	if loop == nil || !trailing || loopScopedBreaks(loop.Body) != 1 {
		t.Fatalf("unreachable-break loop=%p trailing=%t source_breaks=%d",
			loop, trailing, loopScopedBreaks(loop.Body))
	}
	image, coverage, err := LowerFunction(
		module, "unreachable_break_creates_no_exit", "loop_exit_witness.able", 9_605,
	)
	if err != nil || !coverage.Complete() || len(image.Functions) != 1 ||
		image.Functions[0].Flags&semanticabi.FunctionFlagFlowValidated == 0 {
		t.Fatalf("unreachable-break lowering: image=%p coverage=%+v err=%v", image, coverage, err)
	}
	trailingLine := unreachableBreak.Body.Body[len(unreachableBreak.Body.Body)-1].Span().Start.Line
	if imageHasLoadAtLine(image, trailingLine) {
		t.Fatalf("unreachable break manufactured continuation on line %d", trailingLine)
	}
	withBreak := loopExitFunction(module, "break_reaches_continuation")
	loop, trailing = loopExitCandidate(withBreak)
	if loop == nil || !trailing || loopScopedBreaks(loop.Body) != 1 {
		t.Fatalf("break counterexample loop=%p trailing=%t breaks=%d",
			loop, trailing, loopScopedBreaks(loop.Body))
	}
	image, coverage, err = LowerFunction(
		module, "break_reaches_continuation", "loop_exit_witness.able", 9_606,
	)
	if err != nil || !coverage.Complete() || len(image.Functions) != 1 ||
		image.Functions[0].Flags&semanticabi.FunctionFlagFlowValidated == 0 {
		t.Fatalf("break counterexample lowering: image=%p coverage=%+v err=%v", image, coverage, err)
	}
	trailingLine = withBreak.Body.Body[len(withBreak.Body.Body)-1].Span().Start.Line
	if !imageHasLoadAtLine(image, trailingLine) {
		t.Fatalf("break continuation on line %d was not emitted", trailingLine)
	}
}

func imageHasLoadAtLine(image *semanticabi.Image, line int) bool {
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpLoadConst ||
			int(instruction.Source) >= len(image.Sources) {
			continue
		}
		if image.Sources[instruction.Source].StartLine == uint32(line) {
			return true
		}
	}
	return false
}

func buildLoopExitModel() loopExitModel {
	model := loopExitModel{Symbols: []string{
		"branch-returns", "return-or-continue", "nested-returns-or-continues",
	}}
	appendLoopExitProgram(&model, 0, []loopExitBlock{
		{Kind: loopExitBlockJump}, {Kind: loopExitBlockBranch},
		{Kind: loopExitBlockReturn}, {Kind: loopExitBlockReturn},
		{Kind: loopExitBlockReturn, Flags: loopExitBlockDead},
	}, [][]uint32{{1}, {2, 3}, nil, nil, nil}, 1, 4)
	appendLoopExitProgram(&model, 1, []loopExitBlock{
		{Kind: loopExitBlockJump}, {Kind: loopExitBlockBranch},
		{Kind: loopExitBlockReturn}, {Kind: loopExitBlockContinue},
		{Kind: loopExitBlockReturn, Flags: loopExitBlockDead | loopExitBlockEffect},
	}, [][]uint32{{1}, {2, 3}, nil, {1}, nil}, 1, 4)
	appendLoopExitProgram(&model, 2, []loopExitBlock{
		{Kind: loopExitBlockJump}, {Kind: loopExitBlockBranch},
		{Kind: loopExitBlockBranch}, {Kind: loopExitBlockContinue},
		{Kind: loopExitBlockReturn, Flags: loopExitBlockEffect},
		{Kind: loopExitBlockRaise},
		{Kind: loopExitBlockReturn, Flags: loopExitBlockDead | loopExitBlockEffect},
	}, [][]uint32{{1}, {2, 3}, {4, 5}, {1}, nil, nil, nil}, 1, 6)
	return model
}

func appendLoopExitProgram(
	model *loopExitModel,
	name uint32,
	blocks []loopExitBlock,
	edges [][]uint32,
	loopHeader, exit uint32,
) {
	start := uint32(len(model.Blocks))
	program := loopExitProgram{
		ID: uint32(len(model.Programs)), Name: name,
		BlockStart: start, BlockCount: uint32(len(blocks)), Entry: start,
		LoopHeader: start + loopHeader, Exit: start + exit,
		DeadStart: start + exit, DeadCount: uint32(len(blocks)) - exit,
	}
	for index := range blocks {
		blocks[index].ID = start + uint32(index)
		blocks[index].EdgeStart = uint32(len(model.Edges))
		blocks[index].EdgeCount = uint32(len(edges[index]))
		for _, target := range edges[index] {
			model.Edges = append(model.Edges, start+target)
		}
		model.Blocks = append(model.Blocks, blocks[index])
	}
	model.Programs = append(model.Programs, program)
}

func validateLoopExitModel(model loopExitModel) error {
	if len(model.Symbols) == 0 || len(model.Programs) == 0 || len(model.Blocks) == 0 {
		return fmt.Errorf("loop-exit model is empty")
	}
	for index, program := range model.Programs {
		if program.ID != uint32(index) || int(program.Name) >= len(model.Symbols) {
			return fmt.Errorf("program %d has invalid identity", index)
		}
		end := program.BlockStart + program.BlockCount
		if program.BlockCount == 0 || int(end) > len(model.Blocks) ||
			program.Entry < program.BlockStart || program.Entry >= end ||
			program.LoopHeader < program.BlockStart || program.LoopHeader >= end ||
			program.Exit < program.BlockStart || program.Exit >= end ||
			program.DeadStart != program.Exit || program.DeadCount == 0 ||
			program.DeadStart+program.DeadCount != end {
			return fmt.Errorf("program %d has invalid block ownership", index)
		}
		reachable := loopExitReachable(model, program)
		if reachable[program.Exit] {
			return fmt.Errorf("program %d loop exit is reachable", index)
		}
		for block := program.BlockStart; block < end; block++ {
			record := model.Blocks[block]
			if record.ID != block || record.Flags&^loopExitBlockKnownFlags != 0 ||
				int(record.EdgeStart+record.EdgeCount) > len(model.Edges) {
				return fmt.Errorf("program %d block %d is malformed", index, block)
			}
			wantEdges := uint32(0)
			switch record.Kind {
			case loopExitBlockJump, loopExitBlockContinue:
				wantEdges = 1
			case loopExitBlockBranch:
				wantEdges = 2
			case loopExitBlockReturn, loopExitBlockRaise:
			default:
				return fmt.Errorf("program %d block %d has invalid terminator", index, block)
			}
			if record.EdgeCount != wantEdges {
				return fmt.Errorf("program %d block %d has invalid successor count", index, block)
			}
			for edge := record.EdgeStart; edge < record.EdgeStart+record.EdgeCount; edge++ {
				target := model.Edges[edge]
				if target < program.BlockStart || target >= end {
					return fmt.Errorf("program %d block %d has foreign edge", index, block)
				}
			}
			dead := block >= program.DeadStart
			if dead != (record.Flags&loopExitBlockDead != 0) || reachable[block] == dead {
				return fmt.Errorf("program %d block %d has invalid dead ownership", index, block)
			}
		}
	}
	return nil
}

func loopExitReachable(model loopExitModel, program loopExitProgram) map[uint32]bool {
	reachable := make(map[uint32]bool)
	work := []uint32{program.Entry}
	for len(work) != 0 {
		block := work[len(work)-1]
		work = work[:len(work)-1]
		if reachable[block] || block < program.BlockStart || block >= program.BlockStart+program.BlockCount {
			continue
		}
		reachable[block] = true
		record := model.Blocks[block]
		work = append(work, model.Edges[record.EdgeStart:record.EdgeStart+record.EdgeCount]...)
	}
	return reachable
}

func encodeLoopExitModel(model loopExitModel) ([]byte, error) {
	if err := validateLoopExitModel(model); err != nil {
		return nil, err
	}
	buffer := bytes.NewBuffer(nil)
	values := []uint32{loopExitModelVersion, uint32(len(model.Symbols)), uint32(len(model.Programs)), uint32(len(model.Blocks)), uint32(len(model.Edges))}
	for _, value := range values {
		_ = binary.Write(buffer, binary.LittleEndian, value)
	}
	for _, symbol := range model.Symbols {
		_ = binary.Write(buffer, binary.LittleEndian, uint32(len(symbol)))
		_, _ = buffer.WriteString(symbol)
	}
	for _, program := range model.Programs {
		_ = binary.Write(buffer, binary.LittleEndian, program)
	}
	for _, block := range model.Blocks {
		_ = binary.Write(buffer, binary.LittleEndian, block)
	}
	for _, edge := range model.Edges {
		_ = binary.Write(buffer, binary.LittleEndian, edge)
	}
	return buffer.Bytes(), nil
}

func decodeLoopExitModel(data []byte) (loopExitModel, error) {
	reader := bytes.NewReader(data)
	counts := make([]uint32, 5)
	for index := range counts {
		if err := binary.Read(reader, binary.LittleEndian, &counts[index]); err != nil {
			return loopExitModel{}, err
		}
	}
	if counts[0] != loopExitModelVersion {
		return loopExitModel{}, fmt.Errorf("unsupported loop-exit model version %d", counts[0])
	}
	model := loopExitModel{
		Symbols: make([]string, counts[1]), Programs: make([]loopExitProgram, counts[2]),
		Blocks: make([]loopExitBlock, counts[3]), Edges: make([]uint32, counts[4]),
	}
	for index := range model.Symbols {
		var size uint32
		if err := binary.Read(reader, binary.LittleEndian, &size); err != nil || uint64(size) > uint64(reader.Len()) {
			return loopExitModel{}, fmt.Errorf("decode symbol %d", index)
		}
		content := make([]byte, size)
		_, _ = reader.Read(content)
		model.Symbols[index] = string(content)
	}
	for _, value := range []any{&model.Programs, &model.Blocks, &model.Edges} {
		if err := binary.Read(reader, binary.LittleEndian, value); err != nil {
			return loopExitModel{}, err
		}
	}
	if reader.Len() != 0 {
		return loopExitModel{}, fmt.Errorf("loop-exit model has trailing bytes")
	}
	return model, validateLoopExitModel(model)
}

func cloneLoopExitModel(model loopExitModel) loopExitModel {
	model.Symbols = append([]string(nil), model.Symbols...)
	model.Programs = append([]loopExitProgram(nil), model.Programs...)
	model.Blocks = append([]loopExitBlock(nil), model.Blocks...)
	model.Edges = append([]uint32(nil), model.Edges...)
	return model
}

func loopExitFunction(module *ast.Module, name string) *ast.FunctionDefinition {
	if module == nil {
		return nil
	}
	for _, statement := range module.Body {
		if function, ok := statement.(*ast.FunctionDefinition); ok &&
			function.ID != nil && function.ID.Name == name {
			return function
		}
	}
	return nil
}

func loopExitCandidate(function *ast.FunctionDefinition) (*ast.LoopExpression, bool) {
	if function == nil || function.Body == nil {
		return nil, false
	}
	for index, statement := range function.Body.Body {
		if loop, ok := statement.(*ast.LoopExpression); ok {
			return loop, index+1 < len(function.Body.Body)
		}
	}
	return nil, false
}

func loopScopedBreaks(body *ast.BlockExpression) int {
	count := 0
	ast.Walk(body, func(node ast.Node) bool {
		switch node.(type) {
		case *ast.BreakStatement:
			count++
		case *ast.LoopExpression, *ast.WhileLoop, *ast.ForLoop,
			*ast.LambdaExpression, *ast.IteratorLiteral:
			return false
		}
		return true
	})
	return count
}
