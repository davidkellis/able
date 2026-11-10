package gobinding_test

import (
	"able/interpreter-go/internal/semanticabi/gobinding"
	"able/interpreter-go/pkg/runtime"
	"errors"
	"testing"
)

func TestIteratorCleanupFailureSurvivesHostDriverRoundTrip(t *testing.T) {
	failure := errors.New("cleanup payload")
	calls := 0
	retained := &runtime.ArrayValue{Elements: []runtime.Value{runtime.VoidValue{}, runtime.NilValue{}}}
	iter := runtime.NewIteratorValueFromHostDriver(runtime.IteratorHostDriver{
		Next:        func() (runtime.Value, bool, error) { return runtime.IteratorEnd, true, nil },
		FinalizeErr: func() error { calls++; return failure },
		Retained:    []runtime.Value{retained},
	}, false)
	values, _, err := gobinding.RoundTrip(iter, retained)
	if err != nil {
		t.Fatal(err)
	}
	restored := values[0].(*runtime.IteratorValue)
	driver, closed := restored.HostDriverSnapshot()
	if closed || driver.FinalizeErr == nil || driver.Retained[0] != values[1] {
		t.Fatal("lost callback, root or open state")
	}
	if got := restored.CloseWithError(); got != failure || calls != 1 {
		t.Fatalf("failure changed: %v %d", got, calls)
	}
	values, _, err = gobinding.RoundTrip(restored)
	if err != nil {
		t.Fatal(err)
	}
	if err := values[0].(*runtime.IteratorValue).CloseWithError(); err != nil || calls != 1 {
		t.Fatalf("closed snapshot repeated cleanup: %v %d", err, calls)
	}
}
