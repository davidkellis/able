package graal

import "testing"

// Checked +, - and * of every fixed width, at the edges of its range, against
// exact arithmetic.
func TestCheckedArithmeticAtTheEdges(t *testing.T) {
	source := `prelude java {
import java.math.BigInteger;
final class EdgeChecks {
 static BigInteger exact(long value,boolean unsigned) {
  BigInteger exact=BigInteger.valueOf(value);
  return unsigned&&value<0?exact.add(BigInteger.ONE.shiftLeft(64)):exact;
 }
 static long run() {
  long checked=0;
  for (int bits : new int[]{8,16,32,64}) for (boolean unsigned : new boolean[]{false,true}) {
   BigInteger low=unsigned?BigInteger.ZERO:BigInteger.ONE.shiftLeft(bits-1).negate();
   BigInteger high=BigInteger.ONE.shiftLeft(unsigned?bits:bits-1).subtract(BigInteger.ONE);
   var values=new java.util.TreeSet<BigInteger>();
   for (int step=0;step<4;step++) {
    BigInteger by=BigInteger.valueOf(step);
    values.add(low.add(by)); values.add(high.subtract(by)); values.add(by);
    values.add(high.shiftRight(1).add(by)); values.add(high.sqrt().add(by)); values.add(high.sqrt().subtract(by));
    if (!unsigned) { values.add(by.negate()); values.add(high.sqrt().negate().subtract(by)); }
   }
   for (BigInteger a : values) for (BigInteger b : values) for (int op=0;op<3;op++) {
    BigInteger want=op==0?a.add(b):op==1?a.subtract(b):a.multiply(b);
    boolean fits=want.compareTo(low)>=0&&want.compareTo(high)<=0;
    Long got=Numerics.checked(a.longValue(),b.longValue(),bits,unsigned,op);
    if (fits!=(got!=null)||fits&&!exact(got,unsigned).equals(want))
     throw new AssertionError(a+" "+"+-*".charAt(op)+" "+b+" in "+(unsigned?"u":"i")+bits+": "+got);
    checked++;
   }
  }
  return checked;
 }
}}
extern java fn checks()->i64 {return EdgeChecks.run();}
fn main(){print(checks() > 5000)}`
	if got := runJar(t, graalJava(t), compileJar(t, "narrow_edges.able", source)); got != "true\n" {
		t.Fatalf("edges: %q", got)
	}
}
