package graal

import "testing"

const inherentResultContextSource = `struct Parcel T {items:Array T}
struct Maker T {value:T}
methods Maker T {
 fn make<U>(self:Self,items:Array U)->Parcel U {Parcel U {items:items}}
 fn empty<U>(self:Self)->Parcel U {Parcel U {items:[]}}
 fn transform<U>(self:Self,apply:T->U)->Parcel U {Parcel U {items:[apply(self.value)]}}
}
struct Factory {}
methods Factory {fn empty<T>()->Parcel T {Parcel T {items:[]}}}
fn explicit()->Parcel u8 {return Maker i32 {value:1}.make([])}
fn implicit()->Parcel u8 {Maker i32 {value:1}.empty()}
fn callback()->Parcel u8 {Maker i32 {value:1}.transform({value=>255})}
fn literal()->Parcel u8 {Maker i32 {value:1}.make([1,255])}
fn static()->Parcel u8 {Factory.empty()}
fn main() {
 print(explicit().items.len());print(implicit().items.len());print(callback().items[0])
 print(literal().items[1]);print(static().items.len())
}`

func TestInherentGenericMethodsUseResultAndArgumentContexts(t *testing.T) {
	if got := runJar(t, graalJava(t), compileJar(t, "method_result_context.able", inherentResultContextSource)); got != "0\n0\n255\n255\n0\n" {
		t.Fatalf("method contexts: %q", got)
	}
}

func TestInherentMethodResultContextRejectsConcreteConflicts(t *testing.T) {
	for _, call := range []string{"maker.make([256])", "maker.make([1_i64])", "maker.make<i64>([1])"} {
		source := `struct Parcel T {items:Array T};struct Maker {};methods Maker {fn make<U>(self:Self,items:Array U)->Parcel U {Parcel U {items:items}}}
fn invalid()->Parcel u8 {maker:=Maker {};` + call + `};fn main() {}`
		if _, err := compileSource("invalid_method_context.able", []byte(source)); err == nil {
			t.Fatalf("conflicting method result accepted: %s", call)
		}
	}
}

func TestGenericInterfaceMethodsUseResultContext(t *testing.T) {
	// A wrapper named empty would itself win the unified callable pool.
	source := `struct Parcel T {items:Array T}
interface Build {fn make<T>(self:Self,items:Array T)->Parcel T;fn empty<T>(self:Self)->Parcel T;fn map<T>(self:Self,apply:i32->T)->Parcel T}
struct Builder {}
impl Build for Builder {
 fn make<T>(self:Self,items:Array T)->Parcel T {Parcel T {items:items}}
 fn empty<T>(self:Self)->Parcel T {Parcel T {items:[]}}
 fn map<T>(self:Self,apply:i32->T)->Parcel T {Parcel T {items:[apply(7)]}}
}

fn direct()->Parcel u8 {Builder {}.make([])}
fn absent(value:Build)->Parcel u8 {value.empty()}
fn bytes()->Parcel u8 {Builder {}.make([1,255])}
fn callback(value:Build)->Parcel u8 {value.map({n=>255})}
fn main() {print(direct().items.len());print(absent(Builder {}).items.len());print(bytes().items[1]);print(callback(Builder {}).items[0])}`
	if got := runJar(t, graalJava(t), compileJar(t, "interface_result_context.able", source)); got != "0\n0\n255\n255\n" {
		t.Fatalf("interface method contexts: %q", got)
	}
}

func TestInterfaceMethodResultContextRejectsConflictsAndExtraArguments(t *testing.T) {
	for _, call := range []string{"builder.make([256])", "builder.make([1_i64])", "builder.make<i64>([1])", "builder.make<u8,i32>([1])"} {
		source := `struct Parcel T {items:Array T};interface Build {fn make<U>(self:Self,items:Array U)->Parcel U}
struct Builder {};impl Build for Builder {fn make<U>(self:Self,items:Array U)->Parcel U {Parcel U {items:items}}}
fn invalid()->Parcel u8 {builder:Build:=Builder {};` + call + `};fn main() {}`
		if _, err := compileSource("invalid_interface_context.able", []byte(source)); err == nil {
			t.Fatalf("conflicting interface result accepted: %s", call)
		}
	}
}

func TestMethodCandidateContextDoesNotCommitLambdaAnnotations(t *testing.T) {
	source := `struct Chooser {}
methods Chooser {
 fn choose<U>(self:Self,apply:i32->U,kind:String)->U {apply(7)}
 fn choose<U>(self:Self,apply:String->U,kind:i32)->U {apply("x")}
}
fn selected()->u8 {Chooser {}.choose({value=>255},1)}
fn main() {print(selected())}`
	if got := runJar(t, graalJava(t), compileJar(t, "candidate_contexts.able", source)); got != "255\n" {
		t.Fatalf("candidate context committed: %q", got)
	}
}

func TestGenericInterfaceResultContextCompletesNullableTail(t *testing.T) {
	source := `interface Optional {fn value<T>(self:Self,input:?T)->Array T}
struct Builder {};impl Optional for Builder {fn value<T>(self:Self,input:?T)->Array T {[]}}
fn selected(value:Optional)->Array u8 {value.value()}
fn main() {print(selected(Builder {}).len())}`
	if got := runJar(t, graalJava(t), compileJar(t, "nullable_method_context.able", source)); got != "0\n" {
		t.Fatalf("nullable method context: %q", got)
	}
}
