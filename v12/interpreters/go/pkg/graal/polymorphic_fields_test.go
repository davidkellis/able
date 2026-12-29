package graal

import "testing"

func TestPolymorphicFieldNamedDeclaration(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_field", "",
		`struct Box F {echo:F}; interface Echo {fn echo<T>(self:Self,value:T)->String}; impl<F> Echo for Box F {fn echo<T>(self:Self,value:T)->String {"method"}}; fn identity<T>(value:T)->T {value}; fn make() {Box {echo:identity}}`,
		"make,echo", `print(box.echo<i64>(7));print(box.echo("text"));saved:=box.echo;print(saved<bool>(false));task:=spawn box.echo<i64>(9);print(task.value() or {e=>raise e})`,
		"7\ntext\nfalse\n9\n",
	}})
}

func TestPolymorphicFieldCapturedCells(t *testing.T) {
	runDynamicMethodTests(t, []dynamicMethodTest{{
		"polymorphic_capture", "",
		`struct Box F {echo:F}; fn make() {count:=0; Box {echo:fn<T>(value:T)->T {count+=1; print(count); value}}}`,
		"make", `saved:=box.echo;print(saved(7_i64));print(saved("text"));print(box.echo(false));other:=make();print(other.echo(9_i64));print(saved(true))`,
		"1\n7\n2\ntext\n3\nfalse\n1\n9\n4\ntrue\n",
	}})
}

func TestPolymorphicValueSharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	runImplementationEntry(t, "../../../../fixtures/exec/13_46_opaque_polymorphic_values/main.able", "1\n7\n2\ntext\n3\nfalse\n1\n13\n4\nvoid\n5\nmissing\n17\n")
}
