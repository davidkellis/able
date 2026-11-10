package parser

import (
	"testing"

	"able/interpreter-go/pkg/ast"
)

func TestParseJavaHostTarget(t *testing.T) {
	p, err := NewModuleParser()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	module, err := p.ParseModule([]byte(`prelude java {import java.time.Instant;}
extern java fn nano(value:i32)->i64 {return value + Instant.now().getNano();}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(module.Body) != 2 {
		t.Fatalf("body: %#v", module.Body)
	}
	prelude, ok := module.Body[0].(*ast.PreludeStatement)
	if !ok || prelude.Target != ast.HostTargetJava || prelude.Code != "import java.time.Instant;" {
		t.Fatalf("prelude: %#v", module.Body[0])
	}
	external, ok := module.Body[1].(*ast.ExternFunctionBody)
	if !ok || external.Target != ast.HostTargetJava || external.Signature.ID.Name != "nano" || external.Body != "return value + Instant.now().getNano();" {
		t.Fatalf("extern: %#v", module.Body[1])
	}
}
