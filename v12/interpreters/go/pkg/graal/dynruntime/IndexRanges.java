package able.prog;

/** Native bracket storage, offered only by an intrinsic signed-i64 Array view. */
public final class IndexRanges {
    public final long[] data;
    public final int length;
    private static final boolean disabled = Boolean.getBoolean("able.index.ranges.disabled");

    public IndexRanges(long[] data, int length) { this.data=data; this.length=length; }

    // At most 2^30 updates, each of magnitude <=2^32, move any cell by
    // at most 2^62. Stores stay immediate; no alias/freshness assumption is used.
    public static IndexRanges probe(FieldValue receiver, long start, long bound) {
        if (disabled || start<0 || bound>(1L<<30) || bound<=start || receiver==null) return null;
        FieldValue.ValueView view=receiver.operations();
        if (view==null || view.observes()) return null;
        IndexRanges result=view.longArray(receiver);
        if (result==null || result.data==null || result.length<0 || result.length>16
                || result.length>result.data.length) return null;
        for (int i=0;i<result.length;i++) {
            long value=result.data[i];
            if (value<-(1L<<62) || value>(1L<<62)-1) return null;
        }
        return result;
    }
}
