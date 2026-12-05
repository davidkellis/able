package semanticruntime

import "able/interpreter-go/internal/semanticabi"

// preparePrimitiveConstants moves immutable immediate decoding out of the
// execution loop. A zero entry deliberately preserves loadConstant fallback.
func preparePrimitiveConstants(constants []semanticabi.ConstantRecord) []executionValue {
	if len(constants) == 0 {
		return nil
	}
	prepared := make([]executionValue, len(constants))
	decoder := &Executor{}
	known := false
	for index, constant := range constants {
		switch constant.Tag {
		case semanticabi.TagKindBool, semanticabi.TagKindNil, semanticabi.TagKindVoid,
			semanticabi.TagKindChar, semanticabi.TagKindFloat:
		case semanticabi.TagKindInteger:
			if integerKind(constant.Aux).bits > 64 {
				continue
			}
		default:
			continue
		}
		value, err := decoder.loadConstant(constant)
		if err != nil {
			continue
		}
		prepared[index] = value
		known = true
	}
	if !known {
		return nil
	}
	return prepared
}
