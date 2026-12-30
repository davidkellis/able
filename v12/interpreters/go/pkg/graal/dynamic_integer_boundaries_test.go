package graal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func runIntegerComparisonControl(t *testing.T, name, body string) {
	t.Helper()
	jar := compileJar(t, name+".able", "fn main(){}")
	root := t.TempDir()
	path := filepath.Join(root, name+".java")
	if err := os.WriteFile(path, []byte("package able.prog;\n"+body), 0600); err != nil {
		t.Fatal(err)
	}
	java := graalJava(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	compile := exec.CommandContext(ctx, filepath.Join(filepath.Dir(java), "javac"), "-cp", jar, "-d", root, path)
	if output, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile comparison control: %v\n%s", err, output)
	}
	run := exec.CommandContext(ctx, java, "-cp", jar+string(os.PathListSeparator)+root, "able.prog."+name)
	if output, err := run.CombinedOutput(); err != nil || string(output) != "ok\n" {
		t.Fatalf("comparison control: %v\n%s", err, output)
	}
}

func TestDynamicIntegerComparisonBoundaryMatrix(t *testing.T) {
	openJars(t)
	runIntegerComparisonControl(t, "IntegerComparisonMatrix", `
import java.math.BigInteger;
import java.util.*;
public final class IntegerComparisonMatrix {
 record Sample(FieldValue value,BigInteger integer){}
 static Sample sample(BigInteger n,int bits,boolean unsigned) {
  Object carrier=bits==128?new WideInteger(n.shiftRight(64).longValue(),n.longValue()):Long.valueOf(n.longValue());
  return new Sample(new FieldValue(carrier,(unsigned?"u":"i")+bits,bits==128?9:1,unsigned,n.signum()!=0,null,null),n);
 }
 public static void main(String[] args) {
  List<Sample> samples=new ArrayList<>();
  for(int bits:new int[]{8,16,32,64,128})for(boolean unsigned:new boolean[]{false,true}) {
   BigInteger low=unsigned?BigInteger.ZERO:BigInteger.ONE.shiftLeft(bits-1).negate();
   BigInteger high=BigInteger.ONE.shiftLeft(unsigned?bits:bits-1).subtract(BigInteger.ONE);
   Set<BigInteger> values=new HashSet<>(List.of(low,low.add(BigInteger.ONE),BigInteger.ZERO,BigInteger.ONE,high.subtract(BigInteger.ONE),high));
   if(!unsigned)values.add(BigInteger.ONE.negate());
   for(BigInteger n:values)samples.add(sample(n,bits,unsigned));
  }
  for(int n=0;n<2;n++)samples.add(new Sample(IntegerLiterals.create(0,n,false,null),BigInteger.valueOf(n)));
  for(Sample a:samples)for(Sample b:samples)for(String op:new String[]{"==","!=","<","<=",">",">="}) {
   int order=a.integer().compareTo(b.integer());
   boolean expected=switch(op){case "=="->order==0;case "!="->order!=0;case "<"->order<0;case "<="->order<=0;case ">"->order>0;default->order>=0;};
   if(DynamicComparisons.compare(a.value(),b.value(),op,"i32")!=expected)
    throw new AssertionError(a.integer()+" "+op+" "+b.integer());
  }
  System.out.println("ok");
 }
}`)
}

func TestDynamicIntegerComparisonObservationOrder(t *testing.T) {
	openJars(t)
	runIntegerComparisonControl(t, "IntegerComparisonViews", `
public final class IntegerComparisonViews {
 static final StringBuilder order=new StringBuilder();
 static FieldValue integer(long n){return new FieldValue(n,"i64",1,false,n!=0,null,null);}
 static FieldValue view(String name,FieldValue result) {
  return new FieldValue(new Object(),"task",0,false,true,null,null).withValueView(new FieldValue.ValueView(){
   public FieldValue observe(Object value){order.append(name);return result;}
  });
 }
 public static void main(String[] args) {
  FieldValue left=view("L",integer(-1)),right=view("R",integer(2));
  if(!DynamicComparisons.compare(left,right,"<")||!order.toString().equals("LR"))
   throw new AssertionError("integer views: "+order);
  order.setLength(0);
  FieldValue mixed=view("R",new FieldValue(2.5,"f64",3,false,true,null,null));
  if(!DynamicComparisons.compare(view("L",integer(1)),mixed,"<")||!order.toString().equals("LR"))
   throw new AssertionError("fallback observed a view twice: "+order);
  order.setLength(0);
  final FieldValue pending=view("wrong",integer(3));
  FieldValue nominal=new FieldValue(new Object(),"nominal",0,false,true,null,null).withValueView(new FieldValue.NonObservingView(){
   public boolean observes(){return false;}
   public FieldValue observe(Object value){throw new AssertionError("nominal observed");}
   public int compare(String op,FieldValue receiver,FieldValue rhs){
    if(rhs!=pending)throw new AssertionError("right handle was replaced");order.append("protocol");return 1;
   }
  });
  if(!DynamicComparisons.compare(nominal,pending,"<")||!order.toString().equals("protocol"))
   throw new AssertionError("protocol did not retain its argument: "+order);
  System.out.println("ok");
 }
}`)
}

func TestOpenComparisonEffectsAndFailures(t *testing.T) {
	t.Setenv("ABLEGRAAL", buildAblegraal(t))
	source := `fn left()->i64 {print("left");13_i64}
fn main()->void {
 p:=dyn.def_package("compare.effects") or{e=>raise e}
 p.def("fn right()->Future i64 {print(\"right\");spawn{print(\"body\");17_i64}}") or{e=>raise e}
 dynimport compare.effects.{right}
 print(left() < right())
 p.def("fn right()->String {print(\"wrong type\");\"text\"}") or{e=>raise e}
 do{print(left() < right());print("unexpected")}rescue{case _:Error=>print("incompatible")}
 p.def("fn broken()->i64 {print(\"body\");raise \"fault\"};fn right()->Future i64 {print(\"right\");spawn broken()}") or{e=>raise e}
 do{print(left() < right());print("unexpected")}rescue{case e:Error=>print(e.message())}
}`
	want := "left\nright\nbody\ntrue\nleft\nwrong type\nincompatible\nleft\nright\nbody\nfault\n"
	if got := runJar(t, graalJava(t), compileJar(t, "native_i64_open_comparison.able", source)); got != want {
		t.Fatalf("native/open comparison order: %q, want %q", got, want)
	}
}
