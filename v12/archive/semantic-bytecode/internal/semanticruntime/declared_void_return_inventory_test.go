package semanticruntime

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

type declaredVoidReturnInventoryRow struct {
	Application      string `json:"application"`
	Function         string `json:"function"`
	ReturnSites      int    `json:"return_sites"`
	VoidReturnSites  int    `json:"void_return_sites"`
	PropagationSites int    `json:"propagation_sites"`
}

func TestDeclaredVoidBroadReturnContractInventory(t *testing.T) {
	applications := []string{
		"array_slice_window",
		"concurrent_audio_voices",
		"concurrent_graph_visitors",
		"concurrent_packet_codecs",
		"concurrent_scene_tiles",
		"concurrent_state_machines",
		"concurrent_stateful_pipeline",
		"concurrent_tree_folds",
		"distance_field",
		"fixed_width_128",
		"future_await_race",
		"versioned_telemetry_pipeline",
	}
	rows := make([]declaredVoidReturnInventoryRow, 0)
	for index, application := range applications {
		program := loadStaticAssociationProgram(t, application, uint64(14_300+index))
		for functionIndex, function := range program.Functions {
			if function.Flags&semanticabi.ProgramFunctionReachable == 0 ||
				len(function.Code) == 0 ||
				argumentAdmissionProgramTypeName(program, function.ReturnType) != "void" {
				continue
			}
			image, err := semanticabi.Decode(function.Code)
			if err != nil {
				t.Fatal(err)
			}
			voidRegisters := make(map[uint32]bool)
			propagationSites := 0
			for _, instruction := range image.Instructions {
				if instruction.Opcode == semanticabi.OpPropagateValue {
					propagationSites++
				}
				if instruction.Opcode != semanticabi.OpLoadConst ||
					len(instruction.Operands) < 2 ||
					int(instruction.Operands[1]) >= len(image.Constants) {
					continue
				}
				if image.Constants[instruction.Operands[1]].Tag == semanticabi.TagKindVoid {
					voidRegisters[instruction.Operands[0]] = true
				}
			}
			row := declaredVoidReturnInventoryRow{
				Application:      application,
				Function:         program.Strings[program.Functions[functionIndex].QualifiedName],
				PropagationSites: propagationSites,
			}
			for _, instruction := range image.Instructions {
				if instruction.Opcode != semanticabi.OpReturnValue || len(instruction.Operands) == 0 {
					continue
				}
				row.ReturnSites++
				if voidRegisters[instruction.Operands[0]] {
					row.VoidReturnSites++
				}
			}
			if row.ReturnSites == 0 || row.ReturnSites != row.VoidReturnSites {
				t.Fatalf("declared-void return contract failed: %+v", row)
			}
			rows = append(rows, row)
		}
	}
	sort.Slice(rows, func(i, j int) bool {
		left := rows[i].Application + "\x00" + rows[i].Function
		right := rows[j].Application + "\x00" + rows[j].Function
		return left < right
	})
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(encoded)
	t.Logf("rows=%d bytes=%d sha256=%s", len(rows), len(encoded), hex.EncodeToString(digest[:]))
	const wantRows = 28
	const wantBytes = 3769
	const wantSHA256 = "65762fef85d3ce7c70779f1337f658feaa468540e6f7b3132a4006c9be04a98c"
	if len(rows) != wantRows || len(encoded) != wantBytes ||
		hex.EncodeToString(digest[:]) != wantSHA256 {
		t.Fatalf("declared-void broad inventory drifted")
	}
}
