package typechecker

import (
	"able/interpreter-go/pkg/parser"
	"testing"
)

func TestConstrainedStaticRetainsAllSourceParameters(t *testing.T) {
	for _, tc := range []struct {
		name, call string
		valid      bool
	}{
		{"callback", `T.build(fn(v:i64)->i64{v+2_i64})`, true},
		{"same_subject", `T.accept(item)`, true},
		{"instance", `item.feed(fn(v:i64)->i64{v+2_i64})`, true},
		{"missing_static", `T.build()`, false},
		{"missing_subject", `T.accept()`, false},
		{"extra_instance", `item.feed(item,fn(v:i64)->i64{v})`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := `interface Build U{fn build(cb:fn(i64)->i64)->i64;fn accept(value:U)->i64;fn feed(self:Self,cb:fn(i64)->i64)->i64};fn probe<T:Build T>(item:T)->i64{` + tc.call + `}`
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(source))
			if err != nil {
				t.Fatal(err)
			}
			diagnostics, err := New().CheckModule(module)
			if err != nil {
				t.Fatal(err)
			}
			if tc.valid && len(diagnostics) != 0 {
				t.Fatalf("valid constrained call: %v", diagnostics)
			}
			if !tc.valid && len(diagnostics) == 0 {
				t.Fatal("invalid result/arity contract accepted")
			}
		})
	}
}
