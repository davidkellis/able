package programlower

import (
	"fmt"
	"path/filepath"
	goruntime "runtime"
	"sort"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
	"able/interpreter-go/pkg/driver"
)

func TestMoveValueImageShapeFeasibility(t *testing.T) {
	applications := []string{
		"channel_rollup",
		"concurrent_document_pipeline",
		"sensor_calibration",
	}
	totals := make([]moveValueShapeCounts, 0, len(applications))
	for index, name := range applications {
		program := loadMoveValueShapeProgram(t, name, uint64(15_100+index))
		counts := classifyMoveValueShape(t, program)
		t.Logf(
			"%s moves=%d identity=%d last_use_same_type=%d last_use_type_change=%d other=%d cross_block=%d later_use=%d dest_interfere=%d no_writer=%d not_dest_write=%d",
			name,
			counts.total,
			counts.identity,
			counts.lastUseSameType,
			counts.lastUseTypeChange,
			counts.other,
			counts.crossBlock,
			counts.laterUse,
			counts.destInterfere,
			counts.noWriter,
			counts.notDestWrite,
		)
		t.Logf("%s last_use_same_type producers: %s", name, formatCountMap(counts.sameTypeProducers))
		t.Logf("%s last_use_type_change producers: %s", name, formatCountMap(counts.typeChangeProducers))
		t.Logf("%s other producers: %s", name, formatCountMap(counts.otherProducers))
		if counts.total == 0 {
			t.Fatalf("%s has no MoveValue instructions", name)
		}
		totals = append(totals, counts)
	}
	sameType := 0
	for _, counts := range totals {
		if counts.lastUseSameType > 0 {
			sameType++
		}
	}
	t.Logf("applications with same-type last-use retarget candidates: %d/%d", sameType, len(totals))
	if sameType != len(totals) {
		t.Fatalf("same-type last-use reach %d/%d", sameType, len(totals))
	}
}

type moveValueShapeCounts struct {
	total               int
	identity            int
	lastUseSameType     int
	lastUseTypeChange   int
	other               int
	crossBlock          int
	laterUse            int
	destInterfere       int
	noWriter            int
	notDestWrite        int
	sameTypeProducers   map[string]int
	typeChangeProducers map[string]int
	otherProducers      map[string]int
}

func classifyMoveValueShape(t *testing.T, program *semanticabi.ProgramImage) moveValueShapeCounts {
	t.Helper()
	counts := moveValueShapeCounts{
		sameTypeProducers:   make(map[string]int),
		typeChangeProducers: make(map[string]int),
		otherProducers:      make(map[string]int),
	}
	for functionIndex, function := range program.Functions {
		if len(function.Code) == 0 {
			continue
		}
		image, err := semanticabi.Decode(function.Code)
		if err != nil {
			t.Fatalf("function %d decode: %v", functionIndex, err)
		}
		reads := registerReadMap(image)
		for index, instruction := range image.Instructions {
			if instruction.Opcode != semanticabi.OpMoveValue || len(instruction.Operands) < 2 {
				continue
			}
			counts.total++
			dst, src := instruction.Operands[0], instruction.Operands[1]
			if dst == src {
				counts.identity++
				continue
			}
			kind, writer := classifyLastUse(image, index, src, dst, reads)
			producer := "none"
			if writer >= 0 {
				producer = opcodeName(image.Instructions[writer].Opcode)
			}
			switch kind {
			case lastUseKindSameBlock:
				if registerType(image, dst) == registerType(image, src) {
					counts.lastUseSameType++
					counts.sameTypeProducers[producer]++
				} else {
					counts.lastUseTypeChange++
					counts.typeChangeProducers[producer]++
				}
			case lastUseKindCrossBlock:
				counts.other++
				counts.crossBlock++
				counts.otherProducers[producer]++
			case lastUseKindLaterUse:
				counts.other++
				counts.laterUse++
				counts.otherProducers[producer]++
			case lastUseKindDestInterfere:
				counts.other++
				counts.destInterfere++
				counts.otherProducers[producer]++
			case lastUseKindNoWriter:
				counts.other++
				counts.noWriter++
				counts.otherProducers[producer]++
			default:
				counts.other++
				counts.notDestWrite++
				counts.otherProducers[producer]++
			}
		}
	}
	return counts
}

const (
	lastUseKindSameBlock lastUseKind = iota
	lastUseKindCrossBlock
	lastUseKindLaterUse
	lastUseKindDestInterfere
	lastUseKindNoWriter
	lastUseKindNotDestWrite
)

type lastUseKind int

func classifyLastUse(image *semanticabi.Image, moveIndex int, src, dst uint32, reads map[uint32][]int) (lastUseKind, int) {
	writer := -1
	crossed := false
	for index := moveIndex - 1; index >= 0; index-- {
		if instructionWrites(image.Instructions[index], src) {
			writer = index
			break
		}
		if image.Instructions[index].Block != image.Instructions[moveIndex].Block {
			crossed = true
		}
	}
	if writer < 0 {
		return lastUseKindNoWriter, writer
	}
	if !instructionWritesDest(image.Instructions[writer], src) {
		return lastUseKindNotDestWrite, writer
	}
	if destInterferes(image.Instructions[writer], image.Instructions[writer+1:moveIndex], dst) {
		return lastUseKindDestInterfere, writer
	}
	for _, use := range reads[src] {
		if use != moveIndex {
			return lastUseKindLaterUse, writer
		}
	}
	if crossed || image.Instructions[writer].Block != image.Instructions[moveIndex].Block {
		return lastUseKindCrossBlock, writer
	}
	return lastUseKindSameBlock, writer
}

