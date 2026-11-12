import able.prog.Chan;
import able.prog.KernelFailure;
import java.util.concurrent.atomic.AtomicReference;

public final class RendezvousChannelCheck {
    private static void buffered() throws Exception {
        Chan channel = Chan.create(3);
        var seen = new java.util.concurrent.atomic.AtomicIntegerArray(2_048);
        AtomicReference<Throwable> failure = new AtomicReference<>();
        Thread[] readers = new Thread[8], writers = new Thread[8];
        for (int i = 0; i < readers.length; i++) {
            readers[i] = Thread.startVirtualThread(() -> {
                try {
                    for (int n = 0; n < 256; n++) {
                        int value = (Integer)receive(channel);
                        if (seen.incrementAndGet(value) != 1) throw new AssertionError("duplicate buffered value");
                    }
                } catch (Throwable error) { failure.compareAndSet(null, error); }
            });
        }
        for (int i = 0; i < writers.length; i++) {
            final int start = i * 256;
            writers[i] = Thread.startVirtualThread(() -> {
                try { for (int n = 0; n < 256; n++) channel.send(start + n); }
                catch (Throwable error) { failure.compareAndSet(null, error); }
            });
        }
        for (Thread writer : writers) join(writer);
        channel.close();
        for (Thread reader : readers) join(reader);
        for (int i = 0; i < seen.length(); i++)
            if (seen.get(i) != 1) throw new AssertionError("lost buffered value");
        if (failure.get() != null) throw new AssertionError("buffered worker failure", failure.get());

        Chan closed = Chan.create(1);
        Thread[] blocked = new Thread[8];
        for (int i = 0; i < blocked.length; i++) {
            blocked[i] = Thread.startVirtualThread(() -> {
                try { if (closed.receive() != null) throw new AssertionError("closed buffered value"); }
                catch (Throwable error) { failure.compareAndSet(null, error); }
            });
        }
        for (Thread worker : blocked) parked(worker);
        closed.close();
        for (Thread worker : blocked) join(worker);
        if (failure.get() != null) throw new AssertionError("buffered close failure", failure.get());
    }
    private static void parked(Thread worker) throws Exception {
        long deadline = System.nanoTime() + 2_000_000_000L;
        while (worker.getState() != Thread.State.WAITING) {
            if (!worker.isAlive() || System.nanoTime() >= deadline)
                throw new AssertionError("worker did not park: " + worker.getState());
            Thread.sleep(1);
        }
    }
    private static void join(Thread worker) throws Exception {
        worker.join(2_000);
        if (worker.isAlive()) throw new AssertionError("worker did not finish");
    }
    private static Object receive(Chan channel) {
        Object value = channel.receive();
        if (!(value instanceof Chan.Received received)) throw new AssertionError("unexpected close");
        return received.value;
    }
    public static void main(String[] args) throws Exception {
        AtomicReference<Throwable> failure = new AtomicReference<>();
        Chan left = Chan.create(0), right = Chan.create(0);
        Object[] values = {null, Boolean.FALSE, new Object(), new KernelFailure("Test", "payload")};
        Thread stream = Thread.startVirtualThread(() -> {
            try {
                for (int i = 0; i < 10_000; i++) {
                    left.send(values[i % values.length]);
                    right.send(values[(i + 1) % values.length]);
                }
            } catch (Throwable error) { failure.set(error); }
        });
        for (int i = 0; i < 10_000; i++) {
            if (receive(left) != values[i % values.length]
                    || receive(right) != values[(i + 1) % values.length])
                throw new AssertionError("payload identity or reused waiter changed");
        }
        join(stream);

        Chan cancelledSend = Chan.create(0), afterSend = Chan.create(0);
        Thread sender = Thread.startVirtualThread(() -> {
            try {
                try { cancelledSend.send("cancelled"); throw new AssertionError("send succeeded"); }
                catch (KernelFailure expected) {
                    if (!Thread.interrupted()) throw new AssertionError("interruption was cleared");
                }
                afterSend.send("after send cancellation");
            } catch (Throwable error) { failure.set(error); }
        });
        parked(sender); sender.interrupt();
        if (!receive(afterSend).equals("after send cancellation")) throw new AssertionError("send reuse");
        join(sender);
        if (cancelledSend.tryReceive() != null) throw new AssertionError("cancelled sender stayed queued");

        Chan cancelledReceive = Chan.create(0), afterReceive = Chan.create(0);
        Thread receiver = Thread.startVirtualThread(() -> {
            try {
                try { cancelledReceive.receive(); throw new AssertionError("receive succeeded"); }
                catch (KernelFailure expected) {
                    if (!Thread.interrupted()) throw new AssertionError("interruption was cleared");
                }
                if (!receive(afterReceive).equals("after receive cancellation")) throw new AssertionError("receive reuse");
            } catch (Throwable error) { failure.set(error); }
        });
        parked(receiver); receiver.interrupt(); afterReceive.send("after receive cancellation"); join(receiver);
        if (cancelledReceive.trySend("stale")) throw new AssertionError("cancelled receiver stayed queued");

        Chan closedReceive = Chan.create(0), afterClose = Chan.create(0);
        Thread closing = Thread.startVirtualThread(() -> {
            try {
                if (closedReceive.receive() != null) throw new AssertionError("closed receive payload");
                if (receive(afterClose) != values[2]) throw new AssertionError("reuse after close");
            } catch (Throwable error) { failure.set(error); }
        });
        parked(closing); closedReceive.close(); afterClose.send(values[2]); join(closing);

        Chan closedSend = Chan.create(0);
        Thread rejected = Thread.startVirtualThread(() -> {
            try {
                try { closedSend.send(values[2]); throw new AssertionError("closed send succeeded"); }
                catch (KernelFailure expected) { }
            } catch (Throwable error) { failure.set(error); }
        });
        parked(rejected); closedSend.close(); join(rejected);
        if (closedSend.receive() != null) throw new AssertionError("closed sender delivered");
        if (failure.get() != null) throw new AssertionError("worker failure", failure.get());
        buffered();
        System.out.println("rendezvous reuse, cancellation and close passed");
    }
}
