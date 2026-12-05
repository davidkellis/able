package semanticruntime

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"able/interpreter-go/internal/semanticabi"
)

// structLiteralPlan is immutable execution metadata decoded while its code
// image is prepared. It contains no runtime values or semantic object roots.
type structLiteralPlan struct {
	name        string
	fieldNames  []string
	decodeError string
	updateCount int
	positional  bool
}

func predecodeStructLiteral(name string) *structLiteralPlan {
	plan := &structLiteralPlan{name: name}
	parts := strings.SplitN(name, "|", 4)
	if len(parts) != 4 {
		plan.decodeError = fmt.Sprintf(
			"semanticruntime: malformed struct literal target %q",
			name,
		)
		return plan
	}
	positional, err := strconv.ParseBool(parts[1])
	if err != nil {
		plan.decodeError = "semanticruntime: malformed struct literal mode"
		return plan
	}
	plan.positional = positional
	plan.updateCount, err = strconv.Atoi(parts[2])
	if err != nil || plan.updateCount < 0 {
		plan.decodeError = "semanticruntime: malformed struct update count"
		return plan
	}
	if parts[3] != "" {
		plan.fieldNames = strings.Split(parts[3], "\x1f")
	}
	return plan
}

func (plan *structLiteralPlan) validate(argumentCount int) error {
	if plan == nil {
		return errors.New("semanticruntime: missing struct literal plan")
	}
	if plan.decodeError != "" {
		return errors.New(plan.decodeError)
	}
	if plan.updateCount > argumentCount {
		return errors.New("semanticruntime: malformed struct update count")
	}
	return nil
}

func (executor *Executor) structLiteral(
	name string,
	arguments []executionValue,
	returnType string,
) (executionValue, error) {
	plan := executor.structLiterals[name]
	if plan == nil {
		plan = predecodeStructLiteral(name)
	}
	return executor.structLiteralPredecoded(
		plan,
		arguments,
		returnType,
	)
}

func (executor *Executor) prepareStructLiteral(name string) {
	if executor.structLiterals == nil {
		executor.structLiterals = make(map[string]*structLiteralPlan)
	}
	if executor.structLiterals[name] == nil {
		executor.structLiterals[name] = predecodeStructLiteral(name)
	}
}

func (executor *Executor) structLiteralPredecoded(
	plan *structLiteralPlan,
	arguments []executionValue,
	returnType string,
) (executionValue, error) {
	if err := plan.validate(len(arguments)); err != nil {
		return executionValue{}, err
	}
	definition, err := executor.findStructDefinition(returnType)
	if err != nil {
		return executionValue{}, err
	}
	values := make(map[string]executionValue)
	for index := 0; index < plan.updateCount; index++ {
		sourceDefinition, sourceErr := executor.cellDefinition(arguments[index])
		if sourceErr != nil {
			return executionValue{}, sourceErr
		}
		record := executor.program.Definitions[sourceDefinition]
		for member := record.MemberStart; member < record.MemberStart+record.MemberCount; member++ {
			entry := executor.program.DefinitionMembers[member]
			if entry.Kind != semanticabi.ProgramDefinitionMemberField {
				continue
			}
			fieldName := executor.symbol(entry.Name)
			value, memberErr := executor.getMember(arguments[index], fieldName)
			if memberErr != nil {
				return executionValue{}, memberErr
			}
			values[fieldName] = value
		}
	}
	for index, value := range arguments[plan.updateCount:] {
		fieldName := ""
		if index < len(plan.fieldNames) {
			fieldName = plan.fieldNames[index]
		}
		if plan.positional || strings.HasPrefix(fieldName, "#") {
			fieldName, err = executor.structFieldName(definition, index)
			if err != nil {
				return executionValue{}, err
			}
		}
		values[fieldName] = value
	}
	if baseTypeName(returnType) == "Array" {
		handle, ok := values["storage_handle"]
		if !ok || handle.tag() != semanticabi.TagKindArray {
			return executionValue{}, fmt.Errorf(
				"semanticruntime: static Array literal requires a native storage handle",
			)
		}
		return handle, nil
	}
	return executor.newStruct(definition, values)
}

func (executor *Executor) structFieldName(definition uint32, wanted int) (string, error) {
	record := executor.program.Definitions[definition]
	index := 0
	for member := record.MemberStart; member < record.MemberStart+record.MemberCount; member++ {
		entry := executor.program.DefinitionMembers[member]
		if entry.Kind != semanticabi.ProgramDefinitionMemberField {
			continue
		}
		if index == wanted {
			return executor.symbol(entry.Name), nil
		}
		index++
	}
	return "", fmt.Errorf("semanticruntime: struct field %d is outside definition", wanted)
}
