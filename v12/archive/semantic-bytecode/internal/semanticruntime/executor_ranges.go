package semanticruntime

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) materializeRange(
	arguments []executionValue,
	inclusive bool,
) (executionValue, error) {
	if len(arguments) != 2 {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: range expects two endpoints",
		)
	}
	start, end := arguments[0], arguments[1]
	startKind, endKind := integerKind(start.aux()), integerKind(end.aux())
	if start.tag() != semanticabi.TagKindInteger ||
		end.tag() != semanticabi.TagKindInteger ||
		startKind.bits != endKind.bits ||
		startKind.signed != endKind.signed {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: range endpoints must share an integer type",
		)
	}
	descendingValue, err := executor.binary(">", "bool", start, end)
	if err != nil {
		return executionValue{}, err
	}
	descending, err := executor.truthy(descendingValue)
	if err != nil {
		return executionValue{}, err
	}
	one, err := executionImmediate(
		semanticabi.TagKindInteger,
		start.aux(),
		1,
	)
	if err != nil {
		return executionValue{}, err
	}
	step := one
	if descending {
		step, err = executor.unary("-", "dynamic", one)
		if err != nil {
			return executionValue{}, err
		}
	}
	values := make([]executionValue, 0)
	current := start
	for {
		operator := "<="
		if descending {
			operator = ">="
		}
		if !inclusive {
			if descending {
				operator = ">"
			} else {
				operator = "<"
			}
		}
		withinValue, compareErr := executor.binary(
			operator,
			"bool",
			current,
			end,
		)
		if compareErr != nil {
			return executionValue{}, compareErr
		}
		within, truthErr := executor.truthy(withinValue)
		if truthErr != nil {
			return executionValue{}, truthErr
		}
		if !within {
			break
		}
		values = append(values, current)
		equalValue, equalErr := executor.binary(
			"==",
			"bool",
			current,
			end,
		)
		if equalErr != nil {
			return executionValue{}, equalErr
		}
		equal, truthErr := executor.truthy(equalValue)
		if truthErr != nil {
			return executionValue{}, truthErr
		}
		if equal {
			break
		}
		current, err = executor.binary(
			"+",
			"dynamic",
			current,
			step,
		)
		if err != nil {
			return executionValue{}, err
		}
	}
	return executor.newArrayFrom(values, len(values))
}
