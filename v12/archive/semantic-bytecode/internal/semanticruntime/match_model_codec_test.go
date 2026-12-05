package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
)

func preflightMatchModel(program matchModelProgram) (matchModelPreflight, error) {
	if err := validateMatchModel(program); err != nil {
		return matchModelPreflight{}, err
	}
	result := matchModelPreflight{Executable: 1}
	for _, site := range program.Sites {
		if site.Flags&matchModelSiteDynamic != 0 {
			result.DynamicSites++
			result.Executable = 0
		} else {
			result.StaticSites++
		}
	}
	return result, nil
}

func validateMatchModel(program matchModelProgram) error {
	types := make(map[uint32]matchModelType)
	for _, value := range program.Types {
		if value.ID == 0 || value.Kind < matchTypePrimitive ||
			value.Kind > matchTypeUnion || types[value.ID].ID != 0 ||
			int(value.MemberStart+value.MemberCount) > len(program.TypeMembers) {
			return fmt.Errorf("match model: invalid type %d", value.ID)
		}
		types[value.ID] = value
	}
	for _, member := range program.TypeMembers {
		if types[member].ID == 0 {
			return fmt.Errorf("match model: unknown type member %d", member)
		}
	}
	constants := make(map[uint32]matchModelConstant)
	for _, value := range program.Constants {
		if value.ID == 0 || value.Tag == 0 || constants[value.ID].ID != 0 {
			return fmt.Errorf("match model: invalid constant %d", value.ID)
		}
		constants[value.ID] = value
	}
	patterns := make(map[uint32]matchModelPattern)
	for _, value := range program.Patterns {
		if value.ID == 0 || value.Kind < matchPatternWildcard ||
			value.Kind > matchPatternArray || patterns[value.ID].ID != 0 ||
			int(value.ChildStart+value.ChildCount) > len(program.Edges) {
			return fmt.Errorf("match model: invalid pattern %d", value.ID)
		}
		if value.TypeID != 0 && types[value.TypeID].ID == 0 ||
			value.ConstantID != 0 && constants[value.ConstantID].ID == 0 {
			return fmt.Errorf("match model: unresolved pattern %d", value.ID)
		}
		patterns[value.ID] = value
	}
	for _, edge := range program.Edges {
		if edge.Kind < matchSelectorStructField ||
			edge.Kind > matchSelectorArrayElement ||
			patterns[edge.PatternID].ID == 0 {
			return fmt.Errorf("match model: invalid edge to %d", edge.PatternID)
		}
	}
	guards := make(map[uint32]matchModelGuard)
	for _, value := range program.Guards {
		if value.ID == 0 || value.Kind != matchGuardBindingGreaterThan ||
			value.BindingID == 0 || constants[value.ConstantID].ID == 0 ||
			guards[value.ID].ID != 0 {
			return fmt.Errorf("match model: invalid guard %d", value.ID)
		}
		guards[value.ID] = value
	}
	bodies := make(map[uint32]matchModelBody)
	for _, value := range program.Bodies {
		if value.ID == 0 || value.Kind < matchBodyConstant ||
			value.Kind > matchBodyBinding || bodies[value.ID].ID != 0 ||
			value.Kind == matchBodyConstant && constants[value.OperandID].ID == 0 {
			return fmt.Errorf("match model: invalid body %d", value.ID)
		}
		bodies[value.ID] = value
	}
	expressions := make(map[uint32]matchModelExpression)
	for _, value := range program.Expressions {
		if value.ID == 0 || value.StateSlot == 0 || expressions[value.ID].ID != 0 {
			return fmt.Errorf("match model: invalid expression %d", value.ID)
		}
		expressions[value.ID] = value
	}
	for index, value := range program.Clauses {
		if patterns[value.PatternID].ID == 0 || bodies[value.BodyID].ID == 0 ||
			value.GuardID != 0 && guards[value.GuardID].ID == 0 {
			return fmt.Errorf("match model: invalid clause %d", index)
		}
	}
	sites := make(map[uint32]bool)
	for _, value := range program.Sites {
		if value.ID == 0 || sites[value.ID] ||
			expressions[value.SubjectID].ID == 0 ||
			types[value.SubjectTypeID].ID == 0 ||
			types[value.ResultTypeID].ID == 0 ||
			value.ClauseCount == 0 ||
			int(value.ClauseStart+value.ClauseCount) > len(program.Clauses) {
			return fmt.Errorf("match model: invalid site %d", value.ID)
		}
		sites[value.ID] = true
	}
	return nil
}