func destInterferes(producer semanticabi.Instruction, between []semanticabi.Instruction, dest uint32) bool {
	if instructionWritesOtherDest(producer, dest) {
		return true
	}
	for _, instruction := range between {
		if instructionWrites(instruction, dest) || instructionReadsRegister(instruction, dest) {
			return true
		}
	}
	return false
}

func instructionWritesOtherDest(instruction semanticabi.Instruction, dest uint32) bool {
	descriptor, ok := semanticabi.OpByCode(instruction.Opcode)
	if !ok {
		return false
	}
	for _, write := range descriptor.Writes {
		if int(write) >= len(instruction.Operands) {
			continue
		}
		if instruction.Operands[write] == dest {
			return true
		}
	}
	return false
}

func instructionReadsRegister(instruction semanticabi.Instruction, register uint32) bool {
	for _, current := range instructionReadRegisters(instruction) {
		if current == register {
			return true
		}
	}
	return false
}

func opcodeName(opcode uint16) string {
	descriptor, ok := semanticabi.OpByCode(opcode)
	if !ok {
		return "unknown"
	}
	return descriptor.Name
}

func formatCountMap(counts map[string]int) string {
	if len(counts) == 0 {
		return "{}"
	}
	keys := make([]string, 0, len(counts))
	for key := range counts {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", key, counts[key]))
	}
	return strings.Join(parts, " ")
}

func registerReadMap(image *semanticabi.Image) map[uint32][]int {
	reads := make(map[uint32][]int)
	for index, instruction := range image.Instructions {
		for _, register := range instructionReadRegisters(instruction) {
			reads[register] = append(reads[register], index)
		}
	}
	return reads
}

func instructionWritesDest(instruction semanticabi.Instruction, register uint32) bool {
	descriptor, ok := semanticabi.OpByCode(instruction.Opcode)
	if !ok {
		return false
	}
	for _, write := range descriptor.Writes {
		if int(write) < len(instruction.Operands) && instruction.Operands[write] == register {
			return true
		}
	}
	return false
}

func instructionWrites(instruction semanticabi.Instruction, register uint32) bool {
	return instructionWritesDest(instruction, register)
}

func instructionReadRegisters(instruction semanticabi.Instruction) []uint32 {
	descriptor, ok := semanticabi.OpByCode(instruction.Opcode)
	if !ok {
		return nil
	}
	writes := make(map[int]bool, len(descriptor.Writes))
	for _, write := range descriptor.Writes {
		writes[int(write)] = true
	}
	reads := make([]uint32, 0)
	for index, kind := range descriptor.Operands {
		if kind != semanticabi.OperandRegister || writes[index] || index >= len(instruction.Operands) {
			continue
		}
		reads = append(reads, instruction.Operands[index])
	}
	if descriptor.Variadic == semanticabi.OperandRegister {
		start := len(descriptor.Operands)
		for index := start; index < len(instruction.Operands); index++ {
			if writes[index] {
				continue
			}
			reads = append(reads, instruction.Operands[index])
		}
	}
	return reads
}

func registerType(image *semanticabi.Image, register uint32) uint32 {
	if image == nil || len(image.Functions) == 0 {
		return semanticabi.NoIndex
	}
	start := image.Functions[0].RegisterStart
	index := start + register
	if int(index) >= len(image.RegisterTypes) {
		return semanticabi.NoIndex
	}
	return image.RegisterTypes[index]
}

func loadMoveValueShapeProgram(t *testing.T, name string, id uint64) *semanticabi.ProgramImage {
	t.Helper()
	_, sourceFile, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate programlower test")
	}
	projectRoot := filepath.Clean(filepath.Join(
		filepath.Dir(sourceFile),
		"..", "..", "..", "..", "..", "..",
	))
	loader, err := driver.NewLoader([]driver.SearchPath{
		{Path: filepath.Join(projectRoot, "v12", "kernel", "src"), Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
		{Path: filepath.Join(projectRoot, "..", "able-stdlib", "src"), Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	entry := filepath.Join(projectRoot, "v12", "examples", "benchmarks", name, name+".able")
	loaded, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	program, coverage, _, err := LowerProgramWithCheck(loaded, projectRoot, id, Options{
		HostFunctions: map[string]string{"able.math.hypot": "f64"},
		HostEffects: map[string]HostEffectSpec{
			"fs_read_lines_prefix_text_fast": {ReturnType: "IOError|String", EffectKind: semanticabi.ProgramEffectFile},
			"fs_split_lines_fast":            {ReturnType: "Array<String>", EffectKind: semanticabi.ProgramEffectFile},
		},
	})
	if err != nil {
		t.Fatalf("LowerProgram: %v; coverage=%#v", err, coverage)
	}
	return program
}
