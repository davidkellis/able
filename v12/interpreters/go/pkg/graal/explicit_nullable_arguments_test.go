package graal

import "testing"

func TestExplicitNullableGenericArguments(t *testing.T) {
	source := `type Tail = !nil
union Choice = Error | nil
fn check<T>(tail:T)->bool{tail==nil}
fn forward<U>()->bool{check<U>()}
fn main(){print(check<nil>());print(check<!nil>());print(check<?i64>())
print(check<Tail>());print(check<Choice>());print(check<(Error | nil)>())
print(forward<Tail>());required:=check<!i32>();print(required(7))}`
	runScopedSource(t, source, "true\ntrue\ntrue\ntrue\ntrue\ntrue\ntrue\nfalse\n", false)
}

func TestExplicitNullableGenericClosuresAndSpawn(t *testing.T) {
	source := `fn pick<T>(n:i32,tail:T)->i32{n}
fn event(n:i32)->i32{print(n);n}
fn main(){print(pick<!nil>(event(7)))
partial:=pick<!nil>();print(partial(9))
check:=fn<T>(tail:T)->bool{tail==nil};print(check<!nil>())
task:=spawn pick<!nil>(event(13));print(task.value()or{e=>raise e})}`
	runScopedSource(t, source, "7\n7\n9\ntrue\n13\n13\n", false)
}

func TestExplicitNullableMethodArguments(t *testing.T) {
	source := `struct Box
methods Box{fn check<T>(self:Self,tail:T)->bool{tail==nil}}
fn main(){b:=Box;print(b.check<!nil>());print(b.check<?String>())
task:=spawn b.check<!nil>();print(task.value()or{e=>raise e})}`
	runScopedSource(t, source, "true\ntrue\ntrue\n", false)
}

func TestExplicitNullableArgumentsRetainDeclarationScope(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	entry := writeReexportPackage(t, map[string]string{
		"producer.able": `package producer
private type Wrapped T = !T
fn check<T>(tail:Wrapped T)->bool{tail==nil}
fn direct<T>(tail:T)->bool{tail==nil}`,
		"main.able": `import collisions.producer.{check,direct}
type Wrapped T = Array T
type Tail = ?String
fn main(){print(check<nil>());print(direct<Tail>())}`,
	})
	runImplementationEntry(t, entry, "true\ntrue\n")
}

func TestExplicitNullableDynamicArguments(t *testing.T) {
	source := `fn main(){p:=dyn.def_package("explicit.nullable")or{e=>raise e}
p.def("fn check<T>(tail:T)->bool{tail==nil}")or{e=>raise e}
dynimport explicit.nullable.{check}
print(check<!nil>());print(check<?i64>())
task:=spawn check<!nil>();print(task.value()or{e=>raise e})}`
	runScopedSource(t, source, "true\ntrue\ntrue\n", false)
}

func TestExplicitNullableInterfaceArguments(t *testing.T) {
	source := `interface Check{fn check<T>(self:Self,tail:T)->bool}
struct Box
impl Check for Box{fn check<T>(self:Self,tail:T)->bool{tail==nil}}
fn main(){b:Check:=Box;print(b.check<!nil>())
task:=spawn b.check<?String>();print(task.value()or{e=>raise e})}`
	runScopedSource(t, source, "true\ntrue\n", false)
}

func TestExplicitNullableGenericArity(t *testing.T) {
	for _, expression := range []string{"check<!nil,i64>()", "check<!nil>(nil,nil)"} {
		t.Run(expression, func(t *testing.T) {
			if _, err := compileSource("explicit_nullable_arity.able", []byte(`fn check<T>(tail:T)->bool{tail==nil};fn main(){print(`+expression+`)}`)); err == nil {
				t.Fatal("invalid generic call accepted")
			}
		})
	}
}
