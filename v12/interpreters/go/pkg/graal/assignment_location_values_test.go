package graal

import "testing"

func TestAssignmentLocationValues(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"protocol_union", `interface Index Key Value{fn get(self:Self,key:Key)->!Value};interface IndexMut Key Value{fn set(self:Self,key:Key,value:Value)->!void};union Value=i32|String;struct Problem{code:i32};impl Error for Problem{fn message(self:Self)->String{"denied"};fn cause(self:Self)->?Error{nil}};struct Box{value:Value};impl Index i32 Value for Box{fn get(self:Self,key:i32)->!Value{print("getter should not run");self.value}};impl IndexMut i32 Value for Box{fn set(self:Self,key:i32,value:Value)->!void{if key < 0{return Problem{code:key}};self.value=value;return void}};fn take(n:i32)->i32{n+1};fn main(){box:=Box{value:0};print(take((box[0]=7)!));failed:=(box[-1]=9);failed match{case problem:Problem=>print(problem.code),case _=>print("bad")};print(box.value match{case n:i32=>n,case _=>-1})}`, "8\n-1\n7\n"},
		{"implicit_field", `struct Slot{value:i32|String};fn take(n:i32)->i32{n+1};fn update(box:Slot)->i32{assigned:=(#value=7);take(assigned)};fn main(){box:=Slot{value:0};print(update(box))}`, "8\n"},
		{"native_index_once", `union Value=i32|String;fn take(n:i32)->i32{n+1};fn main(){hits:=0;slot:Array Value:=[0];target:=fn()->Array Value{hits+=1;slot};rhs:=fn()->i32{print(hits);7};assigned:=(target()[0]=rhs());print(take(assigned!));print(hits)}`, "0\n8\n1\n"},
		{"index_failure", `union Value=i32|String;fn main(){slot:Array Value:=[0];assigned:=(slot[2]=7);print(assigned match{case _:Error=>true,case _=>false});print(slot[0]! match{case value:i32=>value,case _=>-1})}`, "true\n0\n"},
		{"field_union", `struct Slot{value:i32|String};fn take(n:i32)->i32{n+1};fn main(){box:=Slot{value:0};assigned:=(box.value=7);print(take(assigned))}`, "8\n"},
		{"field_union_direct", `struct Slot{value:i32|String};fn take(n:i32)->i32{n+1};fn main(){box:=Slot{value:0};print(take((box.value=7)))}`, "8\n"},
		{"interface_binding", `interface Named{fn name(self:Self)->String};struct Box{value:i32};impl Named for Box{fn name(self:Self)->String{"box"}};fn main(){slot:Named:=Box{value:0};assigned:=(slot=Box{value:7});assigned match{case concrete:Box=>print(concrete.value),case _=>print("bad")}}`, "7\n"},
		{"indexed_union", `union Value=i32|String;fn take(n:i32)->i32{n+1};fn main(){slot:Array Value:=[0];assigned:=(slot[0]=7);print(take(assigned!))}`, "8\n"},
		{"field_once", `struct Slot{value:i32|String};fn take(n:i32)->i32{n+1};fn main(){hits:=0;box:=Slot{value:0};target:=fn()->Slot{hits+=1;box};rhs:=fn()->i32{print(hits);7};assigned:=(target().value=rhs());print(take(assigned));print(hits)}`, "0\n8\n1\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := runJar(t, graalJava(t), compileJar(t, "assignment_location.able", test.source)); got != test.want {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestAssignmentLocationValuesFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/05_03_assignment_location_values/main.able", "8\n8\n0\n10\n1\n12\ntrue\n11\n1\n10\n2\n18\n-3\n17\n23\n")
}
