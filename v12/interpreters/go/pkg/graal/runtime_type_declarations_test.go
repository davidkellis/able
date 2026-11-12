package graal

import "testing"

func TestRuntimeTypeDeclarationDependencies(t *testing.T) {
	for _, test := range []struct{ name, source, want string }{
		{"status field", `struct Holder{status:FutureStatus}
fn main(){h:=Holder{status:Pending};print(h.status match{case Pending{}=>"pending",case _=>"other"})}`, "pending\n"},
		{"status union", `union Choice=FutureStatus|i64
fn main(){v:Choice:=Resolved;print(v match{case Resolved{}=>"resolved",case _=>"other"})}`, "resolved\n"},
		{"parse field and union", `struct Holder{error:ParseError}
union Failure=ParseError|nil
fn main(){e:=ParseError{message:"parse",span:Span{start:3_u64,end:8_u64},is_incomplete:false};h:=Holder{error:e};v:Error:=h.error;print(v.message());print(h.error.span.start);print(h.error.is_incomplete);f:Failure:=e;print(f match{case p:ParseError=>p.span.end,case _=>0_u64})}`, "parse\n3\nfalse\n8\n"},
		{"source union", `struct Waiting;
union FutureStatus=Waiting|i64
struct Holder{status:FutureStatus}
fn main(){h:=Holder{status:Waiting};print(h.status match{case Waiting{}=>"local",case _=>"other"})}`, "local\n"},
		{"source structs", `struct FutureStatus{code:i64}
struct ParseError{code:i64}
struct Span{code:i64}
struct Holder{status:FutureStatus,error:ParseError,span:Span}
fn main(){h:=Holder{status:FutureStatus{code:7_i64},error:ParseError{code:11_i64},span:Span{code:13_i64}};print(h.status.code+h.error.code+h.span.code)}`, "31\n"},
		{"source alias and canonical status", `type FutureStatus=i64
struct Holder{status:FutureStatus}
fn main(){h:=Holder{status:31_i64};print(h.status);task:=spawn{7_i64};print(task.value());print(task.status() match{case Resolved{}=>"done",case _=>"other"})}`, "31\n7\ndone\n"},
	} {
		for _, scope := range []struct{ name, prefix string }{{"single", ""}, {"package", "package declaration_types\n"}} {
			t.Run(test.name+"/"+scope.name, func(t *testing.T) {
				runScopedSource(t, scope.prefix+test.source, test.want, false)
			})
		}
	}
}
