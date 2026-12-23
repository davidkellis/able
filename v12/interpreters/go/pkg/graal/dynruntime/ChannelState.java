package able.prog;

// Senders and receivers work on separate cache lines. The superclass chain
// fixes the field order: the JVM lays out inherited fields first.
final class ChannelState {
    private ChannelState() {}
    abstract static class Shared {
        final int capacity;
        final ChannelBuffer buffer;
        /** Set once, with both `lock` and the sender lock held. */
        volatile boolean closed;
        /** Parked receivers (senders) plus registered await arms; written with `lock` held. */
        volatile int receiversWaiting, sendersWaiting;

        Shared(int capacity, ChannelBuffer buffer) {
            this.capacity = capacity;
            this.buffer = buffer;
        }
    }
    abstract static class Pad0 extends Shared {
        long p00, p01, p02, p03, p04, p05, p06, p07, p08, p09, p10, p11, p12, p13, p14, p15;
        Pad0(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
    }
    abstract static class Senders extends Pad0 {
        volatile int senderLock;
        int tail;            // the next slot to fill
        int sendWaits = 2;   // see BufferedChannel.settle
        long takenSeen;      // a past value of `taken`
        volatile long sent;  // values ever sent
        Senders(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
    }
    abstract static class Pad1 extends Senders {
        long q00, q01, q02, q03, q04, q05, q06, q07, q08, q09, q10, q11, q12, q13, q14, q15;
        Pad1(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
    }
    abstract static class Receivers extends Pad1 {
        volatile int receiverLock;
        int head;             // the next slot to empty
        int receiveWaits = 2;
        long sentSeen;        // a past value of `sent`
        volatile long taken;  // values ever received
        Receivers(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
    }
    abstract static class Pad2 extends Receivers {
        long r00, r01, r02, r03, r04, r05, r06, r07, r08, r09, r10, r11, r12, r13, r14, r15;
        Pad2(int capacity, ChannelBuffer buffer) { super(capacity, buffer); }
    }
}
