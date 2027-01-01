package graal

import "testing"

func TestRawSyncSharedFixture(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/12_10_raw_kernel_values/main.able", "1\n2\ntrue\ntrue\n9\n7\n18446744073709551615\ntrue\ntrue\nready\nidle\ntrue\nlocked\nunlock of unlocked mutex\nclose of nil channel\n0\ncancelled\n")
}

func TestRawSyncPayloadsAndAliases(t *testing.T) {
	source := `struct Box {value:i32}
fn relay(handle:i64) {__able_channel_send(handle,__able_channel_receive(handle))}
fn main() {
 h:=__able_channel_new(2)
 print(__able_channel_try_receive(h)==nil)
 print(__able_channel_try_send(h,7_i8))
 __able_channel_receive(h) match {case n:i8=>print(n),case _=>print("wrong width")}
 __able_channel_send(h,18446744073709551615_u64)
 relay(h)
 print(__able_channel_receive(h))
 original:=Box {value:3}
 __able_channel_send(h,original)
 __able_channel_receive(h) match {case Box {value}=>print(value),case _=>print("wrong box")}
 __able_channel_send(h,original)
 __able_channel_receive(h) match {case box:Box=>{box.value=9},case _=>{}}
 print(original.value)
 __able_channel_send(h,nil)
 print(__able_channel_receive(h)==nil)
 __able_channel_close(h)
 print(__able_channel_is_closed(h));print(__able_channel_receive(h)==nil)
 m:=__able_mutex_new();__able_mutex_lock(m);__able_mutex_unlock(m)
 print("mutex")
}`
	want := "true\ntrue\n7\n18446744073709551615\n3\n9\ntrue\ntrue\ntrue\nmutex\n"
	if got := runJar(t, graalJava(t), compileJar(t, "raw_payloads.able", source)); got != want {
		t.Fatalf("payloads: %q", got)
	}
}

func TestRawSyncExistingNestedSpawnAndBackgroundExit(t *testing.T) {
	runImplementationEntry(t, "../../../../fixtures/exec/12_09_nested_spawn_native_context/main.able", "42\n")
	runImplementationEntry(t, "../../../../fixtures/exec/15_04_background_work_flush/main.able", "main done\n")
}

