package able.prog;

import java.math.BigInteger;
import java.util.ArrayList;
import java.util.Random;

/** Independent mathematical oracle for the limb implementation, including cold failures. */
public final class WideIntegerOracle {
    private static final BigInteger TWO128 = BigInteger.ONE.shiftLeft(128);
    private static final BigInteger MASK = TWO128.subtract(BigInteger.ONE);
    private static int checks;
    private static BigInteger integer(WideInteger v, boolean unsigned) {
        byte[] bytes = new byte[16];
        for (int i = 0; i < 8; i++) {
            bytes[7-i] = (byte)(v.high >>> (i*8));
            bytes[15-i] = (byte)(v.low >>> (i*8));
        }
        return unsigned ? new BigInteger(1, bytes) : new BigInteger(bytes);
    }
    private static boolean fits(BigInteger value, boolean unsigned) {
        return unsigned ? value.signum() >= 0 && value.compareTo(TWO128) < 0
            : value.compareTo(BigInteger.ONE.shiftLeft(127).negate()) >= 0 && value.compareTo(BigInteger.ONE.shiftLeft(127)) < 0;
    }
    private static void equal(String operation, WideInteger got, BigInteger want, boolean unsigned) {
        checks++;
        if (!integer(got, unsigned).equals(want)) throw new AssertionError(operation+": "+integer(got,unsigned)+" != "+want);
    }
    private static BigInteger wrapped(BigInteger value, boolean unsigned) {
        BigInteger bits = value.and(MASK);
        return !unsigned && bits.testBit(127) ? bits.subtract(TWO128) : bits;
    }
    private static void arithmetic(WideInteger a, WideInteger b, boolean unsigned) {
        BigInteger x = integer(a,unsigned), y = integer(b,unsigned);
        checks++;
        if (Integer.signum(WideInteger.compare(a,b,unsigned)) != Integer.signum(x.compareTo(y))) throw new AssertionError("comparison");
        for (int op=0; op<3; op++) {
            BigInteger result = op==0 ? x.add(y) : op==1 ? x.subtract(y) : x.multiply(y);
            WideInteger exact = null;
            try { exact = op==0 ? WideInteger.add(a,b,unsigned) : op==1 ? WideInteger.subtract(a,b,unsigned) : WideInteger.multiply(a,b,unsigned); }
            catch (ArithmeticException overflow) { if (fits(result,unsigned)) throw new AssertionError("false overflow "+op+" "+x+" "+y,overflow); }
            if (exact != null) {
                if (!fits(result,unsigned)) throw new AssertionError("missed overflow "+op+" "+x+" "+y);
                equal("exact",exact,result,unsigned);
            } else if (fits(result,unsigned)) throw new AssertionError("missing result");
            WideInteger checked = WideInteger.checked(a,b,unsigned,op);
            checks++;
            if ((checked!=null) != fits(result,unsigned)) throw new AssertionError("checked overflow");
            if (checked!=null) equal("checked",checked,result,unsigned);
            equal("wrapping",WideInteger.wrapping(a,b,op),wrapped(result,unsigned),unsigned);
            BigInteger min = unsigned ? BigInteger.ZERO : BigInteger.ONE.shiftLeft(127).negate();
            BigInteger max = unsigned ? MASK : BigInteger.ONE.shiftLeft(127).subtract(BigInteger.ONE);
            equal("saturating",WideInteger.saturating(a,b,unsigned,op),result.max(min).min(max),unsigned);
        }
        equal("and",WideInteger.and(a,b),wrapped(x.and(y),unsigned),unsigned);
        equal("or",WideInteger.or(a,b),wrapped(x.or(y),unsigned),unsigned);
        equal("xor",WideInteger.xor(a,b),wrapped(x.xor(y),unsigned),unsigned);
        equal("not",WideInteger.not(a),wrapped(x.not(),unsigned),unsigned);
        try {
            WideInteger got = WideInteger.negate(a,unsigned);
            if (!fits(x.negate(),unsigned)) throw new AssertionError("negation missed overflow");
            equal("negate",got,x.negate(),unsigned);
        } catch (ArithmeticException overflow) {
            checks++;
            if (fits(x.negate(),unsigned)) throw new AssertionError("negation false overflow");
        }
        if (y.signum()==0) {
            try { WideDivision.divide(a,b,unsigned); throw new AssertionError("zero divisor accepted"); }
            catch (KernelFailure failure) { if (!failure.type.equals("DivisionByZeroError")) throw failure; }
            try { WideDivision.quotient(a,b,unsigned); throw new AssertionError("quotient zero divisor accepted"); }
            catch (KernelFailure failure) { if (!failure.type.equals("DivisionByZeroError")) throw failure; }
            try { WideDivision.remainder(a,b,unsigned); throw new AssertionError("remainder zero divisor accepted"); }
            catch (KernelFailure failure) { if (!failure.type.equals("DivisionByZeroError")) throw failure; }
        } else {
            BigInteger[] pair = x.divideAndRemainder(y);
            if (pair[1].signum()<0) {pair[0]=pair[0].subtract(BigInteger.valueOf(y.signum()));pair[1]=pair[1].add(y.abs());}
            boolean representable = fits(pair[0],unsigned) && fits(pair[1],unsigned);
            try {
                WideDivision got = WideDivision.divide(a,b,unsigned);
                if (!representable) throw new AssertionError("division missed overflow");
                equal("quotient",got.quotient,pair[0],unsigned);
                equal("remainder",got.remainder,pair[1],unsigned);
            } catch (ArithmeticException overflow) { if (representable) throw new AssertionError("division false overflow",overflow); }
            try {
                WideInteger got = WideDivision.quotient(a,b,unsigned);
                if (!representable) throw new AssertionError("quotient missed overflow");
                equal("quotient-only",got,pair[0],unsigned);
            } catch (ArithmeticException overflow) { if (representable) throw new AssertionError("quotient false overflow",overflow); }
            // A Euclidean remainder always fits, even when the quotient does not.
            equal("remainder-only",WideDivision.remainder(a,b,unsigned),pair[1],unsigned);

        }
    }
    private static void scalar(WideInteger value, boolean unsigned) {
        BigInteger x = integer(value,unsigned);
        checks+=2;
        if (Double.doubleToRawLongBits(WideInteger.toDouble(value,unsigned)) != Double.doubleToRawLongBits(x.doubleValue())) throw new AssertionError("double round "+x);
        if (Float.floatToRawIntBits(WideInteger.toFloat(value,unsigned)) != Float.floatToRawIntBits(x.floatValue())) throw new AssertionError("float round "+x);
        for (int count : new int[]{-1,0,1,31,63,64,65,126,127,128}) {
            if (count<0 || count>=128) {
                try {WideInteger.shiftLeft(value,count,unsigned);throw new AssertionError("bad left shift count");}
                catch(KernelFailure error) {if (!error.type.equals("ShiftOutOfRangeError")) throw error;}
                try {WideInteger.shiftRight(value,count,unsigned);throw new AssertionError("bad right shift count");}
                catch(KernelFailure error) {if (!error.type.equals("ShiftOutOfRangeError")) throw error;}
                continue;
            }
            equal("right shift",WideInteger.shiftRight(value,count,unsigned),x.shiftRight(count),unsigned);
            BigInteger want = x.shiftLeft(count);
            try {
                WideInteger got = WideInteger.shiftLeft(value,count,unsigned);
                if (!fits(want,unsigned)) throw new AssertionError("left shift missed overflow");
                equal("left shift",got,want,unsigned);
            } catch(ArithmeticException overflow) {if (fits(want,unsigned)) throw new AssertionError("left shift false overflow");}
        }
    }
    private static BigInteger truncateDouble(double value) {
        long bits=Double.doubleToRawLongBits(value);
        int exponent=(int)((bits>>>52)&2047);
        long mantissa=bits&((1L<<52)-1);
        if (exponent!=0) mantissa|=1L<<52;
        BigInteger integer=BigInteger.valueOf(mantissa).shiftLeft((exponent==0?-1022:exponent-1023)-52);
        return bits<0?integer.negate():integer;
    }
    public static void main(String[] args) {
        Random random=new Random(0x128ab1e);
        for (boolean unsigned : new boolean[]{false,true})
            for (int a=0;a<=32;a++) for (int b=1;b<=32;b++)
                equal("small quotient",WideDivision.quotient(new WideInteger(0,a),new WideInteger(0,b),unsigned),BigInteger.valueOf(a/b),unsigned);

        ArrayList<WideInteger> values=new ArrayList<>();
        for(long high:new long[]{0,1,-1,Long.MIN_VALUE,Long.MAX_VALUE})
            for(long low:new long[]{0,1,-1,Long.MIN_VALUE,Long.MAX_VALUE}) values.add(new WideInteger(high,low));
        for(int precision:new int[]{24,53}) for(int shift:new int[]{1,10,63,64,65,74}) {
            BigInteger half=BigInteger.ONE.shiftLeft(precision+shift).add(BigInteger.ONE.shiftLeft(shift-1));
            for(int delta=-1;delta<=1;delta++) {
                BigInteger n=half.add(BigInteger.valueOf(delta));
                if(n.bitLength()<=128) {
                    WideInteger v=new WideInteger(n.shiftRight(64).longValue(),n.longValue());
                    values.add(v);values.add(WideInteger.negateBits(v));
                }
            }
        }
        for(boolean unsigned:new boolean[]{false,true}) {
            // Exercise the signed-limb-sized positive domain independently of
            // the full-width boundary and random cases below.
            Random compact=new Random(0x128c04L);
            for(int i=0;i<2000;i++) {
                long a=compact.nextLong()>>>1,b=compact.nextLong()>>>1;
                arithmetic(new WideInteger(0,a),new WideInteger(0,b),unsigned);
                arithmetic(new WideInteger(0,b),new WideInteger(0,(i%127)+1),unsigned);
            }
            for(WideInteger a:values) scalar(a,unsigned);
            for(int i=0;i<values.size();i++) for(int j=0;j<values.size();j++) arithmetic(values.get(i),values.get(j),unsigned);
            for(int i=0;i<1000;i++) {
                WideInteger a=new WideInteger(random.nextLong(),random.nextLong()),b=new WideInteger(random.nextLong(),random.nextLong());
                scalar(a,unsigned);arithmetic(a,b,unsigned);
            }
            for(int i=0;i<2000;i++) {
                double value=Double.longBitsToDouble(random.nextLong());
                BigInteger expected=Double.isFinite(value)?truncateDouble(value):null;
                boolean representable=expected!=null && fits(expected,unsigned);
                try {
                    WideInteger got=WideInteger.fromFloat(value,unsigned);
                    if(!representable) throw new AssertionError("float cast missed overflow");
                    equal("float truncation",got,expected,unsigned);
                } catch(ArithmeticException overflow) {if(representable)throw new AssertionError("float cast false overflow");}
            }
        }
        System.out.println("wide oracle passed "+checks);
    }
}
