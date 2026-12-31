package able.prog;

// Senders and receivers work on separate cache lines. The superclass chain
// fixes the field order: the JVM lays out inherited fields first. It also fills
// alignment gaps among them with fields of a subclass, so the padding is made of
// small fields, which take these gaps: a padding of longs once left a gap in the
// senders' line, the receivers' lock went there, and a channel was three times
// slower. TestBufferedChannelLayout checks the distances.
final class ChannelState {
    private ChannelState() {}
    abstract static class Shared {
        final int capacity;
        final ChannelBuffer buffer;
        /** Set once, with both `lock` and the sender lock held. */
        volatile boolean closed;

        Shared(int capacity, ChannelBuffer buffer) {
            this.capacity = capacity;
            this.buffer = buffer;
        }
    }
    abstract static class Pad0 extends Shared {
        int p00, p01, p02, p03, p04, p05, p06, p07, p08, p09, p10, p11, p12, p13, p14, p15,
            p16, p17, p18, p19, p20, p21, p22, p23, p24, p25, p26, p27, p28, p29, p30, p31;
        byte p32, p33, p34;
        Pad0(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
    }
    abstract static class Senders extends Pad0 {
        volatile int senderLock;
        int tail;            // the next slot to fill
        /** A waiting receiver or await arm asks for a wake-up; written with `lock` and this side's lock held. */
        boolean receiverWanted;
        long takenSeen;      // a past value of `taken`
        int sendThin;        // see BufferedChannel.thin
        volatile long sent;  // values ever sent
        Senders(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
    }
    abstract static class Pad1 extends Senders {
        int q00, q01, q02, q03, q04, q05, q06, q07, q08, q09, q10, q11, q12, q13, q14, q15,
            q16, q17, q18, q19, q20, q21, q22, q23, q24, q25, q26, q27, q28, q29, q30, q31;
        byte q32, q33, q34;
        Pad1(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
    }
    abstract static class Receivers extends Pad1 {
        volatile int receiverLock;
        int head;             // the next slot to empty
        boolean senderWanted;
        long sentSeen;        // a past value of `sent`
        int receiveThin;
        volatile long taken;  // values ever received
        Receivers(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
    }
    abstract static class Pad2 extends Receivers {
        int r00, r01, r02, r03, r04, r05, r06, r07, r08, r09, r10, r11, r12, r13, r14, r15,
            r16, r17, r18, r19, r20, r21, r22, r23, r24, r25, r26, r27, r28, r29, r30, r31;
        byte r32, r33, r34;
        Pad2(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
    }
}
