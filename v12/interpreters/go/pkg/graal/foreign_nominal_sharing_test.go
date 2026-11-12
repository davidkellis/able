package graal

import "testing"

func TestForeignInterfaceSharedNominalArgumentsAndAliasing(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body := `import foreignproofs.defs.{Item,Transfer};struct Foreign {};struct Stop {};impl Error for Stop {fn message(self:Self)->String {"stop"};fn cause(self:Self)->?Error {nil}};impl Transfer for Foreign {fn change(self:Self,item:Item,delta:i64)->Item {item.value+=delta;item};fn maybe(self:Self,item:Item,present:bool)->?Item {if present {item} else {nil}};fn checked(self:Self,item:Item,present:bool)->!Item {if present {item} else {Stop {}}}};fn send(h:i64)->i64 {__able_channel_send(h,Foreign {});0_i64}`
	entry := foreignInterfaceProgram(t, body, `dynimport foreignproofs.runtime.{send};h:=__able_channel_new(1);send(h);view:=dyn.as_interface(__able_channel_receive(h),Transfer)!;item:=Item {value:5_i64};changed:=view.change(item,2_i64);print(changed.value);changed.value+=1_i64;print(item.value);maybe:=view.maybe(item,true)!;maybe.value+=2_i64;print(item.value);print(view.maybe(item,false)==nil);item.value=11_i64;print(view.change(item,3_i64).value);checked:=view.checked(item,true)!;checked.value=17_i64;print(item.value);returned:=view.checked(item,false) or {err=>print(err.message());item};print(returned.value)`)
	runImplementationEntry(t, entry, "7\n8\n10\ntrue\n14\n17\nstop\n17\n")
}

func TestForeignInterfaceSharedNominalValuesFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/13_32_dyn_shared_nominal_values/main.able", "7\n8\n10\ntrue\n14\n17\nstop\n17\ntrue\ntrue\n17\n17\n19\n21\n")
}

func TestForeignInterfacePublishedAmbiguitySharedFixture(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	t.Setenv("ABLE_SOURCE_ROOT_ONLY", "1")
	runImplementationEntry(t, "../../../../fixtures/exec/13_33_dyn_published_proof_ambiguity/main.able", "7\n9\nambiguous\ntyped ambiguous\n7\n")
}
