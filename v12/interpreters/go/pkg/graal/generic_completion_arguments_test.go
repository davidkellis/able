package graal

import "testing"

const genericCompletionProblem = `fn identity<T>(value:T)->T{value}
struct Problem{code:i64}
impl Error for Problem{fn message(self:Self)->String{` + "`${self.code}`" + `};fn cause(self:Self)->?Error{nil}}
type Completion = !void
union Finished = void | Error
`

func TestGenericCompletionErrorArguments(t *testing.T) {
	for _, spelling := range []string{"!void", "Completion", "Finished", "(void | Error)", "(Error | void)"} {
		t.Run(spelling, func(t *testing.T) {
			source := genericCompletionProblem + `fn main(){p:=Problem{code:7_i64};r:=identity<` + spelling + `>(p);p.code=17_i64;print(r or{e=>e.message()});print(identity<` + spelling + `>(void)==void)}`
			runScopedSource(t, source, "17\ntrue\n", false)
		})
	}
}

func TestGenericCompletionErrorViewsAndUnionArguments(t *testing.T) {
	source := genericCompletionProblem + `union Failures = Problem | FutureError
fn relay<T>(value:T)->T{identity<T>(value)}
fn main(){p:=Problem{code:7_i64};view:Error:=p;sum:Failures:=p
a:=identity<!void>(view);b:=identity<!void>(sum);c:=relay<!void>(p)
p.code=19_i64;print(a or{e=>e.message()});print(b or{e=>e.message()});print(c or{e=>e.message()})}`
	runScopedSource(t, source, "19\n19\n19\n", false)
}

func TestGenericCompletionRetainsNonmemberRejection(t *testing.T) {
	for _, argument := range []string{"7_i64", "false", "nil", `"other"`} {
		t.Run(argument, func(t *testing.T) {
			if _, err := compileSource("completion_member.able", []byte(genericCompletionProblem+`fn main(){identity<!void>(`+argument+`)}`)); err == nil {
				t.Fatal("nonmember acquired an unspecified discard-to-void conversion")
			}
		})
	}
}

func TestGenericCompletionRetainedCallable(t *testing.T) {
	source := genericCompletionProblem + `fn main(){p:=Problem{code:7_i64};held:=identity;r:=held<!void>(p);p.code=23_i64;print(r or{e=>e.message()})}`
	runScopedSource(t, source, "23\n", false)
}

func TestBuiltinErrorDeclarationDependencies(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"field", `struct Holder{error:FutureError};fn main(){h:=Holder{error:FutureError{details:"retained"}};print(h.error.message())}`, "retained\n"},
		{"shadow", `struct FutureError{code:i64};union Local=FutureError|nil;fn main(){v:Local:=FutureError{code:29_i64};v match{case FutureError{code}=>print(code),case nil=>print(0)}}`, "29\n"},
	} {
		t.Run(test.name, func(t *testing.T) { runScopedSource(t, test.source, test.want, false) })
	}
}
