package runtime

import "testing"

func TestHostHandleIdentityAndOpacity(t *testing.T) {
	for _, object := range []any{new(int), make(chan int), map[string]int{"x": 1}} {
		left, err := NewHostHandleValue("IoHandle", object)
		if err != nil {
			t.Fatal(err)
		}
		right, err := NewHostHandleValue("IoHandle", object)
		if err != nil {
			t.Fatal(err)
		}
		process, err := NewHostHandleValue("ProcHandle", object)
		if err != nil {
			t.Fatal(err)
		}
		if !left.Equal(right) || left.IdentityHash() != right.IdentityHash() || left.Equal(process) {
			t.Fatal("opaque identity changed across wrappers or primitive types")
		}
		if left.Display() != "<IoHandle>" || process.Display() != "<ProcHandle>" {
			t.Fatal("opaque display exposed a host object")
		}
	}
	for _, object := range []any{nil, (*int)(nil), 42, []int{1}, func() {}} {
		if _, err := NewHostHandleValue("IoHandle", object); err == nil {
			t.Fatalf("accepted non-reference host payload %T", object)
		}
	}
}
