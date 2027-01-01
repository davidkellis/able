package graal

import "testing"

func TestExplicitGenericArgumentConversions(t *testing.T) {
	source := `fn identity<T>(value:T)->T{value}
struct Problem{code:i64}
impl Error for Problem{fn message(self:Self)->String{` + "`${self.code}`" + `};fn cause(self:Self)->?Error{nil}}
fn main(){n:i64:=identity<i64>(13_i32);print(n)
print(identity<?String>("present")or{"wrong"})
problem:=Problem{code:13_i64};returned:=identity<!nil>(problem);problem.code=17_i64
print(returned or{e=>e match{case failure:Error=>failure.message(),case nil=>"nil"}})}`
	runScopedSource(t, source, "13\npresent\n17\n", false)
}

func TestExplicitGenericArgumentConversionsRetainInvariance(t *testing.T) {
	for _, expression := range []string{
		"identity<u8>(256_i32)",
		"identity<i64>(3_u64)",
		"do {items:Array i32:=[1_i32];identity<(Array i64)>(items)}",
		"pair(1_i64,2_i32)",
		"pair(1_i32,2_i64)",
	} {
		t.Run(expression, func(t *testing.T) {
			source := `fn identity<T>(value:T)->T{value};fn pair<T>(a:T,b:T)->T{a}
fn main(){print(` + expression + `)}`
			if _, err := compileSource("invariant_explicit_argument.able", []byte(source)); err == nil {
				t.Fatal("incompatible generic argument accepted")
			}
		})
	}
}

func TestFixedGenericContextStopsAtUnionCycles(t *testing.T) {
	previous := allUnions
	defer func() { allUnions = previous }()
	cycle := valType{kind: kindUnion, class: "able/prog/FixedContextCycle"}
	allUnions = map[string]*unionLayout{cycle.class: {className: cycle.class, variants: []valType{cycle, nilType()}}}
	if fixedArgumentContextAllowed(cycle) {
		t.Fatal("a cycle supplied an unsupported closed-context proof")
	}
}
