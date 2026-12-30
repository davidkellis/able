package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func TestFloatCastBitBoundaries(t *testing.T) {
	openJars(t)
	jar := compileJar(t, "float_cast_bits.able", `
fn convert(value:f64)->i64 { value as i64 }
fn single(value:f32)->i64 { value as i64 }
fn prefix(n:i64,value:f64)->i64 { n + (value as i64) }
fn single_prefix(n:i64,value:f32)->i64 { n + (value as i64) }
fn guarded_convert(value:f64)->i64 {
 i:i64:=0;sum:i64:=0
 while i < 1_i64 {sum=sum+((value+0.0_f64) as i64);i=i+1}
 sum
}
fn guarded_single(value:f32)->i64 {
 i:i64:=0;sum:i64:=0
 while i < 1_i64 {sum=sum+((value+0.0_f32) as i64);i=i+1}
 sum
}
fn guarded_prefix(n:i64,value:f64)->i64 {
 i:i64:=0;sum:=n
 while i < 1_i64 {sum=sum+((value+0.0_f64) as i64);i=i+1}
 sum
}
fn guarded_single_prefix(n:i64,value:f32)->i64 {
 i:i64:=0;sum:=n
 while i < 1_i64 {sum=sum+((value+0.0_f32) as i64);i=i+1}
 sum
}
fn main() {}`)
	dir := t.TempDir()
	source := filepath.Join(dir, "FloatCastBits.java")
	if err := os.WriteFile(source, []byte(floatCastBitsJava), 0o600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	if output, err := exec.Command(filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", dir, source).CombinedOutput(); err != nil {
		t.Fatalf("javac: %v\n%s", err, output)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	output, err := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+dir, "FloatCastBits").CombinedOutput()
	if err != nil || string(output) != "float cast checks passed\n" {
		t.Fatalf("float boundaries: %v\n%s", err, output)
	}
}

const floatCastBitsJava = `
import java.lang.reflect.*;
public class FloatCastBits {
  static Method wide, single, prefix, prefixSingle;
  static void check(Method method, double value, Object argument, boolean withPrefix) throws Exception {
    boolean valid = !Double.isNaN(value) && value >= -0x1p63 && value < 0x1p63;
    try {
      long result = (long)(withPrefix ? method.invoke(null, 7L, argument) : method.invoke(null, argument));
      long expected = (long)value + (withPrefix ? 7 : 0);
      if (!valid || result != expected) throw new AssertionError(method+" "+value+" -> "+result);
    } catch (InvocationTargetException ex) {
      Throwable raised = ex.getCause();
      Object error = raised.getClass().getField("value").get(raised);
      if (valid || !error.getClass().getName().equals("able.prog.OverflowError")) throw new AssertionError(Double.toString(value), ex);
    }
  }
  static void checkBits(long bits) throws Exception {
    double value = Double.longBitsToDouble(bits);
    check(wide, value, value, false);
    check(prefix, value, value, true);
    float narrowed = (float)value;
    check(single, (double)narrowed, narrowed, false);
    check(prefixSingle, (double)narrowed, narrowed, true);
  }
  public static void main(String[] args) throws Exception {
    Class<?> program = Class.forName("able.prog.Program");
    for (String scope : new String[]{"", "guarded_"}) {
    wide = program.getMethod(scope+"convert", double.class);
    single = program.getMethod(scope+"single", float.class);
    prefix = program.getMethod(scope+"prefix", long.class, double.class);
    prefixSingle = program.getMethod(scope+"single_prefix", long.class, float.class);
    long[] boundaries = {0L,1L,0x000fffffffffffffL,0x0010000000000000L,
      0x3fefffffffffffffL,0x3ff0000000000000L,0x43dfffffffffffffL,
      0x43e0000000000000L,0x43e0000000000001L,0x7fefffffffffffffL,
      0x7ff0000000000000L,0x7ff0000000000001L,0x7ff8000000000000L,0x7fffffffffffffffL};
    for (long bits : boundaries) { checkBits(bits); checkBits(bits | Long.MIN_VALUE); }
    java.util.Random random = new java.util.Random(12063L);
    for (int i=0; i<4096; i++) checkBits(random.nextLong());
    int[] singleBoundaries = {0,1,0x007fffff,0x00800000,0x3f7fffff,0x3f800000,
      0x5effffff,0x5f000000,0x5f000001,0x7f7fffff,0x7f800000,0x7f800001,0x7fc00000};
    for (int bits : singleBoundaries) {
      for (int sign : new int[]{0,Integer.MIN_VALUE}) {
        float value = Float.intBitsToFloat(bits | sign);
        check(single,(double)value,value,false);
        check(prefixSingle,(double)value,value,true);
      }
    }
    for (int i=0; i<4096; i++) {
      float value = Float.intBitsToFloat(random.nextInt());
      check(single,(double)value,value,false);
      check(prefixSingle,(double)value,value,true);
    }
    }
    System.out.println("float cast checks passed");
  }
}`

func TestFloatCastKeepsCompoundOperands(t *testing.T) {
	source := `fn main(){
 wide:f64:=10.0
 wide += ((3.0_f64+0.9_f64) as i64) as f64
 print(wide)
 wide += ((-0.5_f64-0.4_f64) as i64) as f64
 print(wide)
 single:f32:=10.0_f32
 single += ((-1.0_f32-0.2_f32) as i64) as f32
 print(single)
 values:Array f64:=[10.0,20.0]
 values[0] += ((7.0_f64+0.9_f64) as i64) as f64
 print(values[0])
}`
	if got := runJar(t, graalJava(t), compileJar(t, "cast_compound_operands.able", source)); got != "13.0\n13.0\n9.0\n17.0\n" {
		t.Fatalf("cast compound operands: %q", got)
	}
}