func TestRawSyncAmbientErrors(t *testing.T) {
	source := `fn main() {
 do {__able_channel_close(0)} rescue {case error=>{print(error.message());error.value match {case _:ChannelNil=>print("nil"),case _=>print("wrong")}}}
 h:=__able_channel_new(0);__able_channel_close(h)
 do {__able_channel_close(h)} rescue {case error=>error.value match {case _:ChannelClosed=>print("closed"),case _=>print("wrong")}}
 do {__able_channel_send(h,1)} rescue {case error=>error.value match {case _:ChannelSendOnClosed=>print("send"),case _=>print("wrong")}}
 m:=__able_mutex_new()
 do {__able_mutex_unlock(m)} rescue {case error=>error.value match {case _:MutexUnlocked=>print("unlock"),case _=>print("wrong")}}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "raw_errors.able", source)); got != "close of nil channel\nnil\nclosed\nsend\nunlock\n" {
		t.Fatalf("errors: %q", got)
	}
}

func TestRawSyncImportAliasesAndSourceShadowing(t *testing.T) {
	source := `import able.kernel.{__able_channel_new::make_raw,__able_channel_send::send_raw,__able_channel_receive::read_raw}
fn __able_channel_new(capacity:i64)->String {"source"}
fn main() {
 print(__able_channel_new(1))
 h:=make_raw(1);send_raw(h,"kernel");print(read_raw(h))
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "source\nkernel\n" {
		t.Fatalf("lookup: %q", got)
	}
}

func TestRawSyncRetainsCapturedFormatting(t *testing.T) {
	source := `import able.core.interfaces.{Display}
interface Label for Self {fn to_string(self:Self)->String}
impl Label for i64 {fn to_string(self:Self)->String {` + "`tag ${self}`" + `}}
struct Item {value:i64}
impl Display for Item {fn to_string(self:Self)->String {` + "`item ${self.value}`" + `}}
fn main() {
 h:=__able_channel_new(1)
 item:Display:=Item {value:7_i64}
 __able_channel_send(h,item)
 print(__able_channel_receive(h))
 __able_channel_send(h,11_i64)
 print(__able_channel_receive(h))
 scalar:Label:=7_i64
 __able_channel_send(h,scalar)
 print(__able_channel_receive(h))
}`
	if got := runJar(t, graalJava(t), hashKernelJar(t, source)); got != "item 7\n11\ntag 7\n" {
		t.Fatalf("captured formatting: %q", got)
	}
}

func TestRawSyncMixedBufferGrowthAndWrap(t *testing.T) {
	source := `struct Packet {value:i64}
fn fill(h:i64,start:i64,count:i64)->void {
 i:=0_i64
 while i < count {
  n:=start+i
  if n%3_i64==0_i64 {__able_channel_send(h,n)}
  elsif n%3_i64==1_i64 {__able_channel_send(h,"abc")}
  else {__able_channel_send(h,Packet {value:n})}
  i+=1_i64
 }
}
fn take(h:i64,count:i64)->i64 {
 sum:=0_i64;i:=0_i64
 while i < count {
  sum+=__able_channel_receive(h) match {case n:i64=>n,case _:String=>3_i64,case Packet {value}=>value,case _=>-1000_i64}
  i+=1_i64
 }
 sum
}
fn main() {
 h:=__able_channel_new(64);fill(h,0_i64,60_i64)
 total:=take(h,40_i64);fill(h,60_i64,30_i64)
 print(total+take(h,50_i64));__able_channel_close(h);print(__able_channel_receive(h)==nil)
}`
	if got := runJar(t, graalJava(t), compileJar(t, "raw_mixed_growth.able", source)); got != "2760\ntrue\n" {
		t.Fatalf("mixed FIFO: %q", got)
	}
}

func TestRawSyncPrimitiveBitPatterns(t *testing.T) {
	source := `extern java fn nan32()->f32 {return Float.intBitsToFloat(0x7fc00001);}
extern java fn nan64()->f64 {return Double.longBitsToDouble(0x7ff8000000000001L);}
extern java fn bits32(value:f32)->i64 {return Integer.toUnsignedLong(Float.floatToRawIntBits(value));}
extern java fn bits64(value:f64)->i64 {return Double.doubleToRawLongBits(value);}
fn main() {
 h:=__able_channel_new(1)
 __able_channel_send(h,nan32());v:f32:=__able_channel_receive(h);print(bits32(v))
 __able_channel_send(h,-0.0_f32);z:f32:=__able_channel_receive(h);print(bits32(z))
 d:=__able_channel_new(1)
 __able_channel_send(d,nan64());w:f64:=__able_channel_receive(d);print(bits64(w))
 __able_channel_send(d,-0.0_f64);q:f64:=__able_channel_receive(d);print(bits64(q))
 b:=__able_channel_new(1)
 __able_channel_send(b,false);print(__able_channel_receive(b))
 __able_channel_send(b,true);print(__able_channel_receive(b))
}`
	if got := runJar(t, graalJava(t), compileJar(t, "raw_primitive_bits.able", source)); got != "2143289345\n2147483648\n9221120237041090561\n-9223372036854775808\nfalse\ntrue\n" {
		t.Fatalf("primitive bits: %q", got)
	}
}

func TestRawSyncConcurrentHandlePublication(t *testing.T) {
	source := `fn allocate(start:i64)->i64 {
 sum:=0_i64;i:=0_i64
 while i < 600_i64 {
  h:=__able_channel_new(1)
  __able_channel_send(h,start + i)
  __able_channel_receive(h) match {case value:i64 if value == start + i => {},case _=>{raise DivisionByZeroError {}}}
  m:=__able_mutex_new();__able_mutex_lock(m);__able_mutex_unlock(m)
  sum+=h;i+=1_i64
 }
 sum
}
fn main() {
 a:=spawn {allocate(0_i64)};b:=spawn {allocate(1000_i64)}
 c:=spawn {allocate(2000_i64)};d:=spawn {allocate(3000_i64)}
 av:=a.value()!!;bv:=b.value()!!;cv:=c.value()!!;dv:=d.value()!!
 print(av + bv + cv + dv)
 do {__able_channel_close(9223372036854775807_i64)} rescue {case _=>print("invalid")}
}`
	if got := runJar(t, graalJava(t), compileJar(t, "raw_handle_publication.able", source)); got != "2881200\ninvalid\n" {
		t.Fatalf("publication: %q", got)
	}
}
