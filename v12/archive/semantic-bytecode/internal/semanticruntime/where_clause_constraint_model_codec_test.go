package semanticruntime

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"testing"
)

func preflightWhereModel(program whereModelProgram) (whereModelPreflight, error) {
	if err := validateWhereModel(program); err != nil {
		return whereModelPreflight{}, err
	}
	result := whereModelPreflight{Executable: 1}
	for _, site := range program.Sites {
		if site.Flags&whereSiteDynamic != 0 {
			result.DynamicSites++
			result.Executable = 0
		} else {
			result.StaticSites++
		}
	}
	return result, nil
}

func validateWhereModel(program whereModelProgram) error {
	interfaces := make(map[uint32]whereModelInterface)
	methodUse := make([]uint32, len(program.Methods))
	methodIDs := make(map[uint32]bool)
	for _, record := range program.Interfaces {
		if record.ID == 0 || interfaces[record.ID].ID != 0 || record.MethodCount == 0 ||
			!whereModelWindow(record.MethodStart, record.MethodCount, len(program.Methods)) {
			return fmt.Errorf("where model: invalid interface %d", record.ID)
		}
		interfaces[record.ID] = record
		for index := record.MethodStart; index < record.MethodStart+record.MethodCount; index++ {
			method := program.Methods[index]
			methodUse[index]++
			if method.ID == 0 || methodIDs[method.ID] || method.Interface != record.ID || method.Arity == 0 {
				return fmt.Errorf("where model: invalid interface method %d", method.ID)
			}
			methodIDs[method.ID] = true
		}
	}
	if !whereModelAllUsedOnce(methodUse) {
		return fmt.Errorf("where model: interface method windows overlap or leave records")
	}

	functions := make(map[uint32]whereModelFunction)
	parameters := make(map[uint32]whereModelParameter)
	constraints := make(map[uint32]whereModelConstraint)
	parameterUse := make([]uint32, len(program.Parameters))
	constraintUse := make([]uint32, len(program.Constraints))
	for _, record := range program.Functions {
		if record.ID == 0 || functions[record.ID].ID != 0 || record.ParameterCount == 0 ||
			record.ConstraintCount == 0 || record.Flags&^whereFunctionKnownFlags != 0 ||
			record.Flags == whereFunctionKnownFlags ||
			!whereModelWindow(record.ParameterStart, record.ParameterCount, len(program.Parameters)) ||
			!whereModelWindow(record.ConstraintStart, record.ConstraintCount, len(program.Constraints)) {
			return fmt.Errorf("where model: invalid function %d", record.ID)
		}
		functions[record.ID] = record
		for index := record.ParameterStart; index < record.ParameterStart+record.ParameterCount; index++ {
			parameter := program.Parameters[index]
			parameterUse[index]++
			if parameter.ID == 0 || parameters[parameter.ID].ID != 0 ||
				parameter.Function != record.ID || parameter.Slot != index-record.ParameterStart {
				return fmt.Errorf("where model: invalid parameter %d", parameter.ID)
			}
			parameters[parameter.ID] = parameter
		}
		for index := record.ConstraintStart; index < record.ConstraintStart+record.ConstraintCount; index++ {
			constraint := program.Constraints[index]
			constraintUse[index]++
			parameter := parameters[constraint.Parameter]
			if constraint.ID == 0 || constraints[constraint.ID].ID != 0 ||
				constraint.Function != record.ID || parameter.Function != record.ID ||
				interfaces[constraint.Interface].ID == 0 {
				return fmt.Errorf("where model: invalid constraint %d", constraint.ID)
			}
			constraints[constraint.ID] = constraint
		}
	}
	if !whereModelAllUsedOnce(parameterUse) || !whereModelAllUsedOnce(constraintUse) {
		return fmt.Errorf("where model: function metadata windows overlap or leave records")
	}

	implementations := make(map[uint32]whereModelImplementation)
	implementationPairs := make(map[[2]uint32]bool)
	implementationMethodUse := make([]uint32, len(program.ImplementationMethods))
	for _, record := range program.Implementations {
		pair := [2]uint32{record.Interface, record.ConcreteType}
		iface := interfaces[record.Interface]
		if record.ID == 0 || implementations[record.ID].ID != 0 || iface.ID == 0 ||
			record.ConcreteType == 0 || implementationPairs[pair] ||
			record.MethodCount != iface.MethodCount ||
			!whereModelWindow(record.MethodStart, record.MethodCount, len(program.ImplementationMethods)) {
			return fmt.Errorf("where model: invalid or ambiguous implementation %d", record.ID)
		}
		implementations[record.ID] = record
		implementationPairs[pair] = true
		for offset := uint32(0); offset < record.MethodCount; offset++ {
			index := record.MethodStart + offset
			method := program.ImplementationMethods[index]
			interfaceMethod := program.Methods[iface.MethodStart+offset]
			implementationMethodUse[index]++
			if method.Implementation != record.ID || method.InterfaceMethod != interfaceMethod.ID || method.Target == 0 {
				return fmt.Errorf("where model: invalid implementation method for %d", record.ID)
			}
		}
	}
	if !whereModelAllUsedOnce(implementationMethodUse) {
		return fmt.Errorf("where model: implementation method windows overlap or leave records")
	}

	sites := make(map[uint32]bool)
	substitutionUse := make([]uint32, len(program.Substitutions))
	witnessUse := make([]uint32, len(program.Witnesses))
	for _, site := range program.Sites {
		function := functions[site.Function]
		if site.ID == 0 || sites[site.ID] || function.ID == 0 || site.Flags&^whereSiteKnownFlags != 0 {
			return fmt.Errorf("where model: invalid site %d", site.ID)
		}
		sites[site.ID] = true
		if site.Flags&whereSiteDynamic != 0 {
			if site.SubstitutionStart != 0 || site.SubstitutionCount != 0 ||
				site.WitnessStart != 0 || site.WitnessCount != 0 {
				return fmt.Errorf("where model: dynamic site %d retains static witnesses", site.ID)
			}
			continue
		}
		if site.SubstitutionCount != function.ParameterCount || site.WitnessCount != function.ConstraintCount ||
			!whereModelWindow(site.SubstitutionStart, site.SubstitutionCount, len(program.Substitutions)) ||
			!whereModelWindow(site.WitnessStart, site.WitnessCount, len(program.Witnesses)) {
			return fmt.Errorf("where model: incomplete site %d", site.ID)
		}
		substitutions := make(map[uint32]uint32)
		for index := site.SubstitutionStart; index < site.SubstitutionStart+site.SubstitutionCount; index++ {
			record := program.Substitutions[index]
			parameter := parameters[record.Parameter]
			substitutionUse[index]++
			if record.Site != site.ID || parameter.Function != site.Function || record.ConcreteType == 0 ||
				substitutions[record.Parameter] != 0 {
				return fmt.Errorf("where model: invalid substitution at site %d", site.ID)
			}
			substitutions[record.Parameter] = record.ConcreteType
		}
		witnesses := make(map[uint32]bool)
		for index := site.WitnessStart; index < site.WitnessStart+site.WitnessCount; index++ {
			record := program.Witnesses[index]
			constraint := constraints[record.Constraint]
			implementation := implementations[record.Implementation]
			witnessUse[index]++
			if record.Site != site.ID || constraint.Function != site.Function || witnesses[record.Constraint] ||
				implementation.Interface != constraint.Interface ||
				implementation.ConcreteType != substitutions[constraint.Parameter] {
				return fmt.Errorf("where model: invalid witness at site %d", site.ID)
			}
			witnesses[record.Constraint] = true
		}
	}
	if !whereModelAllUsedOnce(substitutionUse) || !whereModelAllUsedOnce(witnessUse) {
		return fmt.Errorf("where model: site windows overlap or leave records")
	}
	return nil
}

