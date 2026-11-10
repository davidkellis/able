package runtime

import (
	"errors"
	"testing"
)

func TestIteratorCloseWithErrorPreservesIdentityAndTerminalState(t *testing.T) {
	failure := errors.New("close payload")
	calls := 0
	iter := NewIteratorValueFromHostDriver(IteratorHostDriver{
		Next:        func() (Value, bool, error) { t.Fatal("closed iterator resumed"); return nil, false, nil },
		FinalizeErr: func() error { calls++; return failure },
	}, false)
	if got := iter.CloseWithError(); got != failure {
		t.Fatalf("lost failure identity: %v", got)
	}
	if got := iter.CloseWithError(); got != nil || calls != 1 {
		t.Fatalf("cleanup repeated: %v, %d", got, calls)
	}
	if value, done, err := iter.Next(); err != nil || !done || value != IteratorEnd {
		t.Fatalf("next after close: %v %t %v", value, done, err)
	}
	driver, closed := iter.HostDriverSnapshot()
	restored := NewIteratorValueFromHostDriver(driver, closed)
	if err := restored.CloseWithError(); err != nil || calls != 1 {
		t.Fatalf("restored closed driver repeated cleanup: %v %d", err, calls)
	}
}