func encodeMatchModel(program matchModelProgram) ([]byte, error) {
	if err := validateMatchModel(program); err != nil {
		return nil, err
	}
	var result bytes.Buffer
	result.WriteString("AMM1")
	writeMatchModelU32(&result,
		uint32(len(program.Types)), uint32(len(program.TypeMembers)),
		uint32(len(program.Constants)), uint32(len(program.Patterns)),
		uint32(len(program.Edges)), uint32(len(program.Guards)),
		uint32(len(program.Bodies)), uint32(len(program.Expressions)),
		uint32(len(program.Clauses)), uint32(len(program.Sites)),
	)
	for _, value := range program.Types {
		writeMatchModelU32(&result, value.ID, uint32(value.Kind), value.Tag, value.Aux, value.MemberStart, value.MemberCount)
	}
	writeMatchModelU32(&result, program.TypeMembers...)
	for _, value := range program.Constants {
		writeMatchModelU32(&result, value.ID, value.Tag, value.Aux)
		_ = binary.Write(&result, binary.LittleEndian, value.Payload)
		writeMatchModelU32(&result, uint32(len(value.Data)))
		result.Write(value.Data)
	}
	for _, value := range program.Patterns {
		writeMatchModelU32(&result, value.ID, uint32(value.Kind), value.TypeID, value.ConstantID, value.BindingID, value.ChildStart, value.ChildCount, value.RestBinding, value.Flags)
	}
	for _, value := range program.Edges {
		writeMatchModelU32(&result, uint32(value.Kind), value.Selector, value.PatternID)
	}
	for _, value := range program.Guards {
		writeMatchModelU32(&result, value.ID, uint32(value.Kind), value.BindingID, value.ConstantID)
	}
	for _, value := range program.Bodies {
		writeMatchModelU32(&result, value.ID, uint32(value.Kind), value.OperandID)
	}
	for _, value := range program.Expressions {
		writeMatchModelU32(&result, value.ID, value.StateSlot, value.Flags)
	}
	for _, value := range program.Clauses {
		writeMatchModelU32(&result, value.PatternID, value.GuardID, value.BodyID)
	}
	for _, value := range program.Sites {
		writeMatchModelU32(&result, value.ID, value.SubjectID, value.SubjectTypeID, value.ClauseStart, value.ClauseCount, value.ResultTypeID, value.Flags, value.ExhaustiveProof)
	}
	return result.Bytes(), nil
}

func decodeMatchModel(encoded []byte) (matchModelProgram, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, 4)
	if _, err := reader.Read(magic); err != nil || string(magic) != "AMM1" {
		return matchModelProgram{}, fmt.Errorf("match model: invalid encoding")
	}
	counts, err := readMatchModelU32(reader, 10)
	if err != nil {
		return matchModelProgram{}, err
	}
	result := matchModelProgram{
		Types: make([]matchModelType, counts[0]), TypeMembers: make([]uint32, counts[1]),
		Constants: make([]matchModelConstant, counts[2]), Patterns: make([]matchModelPattern, counts[3]),
		Edges: make([]matchModelEdge, counts[4]), Guards: make([]matchModelGuard, counts[5]),
		Bodies: make([]matchModelBody, counts[6]), Expressions: make([]matchModelExpression, counts[7]),
		Clauses: make([]matchModelClause, counts[8]), Sites: make([]matchModelSite, counts[9]),
	}
	for index := range result.Types {
		values, err := readMatchModelU32(reader, 6)
		if err != nil {
			return matchModelProgram{}, err
		}
		result.Types[index] = matchModelType{ID: values[0], Kind: matchModelTypeKind(values[1]), Tag: values[2], Aux: values[3], MemberStart: values[4], MemberCount: values[5]}
	}
	if values, err := readMatchModelU32(reader, len(result.TypeMembers)); err != nil {
		return matchModelProgram{}, err
	} else {
		copy(result.TypeMembers, values)
	}
	for index := range result.Constants {
		values, err := readMatchModelU32(reader, 3)
		if err != nil {
			return matchModelProgram{}, err
		}
		result.Constants[index].ID, result.Constants[index].Tag, result.Constants[index].Aux = values[0], values[1], values[2]
		if err := binary.Read(reader, binary.LittleEndian, &result.Constants[index].Payload); err != nil {
			return matchModelProgram{}, err
		}
		length, err := readMatchModelU32(reader, 1)
		if err != nil || uint64(length[0]) > uint64(reader.Len()) {
			return matchModelProgram{}, fmt.Errorf("match model: invalid constant bytes")
		}
		if length[0] != 0 {
			result.Constants[index].Data = make([]byte, length[0])
			if _, err := reader.Read(result.Constants[index].Data); err != nil {
				return matchModelProgram{}, err
			}
		}
	}
	for index := range result.Patterns {
		values, err := readMatchModelU32(reader, 9)
		if err != nil {
			return matchModelProgram{}, err
		}
		result.Patterns[index] = matchModelPattern{ID: values[0], Kind: matchModelPatternKind(values[1]), TypeID: values[2], ConstantID: values[3], BindingID: values[4], ChildStart: values[5], ChildCount: values[6], RestBinding: values[7], Flags: values[8]}
	}
	for index := range result.Edges {
		values, err := readMatchModelU32(reader, 3)
		if err != nil {
			return matchModelProgram{}, err
		}
		result.Edges[index] = matchModelEdge{Kind: matchModelSelectorKind(values[0]), Selector: values[1], PatternID: values[2]}
	}
	for index := range result.Guards {
		values, err := readMatchModelU32(reader, 4)
		if err != nil {
			return matchModelProgram{}, err
		}
		result.Guards[index] = matchModelGuard{ID: values[0], Kind: matchModelGuardKind(values[1]), BindingID: values[2], ConstantID: values[3]}
	}
	for index := range result.Bodies {
		values, err := readMatchModelU32(reader, 3)
		if err != nil {
			return matchModelProgram{}, err
		}
		result.Bodies[index] = matchModelBody{ID: values[0], Kind: matchModelBodyKind(values[1]), OperandID: values[2]}
	}
	for index := range result.Expressions {
		values, err := readMatchModelU32(reader, 3)
		if err != nil {
			return matchModelProgram{}, err
		}
		result.Expressions[index] = matchModelExpression{ID: values[0], StateSlot: values[1], Flags: values[2]}
	}
	for index := range result.Clauses {
		values, err := readMatchModelU32(reader, 3)
		if err != nil {
			return matchModelProgram{}, err
		}
		result.Clauses[index] = matchModelClause{PatternID: values[0], GuardID: values[1], BodyID: values[2]}
	}
	for index := range result.Sites {
		values, err := readMatchModelU32(reader, 8)
		if err != nil {
			return matchModelProgram{}, err
		}
		result.Sites[index] = matchModelSite{ID: values[0], SubjectID: values[1], SubjectTypeID: values[2], ClauseStart: values[3], ClauseCount: values[4], ResultTypeID: values[5], Flags: values[6], ExhaustiveProof: values[7]}
	}
	if reader.Len() != 0 {
		return matchModelProgram{}, fmt.Errorf("match model: trailing bytes")
	}
	if err := validateMatchModel(result); err != nil {
		return matchModelProgram{}, err
	}
	return result, nil
}

