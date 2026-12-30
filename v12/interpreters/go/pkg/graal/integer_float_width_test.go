package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestIntegerFloatWidthPreservesAllBits(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "integer_float_width.able", `
fn wide(value:i64)->f64 {value as f64}
fn single(value:i64)->f32 {value as f32}
fn small(value:i32)->f64 {value as f64}
fn unsigned(value:u16)->f64 {value as f64}
fn unsigned32(value:u32)->f64 {value as f64}
fn prefix(value:i64)->f64 {2.0_f64+(value as f64)}
fn prefix_single(value:i64)->f32 {2.0_f32+(value as f32)}
fn main(){}`)
	dir := t.TempDir()
	source := filepath.Join(dir, "IntegerFloatWidth.java")
	if err := os.WriteFile(source, []byte(integerFloatWidthJava), 0o600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	if out, err := exec.Command(filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", dir, source).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, out)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "IntegerFloatWidth").CombinedOutput(); err != nil || string(out) != "integer float widths passed\n" {
		t.Fatalf("integer float widths: %v\n%s", err, out)
	}
}

const integerFloatWidthJava = `
import java.lang.reflect.*;
public class IntegerFloatWidth {
  static Method wide,single,small,unsigned,unsigned32,prefix,prefixSingle;
  static void check(long value) throws Exception {
    double actual=(double)wide.invoke(null,value);
    float narrow=(float)single.invoke(null,value);
    if(Double.doubleToRawLongBits(actual)!=Double.doubleToRawLongBits((double)value)
       ||Float.floatToRawIntBits(narrow)!=Float.floatToRawIntBits((float)value))
      throw new AssertionError("wide "+value);
    if((double)small.invoke(null,(long)(int)value)!=(double)(int)value)
      throw new AssertionError("small "+value);
    if((double)unsigned.invoke(null,value&65535L)!=(double)(value&65535L)
       ||(double)unsigned32.invoke(null,value&0xffffffffL)!=(double)(value&0xffffffffL))
      throw new AssertionError("unsigned "+value);
    double prefixed=(double)prefix.invoke(null,value);
    float prefixedSingle=(float)prefixSingle.invoke(null,value);
    if(Double.doubleToRawLongBits(prefixed)!=Double.doubleToRawLongBits(2.0+(double)value)
       ||Float.floatToRawIntBits(prefixedSingle)!=Float.floatToRawIntBits(2.0f+(float)value))
      throw new AssertionError("prefix "+value);
  }
  public static void main(String[] args) throws Exception {
    Class<?> p=Class.forName("able.prog.Program");
    wide=p.getMethod("wide",long.class);single=p.getMethod("single",long.class);
    small=p.getMethod("small",long.class);unsigned=p.getMethod("unsigned",long.class);
    unsigned32=p.getMethod("unsigned32",long.class);prefix=p.getMethod("prefix",long.class);
    prefixSingle=p.getMethod("prefix_single",long.class);
    for(long v:new long[]{Long.MIN_VALUE,Long.MAX_VALUE,-2147483649L,-2147483648L,
        -2147483647L,-1L,0L,1L,2147483646L,2147483647L,2147483648L,
        (1L<<53)-1,1L<<53,(1L<<53)+1,-(1L<<53)-1}) check(v);
    java.util.Random random=new java.util.Random(12032L);
    for(int i=0;i<4096;i++) check(random.nextLong());
    System.out.println("integer float widths passed");
  }
}`
