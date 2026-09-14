package semanticruntime

import (
	"errors"
	"runtime"
	"testing"

	"able/interpreter-go/internal/semanticabi"
)

var interfaceArgumentBorrowSink executionValue

func TestInterfaceArgumentBorrowModelRestoresCallerScratch(t *testing.T) {
	original := []executionValue{
		interfaceArgumentValue(11),
		interfaceArgumentValue(22),
		interfaceArgumentValue(33),
	}
	want := append([]executionValue(nil), original...)
	receiver := interfaceArgumentValue(44)

	result, err := modelBorrowInterfaceArguments(original, receiver, func(arguments []executionValue) (executionValue, error) {
		if arguments[0] != receiver || arguments[1] != want[1] || arguments[2] != want[2] {
			t.Fatalf("borrowed arguments = %#v", arguments)
		}
		return arguments[2], nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if result != want[2] {
		t.Fatalf("result = %#v, want %#v", result, want[2])
	}
	assertInterfaceArgumentScratch(t, original, want)
}

func TestInterfaceArgumentBorrowModelRestoresAfterError(t *testing.T) {
	original := []executionValue{
		interfaceArgumentValue(51),
		interfaceArgumentValue(52),
	}
	want := append([]executionValue(nil), original...)
	wantErr := errors.New("modeled callee failure")

	_, err := modelBorrowInterfaceArguments(original, interfaceArgumentValue(53), func(arguments []executionValue) (executionValue, error) {
		if arguments[0] == want[0] {
			t.Fatal("receiver substitution was not visible to modeled callee")
		}
		return executionValue{}, wantErr
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
	assertInterfaceArgumentScratch(t, original, want)
}

func TestInterfaceArgumentBorrowModelNestsLIFO(t *testing.T) {
	original := []executionValue{interfaceArgumentValue(61), interfaceArgumentValue(62)}
	want := append([]executionValue(nil), original...)
	outer := interfaceArgumentValue(63)
	inner := interfaceArgumentValue(64)

	_, err := modelBorrowInterfaceArguments(original, outer, func(arguments []executionValue) (executionValue, error) {
		if arguments[0] != outer {
			t.Fatalf("outer receiver = %#v, want %#v", arguments[0], outer)
		}
		_, nestedErr := modelBorrowInterfaceArguments(arguments, inner, func(nested []executionValue) (executionValue, error) {
			if nested[0] != inner {
				t.Fatalf("inner receiver = %#v, want %#v", nested[0], inner)
			}
			return nested[1], nil
		})
		if nestedErr != nil {
			return executionValue{}, nestedErr
		}
		if arguments[0] != outer {
			t.Fatalf("nested restore = %#v, want outer %#v", arguments[0], outer)
		}
		return arguments[1], nil
	})
	if err != nil {
		t.Fatal(err)
	}
	assertInterfaceArgumentScratch(t, original, want)
}

func TestInterfaceArgumentBorrowModelRejectsMissingReceiver(t *testing.T) {
	if _, err := modelBorrowInterfaceArguments(nil, interfaceArgumentValue(1), nil); err == nil {
		t.Fatal("missing receiver was accepted")
	}
}

func TestInterfaceArgumentBorrowModelAllocationCeiling(t *testing.T) {
	arguments := []executionValue{
		interfaceArgumentValue(71),
		interfaceArgumentValue(72),
		interfaceArgumentValue(73),
		interfaceArgumentValue(74),
	}
	receiver := interfaceArgumentValue(75)
	callee := func(current []executionValue) (executionValue, error) {
		interfaceArgumentBorrowSink = current[3]
		return current[3], nil
	}

	copied := testing.AllocsPerRun(1000, func() {
		_, _ = modelCopyInterfaceArguments(arguments, receiver, callee)
	})
	borrowed := testing.AllocsPerRun(1000, func() {
		_, _ = modelBorrowInterfaceArguments(arguments, receiver, callee)
	})
	doubleCopied := testing.AllocsPerRun(1000, func() {
		_, _ = modelDoubleCopyInterfaceArguments(arguments, receiver, callee)
	})
	if copied != 1 {
		t.Fatalf("copied allocations = %.2f, want 1", copied)
	}
	if doubleCopied != 2 {
		t.Fatalf("double-copied allocations = %.2f, want 2", doubleCopied)
	}
	if borrowed != 0 {
		t.Fatalf("borrowed allocations = %.2f, want 0", borrowed)
	}
}

func BenchmarkInterfaceArgumentBorrowFeasibility(b *testing.B) {
	arguments := []executionValue{
		interfaceArgumentValue(81),
		interfaceArgumentValue(82),
		interfaceArgumentValue(83),
		interfaceArgumentValue(84),
	}
	receiver := interfaceArgumentValue(85)
	callee := func(current []executionValue) (executionValue, error) {
		return current[3], nil
	}

	b.Run("copied", func(b *testing.B) {
		for range b.N {
			interfaceArgumentBorrowSink, _ = modelCopyInterfaceArguments(arguments, receiver, callee)
		}
		runtime.KeepAlive(arguments)
	})
	b.Run("double-copied", func(b *testing.B) {
		for range b.N {
			interfaceArgumentBorrowSink, _ = modelDoubleCopyInterfaceArguments(arguments, receiver, callee)
		}
		runtime.KeepAlive(arguments)
	})
	b.Run("borrowed", func(b *testing.B) {
		for range b.N {
			interfaceArgumentBorrowSink, _ = modelBorrowInterfaceArguments(arguments, receiver, callee)
		}
		runtime.KeepAlive(arguments)
	})
}

type interfaceArgumentModelCallee func([]executionValue) (executionValue, error)

func interfaceArgumentValue(payload uint64) executionValue {
	return executionCell(semanticabi.Cell{
		Tag:     semanticabi.TagKindInteger,
		Aux:     4,
		Payload: payload,
	})
}

func modelCopyInterfaceArguments(
	arguments []executionValue,
	receiver executionValue,
	callee interfaceArgumentModelCallee,
) (executionValue, error) {
	callArguments := append([]executionValue(nil), arguments...)
	if len(callArguments) == 0 {
		return executionValue{}, errors.New("interface method has no receiver")
	}
	callArguments[0] = receiver
	return callee(callArguments)
}

func modelDoubleCopyInterfaceArguments(
	arguments []executionValue,
	receiver executionValue,
	callee interfaceArgumentModelCallee,
) (executionValue, error) {
	outer := append([]executionValue(nil), arguments...)
	if len(outer) == 0 {
		return executionValue{}, errors.New("interface method has no receiver")
	}
	outer[0] = receiver
	return modelCopyInterfaceArguments(outer, receiver, callee)
}

func modelBorrowInterfaceArguments(
	arguments []executionValue,
	receiver executionValue,
	callee interfaceArgumentModelCallee,
) (result executionValue, err error) {
	if len(arguments) == 0 {
		return executionValue{}, errors.New("interface method has no receiver")
	}
	original := arguments[0]
	arguments[0] = receiver
	defer func() {
		arguments[0] = original
	}()
	return callee(arguments)
}

func assertInterfaceArgumentScratch(
	t *testing.T,
	got []executionValue,
	want []executionValue,
) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("scratch length = %d, want %d", len(got), len(want))
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("scratch[%d] = %#v, want %#v", index, got[index], want[index])
		}
	}
}