func whereModelWindow(start, count uint32, length int) bool {
	return count > 0 && uint64(start)+uint64(count) <= uint64(length)
}

func whereModelAllUsedOnce(values []uint32) bool {
	for _, value := range values {
		if value != 1 {
			return false
		}
	}
	return true
}

func encodeWhereModel(program whereModelProgram) ([]byte, error) {
	if err := validateWhereModel(program); err != nil {
		return nil, err
	}
	var result bytes.Buffer
	result.WriteString("AWC1")
	writeWhereU32(&result,
		uint32(len(program.Interfaces)), uint32(len(program.Methods)),
		uint32(len(program.Functions)), uint32(len(program.Parameters)),
		uint32(len(program.Constraints)), uint32(len(program.Implementations)),
		uint32(len(program.ImplementationMethods)), uint32(len(program.Sites)),
		uint32(len(program.Substitutions)), uint32(len(program.Witnesses)))
	for _, value := range program.Interfaces {
		writeWhereU32(&result, value.ID, value.MethodStart, value.MethodCount)
	}
	for _, value := range program.Methods {
		writeWhereU32(&result, value.ID, value.Interface, value.Arity)
	}
	for _, value := range program.Functions {
		writeWhereU32(&result, value.ID, value.ParameterStart, value.ParameterCount,
			value.ConstraintStart, value.ConstraintCount, value.Flags)
	}
	for _, value := range program.Parameters {
		writeWhereU32(&result, value.ID, value.Function, value.Slot)
	}
	for _, value := range program.Constraints {
		writeWhereU32(&result, value.ID, value.Function, value.Parameter, value.Interface)
	}
	for _, value := range program.Implementations {
		writeWhereU32(&result, value.ID, value.Interface, value.ConcreteType, value.MethodStart, value.MethodCount)
	}
	for _, value := range program.ImplementationMethods {
		writeWhereU32(&result, value.Implementation, value.InterfaceMethod, value.Target)
	}
	for _, value := range program.Sites {
		writeWhereU32(&result, value.ID, value.Function, value.SubstitutionStart,
			value.SubstitutionCount, value.WitnessStart, value.WitnessCount, value.Flags)
	}
	for _, value := range program.Substitutions {
		writeWhereU32(&result, value.Site, value.Parameter, value.ConcreteType)
	}
	for _, value := range program.Witnesses {
		writeWhereU32(&result, value.Site, value.Constraint, value.Implementation)
	}
	return result.Bytes(), nil
}

