package semanticruntime_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

type primitiveBinaryInventoryRow struct {
	Program    string `json:"program"`
	Operator   string `json:"operator"`
	LeftType   string `json:"left_type"`
	RightType  string `json:"right_type"`
	ResultType string `json:"result_type"`
	Wide       bool   `json:"wide"`
	Count      int    `json:"count"`
}

type primitiveBinaryInventorySummary struct {
	Programs                  int    `json:"programs"`
	Images                    int    `json:"images"`
	BinaryInstructions        int    `json:"binary_instructions"`
	PrimitiveIntegerPlans     int    `json:"primitive_integer_plans"`
	SmallPrimitivePlans       int    `json:"small_primitive_plans"`
	WidePrimitivePlans        int    `json:"wide_primitive_plans"`
	IntegerDivisionToFloat    int    `json:"integer_division_to_float"`
	DynamicOrNominalBinaries  int    `json:"dynamic_or_nominal_binaries"`
	DistinctPrimitiveShapes   int    `json:"distinct_primitive_shapes"`
	SelectedThreePlanCount    int    `json:"selected_three_plan_count"`
	SelectedThreeAllRepresent bool   `json:"selected_three_all_represented"`
	RowsSHA256                string `json:"rows_sha256"`
}

type primitiveBinaryInventory struct {
	rows                     map[string]*primitiveBinaryInventoryRow
	images                   int
	binaryInstructions       int
	primitivePlans           int
	smallPrimitivePlans      int
	widePrimitivePlans       int
	integerDivisionToFloat   int
	dynamicOrNominal         int
	selectedThreePlans       int
	selectedThreeRepresented map[string]bool
}

func TestPrimitiveIntegerBinaryInventoryCoversCurrentSemanticSelectionCorpus(t *testing.T) {
	programs := []string{
		"array_slice_window",
		"distance_field",
		"fixed_width_128",
		"future_await_race",
		"future_pipeline",
		"monte_carlo_pi",
		"mutex_ledger",
	}
	selectedThree := map[string]bool{
		"future_await_race": true,
		"future_pipeline":   true,
		"mutex_ledger":      true,
	}
	inventory := &primitiveBinaryInventory{
		rows:                     make(map[string]*primitiveBinaryInventoryRow),
		selectedThreeRepresented: make(map[string]bool),
	}
	for index, name := range programs {
		program := loadGoverningProgram(t, name, uint64(12_100+index))
		inventory.visitProgram(t, name, program, selectedThree[name])
	}
	rows := inventory.sortedRows()
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	for run := 0; run < 3; run++ {
		again, err := json.Marshal(inventory.sortedRows())
		if err != nil || !bytes.Equal(encoded, again) {
			t.Fatalf("inventory encoding changed on run %d: %v", run+1, err)
		}
	}
	digest := sha256.Sum256(encoded)
	summary := primitiveBinaryInventorySummary{
		Programs:                  len(programs),
		Images:                    inventory.images,
		BinaryInstructions:        inventory.binaryInstructions,
		PrimitiveIntegerPlans:     inventory.primitivePlans,
		SmallPrimitivePlans:       inventory.smallPrimitivePlans,
		WidePrimitivePlans:        inventory.widePrimitivePlans,
		IntegerDivisionToFloat:    inventory.integerDivisionToFloat,
		DynamicOrNominalBinaries:  inventory.dynamicOrNominal,
		DistinctPrimitiveShapes:   len(rows),
		SelectedThreePlanCount:    inventory.selectedThreePlans,
		SelectedThreeAllRepresent: len(inventory.selectedThreeRepresented) == len(selectedThree),
		RowsSHA256:                hex.EncodeToString(digest[:]),
	}
	const wantRowsSHA256 = "b4b24c26815a5f4ed1cae6c0a8dd73d2ec7ad01a05ebb202e5ad3fe140b01e9e"
	if summary.Programs != 7 || summary.Images != 1460 ||
		summary.BinaryInstructions != 1208 || summary.PrimitiveIntegerPlans != 76 ||
		summary.SmallPrimitivePlans != 61 || summary.WidePrimitivePlans != 15 ||
		summary.IntegerDivisionToFloat != 0 || summary.DynamicOrNominalBinaries != 1132 ||
		summary.DistinctPrimitiveShapes != 27 || summary.SelectedThreePlanCount != 16 ||
		!summary.SelectedThreeAllRepresent || summary.RowsSHA256 != wantRowsSHA256 {
		t.Fatalf("primitive inventory drifted: %+v rows=%+v", summary, rows)
	}
	for _, row := range rows {
		t.Logf("shape=%s %s %s -> %s wide=%t count=%d programs=%s",
			row.Operator, row.LeftType, row.RightType, row.ResultType,
			row.Wide, row.Count, row.Program)
	}
	t.Logf("summary=%+v encoded_bytes=%d", summary, len(encoded))
}

func (inventory *primitiveBinaryInventory) visitProgram(
	t *testing.T,
	name string,
	program *semanticabi.ProgramImage,
	selectedThree bool,
) {
	t.Helper()
	for _, function := range program.Functions {
		if len(function.Code) != 0 {
			inventory.visitEncoded(t, name, function.Code, selectedThree)
		}
	}
	for _, initializer := range program.Initializers {
		if len(initializer.Code) != 0 {
			inventory.visitEncoded(t, name, initializer.Code, selectedThree)
		}
	}
}

