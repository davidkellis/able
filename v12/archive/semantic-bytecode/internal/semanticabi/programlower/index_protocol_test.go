package programlower

import (
	"path/filepath"
	goruntime "runtime"
	"testing"

	"able/interpreter-go/pkg/ast"
	"able/interpreter-go/pkg/driver"
	"able/interpreter-go/pkg/typechecker"
)

func TestIndexProtocolSelectionsFreezeNativeAndNominalTargets(t *testing.T) {
	_, source, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate index protocol test")
	}
	projectRoot := filepath.Clean(filepath.Join(
		filepath.Dir(source),
		"..", "..", "..", "..", "..", "..",
	))
	loader, err := driver.NewLoader([]driver.SearchPath{
		{
			Path: filepath.Join(projectRoot, "v12", "kernel", "src"),
			Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace,
		},
		{
			Path: filepath.Join(projectRoot, "..", "able-stdlib", "src"),
			Kind: driver.RootStdlib, StdlibSource: driver.StdlibSourceWorkspace,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer loader.Close()
	entry := filepath.Join(
		projectRoot,
		"v12", "fixtures", "exec",
		"06_03_operator_overloading_interfaces", "main.able",
	)
	loaded, err := loader.Load(entry)
	if err != nil {
		t.Fatal(err)
	}
	checked, err := CheckProgram(loaded)
	if err != nil {
		t.Fatal(err)
	}
	result := checked.Result()
	selections := result.Methods[loaded.Entry.Package]
	var nominalGets, nominalSets, nativeGets, nativeSets int
	ast.Walk(loaded.Entry.AST, func(node ast.Node) bool {
		switch value := node.(type) {
		case *ast.IndexExpression:
			selection, selected := selections[value]
			if selected &&
				selection.Implementation != nil {
				nominalGets++
			} else if selected &&
				selection.Kind == typechecker.MethodSelectionNativeIndex {
				nativeGets++
			} else if nativeIndexCarrierFromModule(loaded.Entry, value) {
				nativeGets++
			}
		case *ast.AssignmentExpression:
			_, indexed := value.Left.(*ast.IndexExpression)
			if !indexed {
				break
			}
			selection, selected := selections[value]
			if selected &&
				selection.Implementation != nil {
				nominalSets++
			} else if selected &&
				selection.Kind == typechecker.MethodSelectionNativeIndex {
				nativeSets++
			} else if nativeIndexCarrierFromModule(loaded.Entry, value) {
				nativeSets++
			}
		}
		return true
	})
	if nominalGets != 3 || nominalSets != 1 ||
		nativeGets != 2 || nativeSets != 1 {
		t.Fatalf(
			"protocol selections nominal(get=%d set=%d) native(get=%d set=%d)",
			nominalGets,
			nominalSets,
			nativeGets,
			nativeSets,
		)
	}
}