func decodeWhereModel(encoded []byte) (whereModelProgram, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, 4)
	if _, err := reader.Read(magic); err != nil || string(magic) != "AWC1" {
		return whereModelProgram{}, fmt.Errorf("where model: invalid encoding")
	}
	counts, err := readWhereU32(reader, 10)
	if err != nil {
		return whereModelProgram{}, err
	}
	result := whereModelProgram{
		Interfaces: make([]whereModelInterface, counts[0]), Methods: make([]whereModelMethod, counts[1]),
		Functions: make([]whereModelFunction, counts[2]), Parameters: make([]whereModelParameter, counts[3]),
		Constraints: make([]whereModelConstraint, counts[4]), Implementations: make([]whereModelImplementation, counts[5]),
		ImplementationMethods: make([]whereModelImplementationMethod, counts[6]), Sites: make([]whereModelSite, counts[7]),
		Substitutions: make([]whereModelSubstitution, counts[8]), Witnesses: make([]whereModelWitness, counts[9]),
	}
	for index := range result.Interfaces {
		v, e := readWhereU32(reader, 3)
		if e != nil {
			return whereModelProgram{}, e
		}
		result.Interfaces[index] = whereModelInterface{v[0], v[1], v[2]}
	}
	for index := range result.Methods {
		v, e := readWhereU32(reader, 3)
		if e != nil {
			return whereModelProgram{}, e
		}
		result.Methods[index] = whereModelMethod{v[0], v[1], v[2]}
	}
	for index := range result.Functions {
		v, e := readWhereU32(reader, 6)
		if e != nil {
			return whereModelProgram{}, e
		}
		result.Functions[index] = whereModelFunction{v[0], v[1], v[2], v[3], v[4], v[5]}
	}
	for index := range result.Parameters {
		v, e := readWhereU32(reader, 3)
		if e != nil {
			return whereModelProgram{}, e
		}
		result.Parameters[index] = whereModelParameter{v[0], v[1], v[2]}
	}
	for index := range result.Constraints {
		v, e := readWhereU32(reader, 4)
		if e != nil {
			return whereModelProgram{}, e
		}
		result.Constraints[index] = whereModelConstraint{v[0], v[1], v[2], v[3]}
	}
	for index := range result.Implementations {
		v, e := readWhereU32(reader, 5)
		if e != nil {
			return whereModelProgram{}, e
		}
		result.Implementations[index] = whereModelImplementation{v[0], v[1], v[2], v[3], v[4]}
	}
	for index := range result.ImplementationMethods {
		v, e := readWhereU32(reader, 3)
		if e != nil {
			return whereModelProgram{}, e
		}
		result.ImplementationMethods[index] = whereModelImplementationMethod{v[0], v[1], v[2]}
	}
	for index := range result.Sites {
		v, e := readWhereU32(reader, 7)
		if e != nil {
			return whereModelProgram{}, e
		}
		result.Sites[index] = whereModelSite{v[0], v[1], v[2], v[3], v[4], v[5], v[6]}
	}
	for index := range result.Substitutions {
		v, e := readWhereU32(reader, 3)
		if e != nil {
			return whereModelProgram{}, e
		}
		result.Substitutions[index] = whereModelSubstitution{v[0], v[1], v[2]}
	}
	for index := range result.Witnesses {
		v, e := readWhereU32(reader, 3)
		if e != nil {
			return whereModelProgram{}, e
		}
		result.Witnesses[index] = whereModelWitness{v[0], v[1], v[2]}
	}
	if reader.Len() != 0 {
		return whereModelProgram{}, fmt.Errorf("where model: trailing bytes")
	}
	if err := validateWhereModel(result); err != nil {
		return whereModelProgram{}, err
	}
	return result, nil
}

func writeWhereU32(buffer *bytes.Buffer, values ...uint32) {
	for _, value := range values {
		_ = binary.Write(buffer, binary.LittleEndian, value)
	}
}