func (inventory *primitiveBinaryInventory) visitEncoded(
	t *testing.T,
	program string,
	encoded []byte,
	selectedThree bool,
) {
	t.Helper()
	image, err := semanticabi.Decode(encoded)
	if err != nil {
		t.Fatalf("%s decode image: %v", program, err)
	}
	inventory.images++
	if len(image.Functions) != 1 {
		t.Fatalf("%s image functions=%d", program, len(image.Functions))
	}
	function := image.Functions[0]
	for _, instruction := range image.Instructions {
		if instruction.Opcode != semanticabi.OpBinaryValue {
			continue
		}
		inventory.binaryInstructions++
		if len(instruction.Operands) != 5 {
			t.Fatalf("%s binary operands=%v", program, instruction.Operands)
		}
		operator := image.Strings[instruction.Operands[2]]
		left := primitiveBinaryRegisterType(image, function, instruction.Operands[3])
		right := primitiveBinaryRegisterType(image, function, instruction.Operands[4])
		result := primitiveBinaryTypeName(image, instruction.Operands[1])
		leftBits, _, leftInteger := primitiveBinaryIntegerType(left)
		rightBits, _, rightInteger := primitiveBinaryIntegerType(right)
		if leftInteger && rightInteger && operator == "/" && result == "f64" {
			inventory.integerDivisionToFloat++
			continue
		}
		if !primitiveBinaryStaticPlanEligible(operator, left, right, result) {
			inventory.dynamicOrNominal++
			continue
		}
		inventory.primitivePlans++
		if selectedThree {
			inventory.selectedThreePlans++
			inventory.selectedThreeRepresented[program] = true
		}
		wide := leftBits > 64 || rightBits > 64
		if wide {
			inventory.widePrimitivePlans++
		} else {
			inventory.smallPrimitivePlans++
		}
		key := strings.Join([]string{operator, left, right, result, primitiveBinaryBool(wide)}, "\x00")
		row := inventory.rows[key]
		if row == nil {
			row = &primitiveBinaryInventoryRow{
				Operator: operator, LeftType: left, RightType: right,
				ResultType: result, Wide: wide,
			}
			inventory.rows[key] = row
		}
		row.Count++
		if row.Program == "" {
			row.Program = program
		} else if !strings.Contains(","+row.Program+",", ","+program+",") {
			row.Program += "," + program
		}
	}
	for _, closure := range image.Closures {
		inventory.visitEncoded(t, program, closure, selectedThree)
	}
	for _, callable := range image.Callables {
		inventory.visitEncoded(t, program, callable.Code, selectedThree)
	}
}

func (inventory *primitiveBinaryInventory) sortedRows() []primitiveBinaryInventoryRow {
	rows := make([]primitiveBinaryInventoryRow, 0, len(inventory.rows))
	for _, row := range inventory.rows {
		copy := *row
		programs := strings.Split(copy.Program, ",")
		sort.Strings(programs)
		copy.Program = strings.Join(programs, ",")
		rows = append(rows, copy)
	}
	sort.Slice(rows, func(i, j int) bool {
		left := rows[i].Operator + "\x00" + rows[i].LeftType + "\x00" + rows[i].RightType + "\x00" + rows[i].ResultType
		right := rows[j].Operator + "\x00" + rows[j].LeftType + "\x00" + rows[j].RightType + "\x00" + rows[j].ResultType
		return left < right
	})
	return rows
}

func primitiveBinaryRegisterType(
	image *semanticabi.Image,
	function semanticabi.FunctionRecord,
	register uint32,
) string {
	index := function.RegisterStart + register
	if int(index) >= len(image.RegisterTypes) {
		return "<invalid-register>"
	}
	return primitiveBinaryTypeName(image, image.RegisterTypes[index])
}

func primitiveBinaryTypeName(image *semanticabi.Image, typeID uint32) string {
	if typeID == semanticabi.NoIndex || int(typeID) >= len(image.Types) {
		return "<invalid-type>"
	}
	name := image.Types[typeID].Name
	if int(name) >= len(image.Strings) {
		return "<invalid-symbol>"
	}
	return strings.TrimSpace(image.Strings[name])
}

func primitiveBinaryStaticPlanEligible(operator, left, right, result string) bool {
	leftBits, _, leftOK := primitiveBinaryIntegerType(left)
	rightBits, _, rightOK := primitiveBinaryIntegerType(right)
	if !leftOK || !rightOK || !primitiveBinaryOperator(operator) {
		return false
	}
	if primitiveBinaryComparison(operator) {
		return result == "bool"
	}
	resultBits, _, resultOK := primitiveBinaryIntegerType(result)
	if !resultOK {
		return false
	}
	if leftBits > 64 || rightBits > 64 || resultBits > 64 {
		switch operator {
		case "+", "-", "&", ".&", "|", ".|", "<<", ".<<", ">>", ".>>":
			return true
		default:
			return false
		}
	}
	return true
}

func primitiveBinaryIntegerType(name string) (bits int, signed bool, ok bool) {
	switch name {
	case "i8":
		return 8, true, true
	case "i16":
		return 16, true, true
	case "i32":
		return 32, true, true
	case "i64", "isize", "ArrayHandle":
		return 64, true, true
	case "i128":
		return 128, true, true
	case "u8":
		return 8, false, true
	case "u16":
		return 16, false, true
	case "u32":
		return 32, false, true
	case "u64", "usize":
		return 64, false, true
	case "u128":
		return 128, false, true
	default:
		return 0, false, false
	}
}

func primitiveBinaryOperator(operator string) bool {
	switch operator {
	case "+", "-", "*", "//", "%", "&", ".&", "|", ".|", "^", ".^",
		"<<", ".<<", ">>", ".>>", "<", "<=", ">", ">=", "==", "!=":
		return true
	default:
		return false
	}
}

func primitiveBinaryComparison(operator string) bool {
	switch operator {
	case "<", "<=", ">", ">=", "==", "!=":
		return true
	default:
		return false
	}
}

func primitiveBinaryBool(value bool) string {
	if value {
		return "wide"
	}
	return "small"
}
