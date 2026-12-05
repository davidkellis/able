package programlower

import (
	"path/filepath"
	"reflect"
	goruntime "runtime"
	"testing"
)

func TestIndexExpressionAdmissionIsCompleteAndDeterministic(t *testing.T) {
	_, source, _, ok := goruntime.Caller(0)
	if !ok {
		t.Fatal("locate programlower tests")
	}
	projectRoot := filepath.Clean(filepath.Join(
		filepath.Dir(source),
		"..", "..", "..", "..", "..", "..",
	))
	path := filepath.Join(
		projectRoot,
		"v12", "fixtures", "exec",
		"06_08_array_ops_mutability", "main.able",
	)
	module := parseModule(t, path)
	_, first, err := LowerModule(
		module,
		filepath.ToSlash(path),
		5_499,
		Options{},
	)
	if err != nil {
		t.Fatalf("first LowerModule: %v", err)
	}
	_, second, err := LowerModule(
		module,
		filepath.ToSlash(path),
		5_499,
		Options{},
	)
	if err != nil {
		t.Fatalf("second LowerModule: %v", err)
	}
	if first.FlowFunctions != 1 ||
		first.PreflightFunctions != 0 ||
		len(first.FlowRejections) != 0 {
		t.Fatalf("index admission coverage=%#v", first)
	}
	if !reflect.DeepEqual(first.FlowRejections, second.FlowRejections) {
		t.Fatalf(
			"rejections are not deterministic:\nfirst=%#v\nsecond=%#v",
			first.FlowRejections,
			second.FlowRejections,
		)
	}
}
