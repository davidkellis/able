package graal

import (
	"encoding/json"
	"testing"
)

func TestPrimitiveUnionPayloadsAcrossErasedModuleTransport(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	body, _ := json.Marshal(`import collisions.contracts.{Choice,Box}
fn echo(h:i64)->i64{value:Choice:=__able_channel_receive(h);__able_channel_send(h,value);0_i64}
fn take(h:i64)->i64{box:Box:=__able_channel_receive(h);value:Choice:=box.value;__able_channel_send(h,value);0_i64}
fn produce(h:i64,which:i64)->i64{selected:=void;read:=fn(){selected};if which==0_i64{selected=157_i64}else{if which==1_i64{selected=1.5_f32}else{if which==2_i64{selected=2.5_f64}}};__able_channel_send(h,read());0_i64}`)
	entry := writeReexportPackage(t, map[string]string{
		"contracts.able": `package contracts
union Choice=void|nil|i64|u64|f32|f64|String|bool
struct Box {value:Choice}
fn label(value:Choice)->String {value match{case void=>"unit",case nil=>"nil",case n:i64=>` + "`i64 ${n}`" + `,case n:u64=>` + "`u64 ${n}`" + `,case n:f32=>if n==1.5_f32{"f32"}else{"bad"},case n:f64=>if n==2.5_f64{"f64"}else{"bad"},case s:String=>s,case b:bool=>if b{"true"}else{"false"}}}`,
		"main.able": `import collisions.contracts.{Choice,Box,label}
fn main(){p:=dyn.def_package("transport.payloads")!;p.def(` + string(body) + `)!;dynimport transport.payloads.{echo,take,produce};h:=__able_channel_new(1)
 a:Choice:=143_i64;__able_channel_send(h,a);echo(h);aa:Choice:=__able_channel_receive(h);print(label(aa))
 b:Choice:=18446744073709551615_u64;__able_channel_send(h,b);echo(h);bb:Choice:=__able_channel_receive(h);print(label(bb))
 c:Choice:=1.5_f32;__able_channel_send(h,c);echo(h);cc:Choice:=__able_channel_receive(h);print(label(cc))
 d:Choice:=2.5_f64;__able_channel_send(h,d);echo(h);dd:Choice:=__able_channel_receive(h);print(label(dd))
 e:Choice:="text";__able_channel_send(h,e);echo(h);ee:Choice:=__able_channel_receive(h);print(label(ee))
 f:Choice:=false;__able_channel_send(h,f);echo(h);ff:Choice:=__able_channel_receive(h);print(label(ff))
 g:Choice:=nil;__able_channel_send(h,g);echo(h);gg:Choice:=__able_channel_receive(h);print(label(gg))
 i:Choice:=void;__able_channel_send(h,i);echo(h);ii:Choice:=__able_channel_receive(h);print(label(ii))
 __able_channel_send(h,Box{value:149_i64});take(h);last:Choice:=__able_channel_receive(h);print(label(last))
 produce(h,0_i64);jj:Choice:=__able_channel_receive(h);print(label(jj))
 produce(h,1_i64);kk:Choice:=__able_channel_receive(h);print(label(kk))
 produce(h,2_i64);ll:Choice:=__able_channel_receive(h);print(label(ll))
 produce(h,3_i64);mm:Choice:=__able_channel_receive(h);print(label(mm));__able_channel_close(h)}`,
	})
	runImplementationEntry(t, entry, "i64 143\nu64 18446744073709551615\nf32\nf64\ntext\nfalse\nnil\nunit\ni64 149\ni64 157\nf32\nf64\nunit\n")
}