func readWhereU32(reader *bytes.Reader, count int) ([]uint32, error) {
	result := make([]uint32, count)
	for index := range result {
		if err := binary.Read(reader, binary.LittleEndian, &result[index]); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func assertWhereModelFieldKinds(t *testing.T) {
	t.Helper()
	allowed := map[reflect.Type]bool{
		reflect.TypeOf(whereModelInterface{}): true, reflect.TypeOf(whereModelMethod{}): true,
		reflect.TypeOf(whereModelFunction{}): true, reflect.TypeOf(whereModelParameter{}): true,
		reflect.TypeOf(whereModelConstraint{}): true, reflect.TypeOf(whereModelImplementation{}): true,
		reflect.TypeOf(whereModelImplementationMethod{}): true, reflect.TypeOf(whereModelSite{}): true,
		reflect.TypeOf(whereModelSubstitution{}): true, reflect.TypeOf(whereModelWitness{}): true,
	}
	for model := range allowed {
		for index := 0; index < model.NumField(); index++ {
			if model.Field(index).Type.Kind() != reflect.Uint32 {
				t.Fatalf("field %s.%s admits nonnumeric carrier %s", model.Name(), model.Field(index).Name, model.Field(index).Type)
			}
		}
	}
	program := reflect.TypeOf(whereModelProgram{})
	for index := 0; index < program.NumField(); index++ {
		field := program.Field(index)
		if field.Type.Kind() != reflect.Slice || !allowed[field.Type.Elem()] {
			t.Fatalf("field %s.%s admits non-image carrier %s", program.Name(), field.Name, field.Type)
		}
	}
}

func TestWhereClauseModelCodecRejectsMalformedRecords(t *testing.T) {
	base := whereClauseFeasibilityProgram()
	tests := []struct {
		name   string
		mutate func(*whereModelProgram)
	}{
		{"duplicate_interface", func(p *whereModelProgram) { p.Interfaces[1].ID = p.Interfaces[0].ID }},
		{"bad_interface_method_window", func(p *whereModelProgram) { p.Interfaces[0].MethodCount = 2 }},
		{"bad_function_parameter_window", func(p *whereModelProgram) { p.Functions[0].ParameterStart = 999 }},
		{"constraint_foreign_parameter", func(p *whereModelProgram) { p.Constraints[0].Parameter = p.Parameters[1].ID }},
		{"ambiguous_implementation", func(p *whereModelProgram) {
			p.Implementations[1].Interface = p.Implementations[0].Interface
			p.Implementations[1].ConcreteType = p.Implementations[0].ConcreteType
		}},
		{"missing_method_target", func(p *whereModelProgram) { p.ImplementationMethods[0].Target = 0 }},
		{"substitution_wrong_site", func(p *whereModelProgram) { p.Substitutions[0].Site++ }},
		{"witness_wrong_implementation", func(p *whereModelProgram) { p.Witnesses[0].Implementation = 3 }},
		{"dynamic_retains_substitution", func(p *whereModelProgram) { p.Sites[len(p.Sites)-1].SubstitutionCount = 1 }},
		{"unknown_function_flag", func(p *whereModelProgram) { p.Functions[0].Flags = 8 }},
		{"unknown_site_flag", func(p *whereModelProgram) { p.Sites[0].Flags = 8 }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := cloneWhereModel(base)
			test.mutate(&program)
			if _, err := encodeWhereModel(program); err == nil {
				t.Fatal("malformed where-clause model encoded")
			}
		})
	}
	encoded, err := encodeWhereModel(base)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeWhereModel(encoded[:len(encoded)-1]); err == nil {
		t.Fatal("truncated where-clause model decoded")
	}
	if _, err := decodeWhereModel(append(encoded, 0)); err == nil {
		t.Fatal("where-clause model with trailing byte decoded")
	}
}

func cloneWhereModel(source whereModelProgram) whereModelProgram {
	result := source
	result.Interfaces = append([]whereModelInterface(nil), source.Interfaces...)
	result.Methods = append([]whereModelMethod(nil), source.Methods...)
	result.Functions = append([]whereModelFunction(nil), source.Functions...)
	result.Parameters = append([]whereModelParameter(nil), source.Parameters...)
	result.Constraints = append([]whereModelConstraint(nil), source.Constraints...)
	result.Implementations = append([]whereModelImplementation(nil), source.Implementations...)
	result.ImplementationMethods = append([]whereModelImplementationMethod(nil), source.ImplementationMethods...)
	result.Sites = append([]whereModelSite(nil), source.Sites...)
	result.Substitutions = append([]whereModelSubstitution(nil), source.Substitutions...)
	result.Witnesses = append([]whereModelWitness(nil), source.Witnesses...)
	return result
}
