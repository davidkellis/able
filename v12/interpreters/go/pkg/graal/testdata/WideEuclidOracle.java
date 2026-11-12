package able.prog;

import java.math.BigInteger;
import java.util.Random;

public final class WideEuclidOracle {
    private static final BigInteger MIN=BigInteger.ONE.shiftLeft(127).negate();
    private static final BigInteger MAX=BigInteger.ONE.shiftLeft(127).subtract(BigInteger.ONE);
    private static int checks;
    private static BigInteger integer(WideInteger value,boolean unsigned) {
        byte[] bytes=new byte[16];
        for(int i=0;i<8;i++) {
            bytes[7-i]=(byte)(value.high>>>(i*8));
            bytes[15-i]=(byte)(value.low>>>(i*8));
        }
        return unsigned ? new BigInteger(1,bytes) : new BigInteger(bytes);
    }
    private static BigInteger expected(BigInteger x,BigInteger y,boolean unsigned) {
        while(y.signum()!=0) {
            BigInteger quotient=x.divide(y);
            if(!unsigned && (quotient.compareTo(MIN)<0 || quotient.compareTo(MAX)>0)) throw new ArithmeticException();
            BigInteger remainder=x.mod(y.abs());
            x=y;y=remainder;
        }
        return x;
    }
    private static void check(WideInteger a,WideInteger b,boolean unsigned) throws Exception {
        BigInteger want=null;boolean overflow=false;
        try {want=expected(integer(a,unsigned),integer(b,unsigned),unsigned);}
        catch(ArithmeticException failure) {overflow=true;}
        try {
            WideInteger result=unsigned ? Program.euclid_u(a,b) : Program.euclid_s(a,b);
            if(overflow || !integer(result,unsigned).equals(want)) throw new AssertionError("result "+integer(a,unsigned)+" / "+integer(b,unsigned));
            WideInteger y=unsigned ? Program.final_y_u(a,b) : Program.final_y_s(a,b);
            if(integer(y,unsigned).signum()!=0) throw new AssertionError("y writeback");
        } catch(AssertionError failure) {throw failure;}
        catch(RuntimeException failure) {
            if(!overflow) throw new AssertionError("unexpected failure for "+integer(a,unsigned)+" / "+integer(b,unsigned),failure);
            if(failure instanceof ArithmeticException) {
                if(!"integer overflow".equals(failure.getMessage())) throw failure;
                checks++;return;
            }
            Object error=failure.getClass().getField("value").get(failure);
            if(!overflow || !error.getClass().getSimpleName().equals("OverflowError")) throw new AssertionError("unexpected failure",failure);
        }
        checks++;
    }
    public static void main(String[] arguments) throws Exception {
        long[] words={0,1,2,3,7,127,65537,Long.MAX_VALUE,Long.MIN_VALUE,-1};
        for(boolean unsigned:new boolean[]{false,true}) {
            for(long a:words) for(long b:words) {
                check(new WideInteger(unsigned?0:a>>63,a),new WideInteger(unsigned?0:b>>63,b),unsigned);
                check(new WideInteger(a,b),new WideInteger(b,a),unsigned);
            }
            check(new WideInteger(Long.MIN_VALUE,0),new WideInteger(-1,-1),unsigned);
            Random random=new Random(0x12ec1dL);
            for(int i=0;i<1000;i++) {
                check(new WideInteger(0,random.nextLong()>>>1),new WideInteger(0,random.nextLong()>>>1),unsigned);
                check(new WideInteger(random.nextLong(),random.nextLong()),new WideInteger(random.nextLong(),random.nextLong()),unsigned);
            }
        }
        WideInteger a=new WideInteger(0,1071),b=new WideInteger(0,462);
        if(Program.prefix(a,b)!=28 || !integer(Program.captured(a,b),false).equals(BigInteger.valueOf(21)))
            throw new AssertionError("prefix or captured fallback");
        System.out.println("wide Euclidean oracle passed "+checks);
    }
}