func writeMatchModelU32(buffer *bytes.Buffer, values ...uint32) {
	for _, value := range values {
		_ = binary.Write(buffer, binary.LittleEndian, value)
	}
}

func readMatchModelU32(reader *bytes.Reader, count int) ([]uint32, error) {
	result := make([]uint32, count)
	for index := range result {
		if err := binary.Read(reader, binary.LittleEndian, &result[index]); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func assertMatchModelFieldKinds(t interface {
	Helper()
	Fatalf(string, ...any)
}) {
	t.Helper()
	allowed := map[reflect.Type]bool{
		reflect.TypeOf(matchModelType{}): true, reflect.TypeOf(matchModelConstant{}): true,
		reflect.TypeOf(matchModelPattern{}): true, reflect.TypeOf(matchModelEdge{}): true,
		reflect.TypeOf(matchModelGuard{}): true, reflect.TypeOf(matchModelBody{}): true,
		reflect.TypeOf(matchModelExpression{}): true, reflect.TypeOf(matchModelClause{}): true,
		reflect.TypeOf(matchModelSite{}): true,
	}
	for model := range allowed {
		for index := 0; index < model.NumField(); index++ {
			field := model.Field(index)
			kind := field.Type.Kind()
			if kind == reflect.Uint8 || kind == reflect.Uint32 || kind == reflect.Uint64 ||
				kind == reflect.Slice && field.Type.Elem().Kind() == reflect.Uint8 {
				continue
			}
			t.Fatalf("field %s.%s admits a non-image carrier: %s", model.Name(), field.Name, field.Type)
		}
	}
}

func matchModelTypeByID(program matchModelProgram, id uint32) (matchModelType, bool) {
	for _, value := range program.Types {
		if value.ID == id {
			return value, true
		}
	}
	return matchModelType{}, false
}

func matchModelConstantByID(program matchModelProgram, id uint32) (matchModelConstant, bool) {
	for _, value := range program.Constants {
		if value.ID == id {
			return value, true
		}
	}
	return matchModelConstant{}, false
}

func matchModelPatternByID(program matchModelProgram, id uint32) (matchModelPattern, bool) {
	for _, value := range program.Patterns {
		if value.ID == id {
			return value, true
		}
	}
	return matchModelPattern{}, false
}

func matchModelGuardByID(program matchModelProgram, id uint32) (matchModelGuard, bool) {
	for _, value := range program.Guards {
		if value.ID == id {
			return value, true
		}
	}
	return matchModelGuard{}, false
}

func matchModelBodyByID(program matchModelProgram, id uint32) (matchModelBody, bool) {
	for _, value := range program.Bodies {
		if value.ID == id {
			return value, true
		}
	}
	return matchModelBody{}, false
}

func matchModelExpressionByID(program matchModelProgram, id uint32) (matchModelExpression, bool) {
	for _, value := range program.Expressions {
		if value.ID == id {
			return value, true
		}
	}
	return matchModelExpression{}, false
}

func matchModelSiteByID(program matchModelProgram, id uint32) (matchModelSite, bool) {
	for _, value := range program.Sites {
		if value.ID == id {
			return value, true
		}
	}
	return matchModelSite{}, false
}
