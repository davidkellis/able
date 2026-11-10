package interpreter

import "able/interpreter-go/pkg/runtime"

func arrayNegativeSlotError() error {
	return raiseSignal{value: runtime.ErrorValue{Message: "array index must be non-negative"}}
}

func arrayBufferSlotIndex(value runtime.Value) (int, error) {
	index, err := arrayIndexFromValue(value)
	if err != nil {
		if integer, ok := hostIntegerValue(value); ok && integer.Sign() < 0 {
			return 0, arrayNegativeSlotError()
		}
	}
	return index, err
}
