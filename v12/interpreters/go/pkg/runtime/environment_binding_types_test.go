package runtime

import (
	"sync"
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestEnvironmentBindingTypesConcurrentRegistration(t *testing.T) {
	env := NewEnvironment(nil)
	env.Define("value", NilValue{})
	annotation := ast.Ty("i64")
	var workers sync.WaitGroup
	for worker := 0; worker < 8; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for step := 0; step < 100; step++ {
				env.SetBindingType("value", annotation)
				if env.BindingType("value") != annotation {
					t.Error("concurrent registration lost the declared type")
				}
			}
		}()
	}
	workers.Wait()
}

func TestEnvironmentBindingTypeOwnershipAndReuse(t *testing.T) {
	for _, single := range []bool{false, true} {
		root := NewEnvironment(nil)
		if single {
			root.SetSingleThread()
		}
		root.Define("x", NilValue{})
		annotation := ast.Ty("i64")
		root.SetBindingType("x", annotation)
		child := NewEnvironment(root)
		if child.BindingType("x") != annotation {
			t.Fatal("child lost parent binding annotation")
		}
		child.Define("x", NilValue{})
		if child.BindingType("x") != nil {
			t.Fatal("unannotated shadow inherited parent type")
		}
		child.SetBindingType("x", ast.Ty("i32"))
		child.ResetForSingleBindingReuse(root, 1, "x", NilValue{})
		if child.BindingType("x") != nil || root.BindingType("x") != annotation {
			t.Fatal("reused environment retained a previous binding type")
		}
	}
}
