package typechecker

import (
	"strings"
	"testing"

	"able/interpreter-go/pkg/parser"
)

func TestFixedCallArgumentMembership(t *testing.T) {
	const prelude = `fn identity<T>(value:T)->T{value}
struct Problem{code:i64}
impl Error for Problem{fn message(self:Self)->String{"problem"};fn cause(self:Self)->?Error{nil}}
type Completion = !void
union Finished = void | Error
`
	for _, test := range []struct{ name, source, want string }{
		{"result error", `fn main(){identity<!void>(Problem{code:7_i64}) or {}}`, ""},
		{"alias error", `fn main(){identity<Completion>(Problem{code:7_i64}) or {}}`, ""},
		{"union error", `fn main(){identity<Finished>(Problem{code:7_i64}) or {}}`, ""},
		{"literal error", `fn main(){identity<(Error|void)>(Problem{code:7_i64}) or {}}`, ""},
		{"result void", `fn main(){identity<!void>(void) or {}}`, ""},
		{"union void", `fn main(){identity<Finished>(void) or {}}`, ""},
		{"error view", `fn main(){p:Error:=Problem{code:7_i64};identity<!void>(p) or {}}`, ""},
		{"error union", `union Failures = Problem | FutureError
fn main(){p:Failures:=Problem{code:7_i64};identity<!void>(p) or {}}`, ""},
		{"ambient parameter", `fn relay<T>(value:T)->T{identity<T>(value)}`, ""},
		{"numeric conversion", `fn main(){identity<i64>(7_i32)}`, ""},
		{"nullable conversion", `fn main(){identity<?i64>(7_i32)}`, ""},
		{"nonmember nil", `fn main(){identity<!void>(nil)}`, "type parameter T"},
		{"nonmember bool", `fn main(){identity<!void>(false)}`, "type parameter T"},
		{"nonmember integer", `fn main(){identity<!void>(7_i64)}`, "type parameter T"},
		{"inferred invariance", `fn same<T>(a:T,b:T)->T{a};fn main(){same(7_i32,8_i64)}`, "type parameter T"},
		{"partial invariance", `fn same<T,U>(a:T,b:U,c:U)->T{a};fn main(){same<i64>(7_i32,8_i32,9_i64)}`, "type parameter U"},
	} {
		t.Run(test.name, func(t *testing.T) {
			p, err := parser.NewModuleParser()
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			module, err := p.ParseModule([]byte(prelude + test.source))
			if err != nil {
				t.Fatal(err)
			}
			diagnostics, err := New().CheckModule(module)
			if err != nil {
				t.Fatal(err)
			}
			if test.want == "" {
				if len(diagnostics) != 0 {
					t.Fatalf("unexpected diagnostics: %v", diagnostics)
				}
				return
			}
			for _, diagnostic := range diagnostics {
				if strings.Contains(diagnostic.Message, test.want) {
					return
				}
			}
			t.Fatalf("missing %q: %v", test.want, diagnostics)
		})
	}
}
