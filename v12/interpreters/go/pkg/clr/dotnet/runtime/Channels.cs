using System;
using System.Collections.Generic;
using System.Runtime.CompilerServices;
using System.Threading;
using System.Threading.Tasks;
using able.net;

namespace able.prog {
    /** How long a task looks for what it waits for before it pauses (Spinning.java). */
    sealed class Spinning {
        const int Least = 32, Most = 512;
        /**
         * How often a task lets those that wait for a thread run before it
         * goes to sleep: when it is back, what it waits for has mostly come.
         * To sleep and to be woken takes the channel's gate four times.
         */
        internal const int Turns = 8;
        int now = 64, waits;
        internal int budget => !Scheduler.parallel ? 0 : (++waits & 31) == 0 ? Most : now;
        internal void succeeded() { if (now < Most) now <<= 1; }
        internal void failed() { if (now > Least) now >>= 1; }
        /** Whether to give up, because a task waits for a thread. */
        internal static bool crowded(int spent) => spent >= 16 && (spent & 15) == 0 && Scheduler.crowded;
    }

    /**
     * What a channel holds and a receiver gets, in two words: a number is the
     * mark and itself, anything else is the object and 1, and nothing is two
     * zeros. So no number becomes an object on its way.
     */
    [Effect("none")]
    public struct Heard {
        static readonly object Number = new();
        public object value;
        public long bits;
        internal Heard(object value) { this.value = value; bits = 1; }
        internal Heard(long number) { value = Number; bits = number; }
        internal bool none => value == null && bits == 0;
        internal object inside => value == Number ? bits : value;
        public static object objectOf(Heard h) => h.inside;
        public static long numberOf(Heard h) => h.value == Number ? h.bits : (long)h.value;
        /** Stores a value in a place that often held one of its kind: the collector is told of new objects only. */
        internal static void store(ref Heard place, Heard v) {
            if (place.value == v.value) place.bits = v.bits; else place = v;
        }
        internal static Heard take(ref Heard place) {
            var v = place;
            if (v.value != Number) place = default; // a number keeps nothing alive
            return v;
        }
    }

    [InlineArray(16)] struct Pad { long p; }
    // Senders and receivers work on separate cache lines.
    abstract class ChannelShared {
        protected int capacity;
        protected Heard[] ring;
        protected internal volatile bool closed; // set once, with the gate and the senders' lock held
        Pad p;
    }
    abstract class ChannelSenders : ChannelShared {
        protected int senderLock, tail;
        protected bool receiverWanted; // a waiting receiver asks for a wake-up; written with both locks of that side held
        protected long takenSeen, sent;
        Pad p;
    }
    abstract class ChannelReceivers : ChannelSenders {
        protected int receiverLock, head;
        protected bool senderWanted;
        protected long sentSeen, taken;
        Pad p;
    }

    /**
     * A channel with room: a ring filled under one lock and emptied under
     * another. BufferedChannel.java explains the order of values, when a task
     * that waits is woken, and why no wake-up is lost.
     */
    sealed class BufferedChannel : ChannelReceivers {
        sealed class Waiter {
            public readonly Fiber fiber = Fiber.current;
            public volatile bool queued; // written with the gate held
            public bool woken;           // taken out of the queue and not yet done
        }
        sealed class Waiters {
            public readonly LinkedList<Waiter> queue = new();
            public bool waking; // a woken task is on its way
            public bool wanted => !waking && queue.Count > 0;
        }
        readonly object gate;
        readonly Waiters senders = new(), receivers = new();
        readonly Spinning sendSpinning = new(), receiveSpinning = new();
        readonly int look;
        ChannelAwait arms;

        internal BufferedChannel(int capacity, object gate) {
            this.capacity = capacity;
            this.gate = gate;
            ring = new Heard[Math.Min(capacity, 16)];
            look = Math.Clamp(capacity / 4, 1, 128);
        }

        static void acquire(ref int side) { if (Interlocked.CompareExchange(ref side, 1, 0) != 0) contended(ref side); }
        static void contended(ref int side) {
            for (int tries = 1, wait = 1; ; tries++) {
                Thread.SpinWait(wait);
                if (wait < 64) wait <<= 1;
                if (Volatile.Read(ref side) == 0 && Interlocked.CompareExchange(ref side, 1, 0) == 0) return;
                if (tries >= 256) Thread.Sleep(0); else if (tries >= 16) Thread.Yield();
            }
        }
        static void release(ref int side) => Volatile.Write(ref side, 0);

        /** Appends a value unless the channel is full. */
        internal bool offer(Heard value) {
            acquire(ref senderLock);
            if (closed) { release(ref senderLock); throw Chan.sendOnClosed(); }
            long count = sent;
            if (count - takenSeen >= ring.Length) {
                takenSeen = Volatile.Read(ref taken);
                if (count - takenSeen >= ring.Length && !grow(count)) { release(ref senderLock); return false; }
            }
            var r = ring;
            int slot = tail;
            Heard.store(ref r[slot], value);
            tail = ++slot == r.Length ? 0 : slot;
            Volatile.Write(ref sent, count + 1);
            bool waiting = receiverWanted;
            release(ref senderLock);
            if (waiting) wakeOne(receivers);
            return true;
        }
        bool grow(long count) {
            int length = ring.Length;
            if (length == capacity) return false;
            acquire(ref receiverLock);
            int size = (int)(count - taken);
            var r = new Heard[(int)Math.Min(capacity, 2L * length)];
            for (int i = 0, h = head; i < size; i++) { r[i] = ring[h]; if (++h == length) h = 0; }
            ring = r; head = 0; tail = size;
            release(ref receiverLock);
            return true;
        }
        bool take(out Heard value) {
            acquire(ref receiverLock);
            long count = taken;
            if (count == sentSeen && count == (sentSeen = Volatile.Read(ref sent))) { release(ref receiverLock); value = default; return false; }
            var r = ring;
            int slot = head;
            value = Heard.take(ref r[slot]);
            head = ++slot == r.Length ? 0 : slot;
            Volatile.Write(ref taken, count + 1);
            bool waiting = senderWanted;
            release(ref receiverLock);
            if (waiting) wakeOne(senders);
            return true;
        }
        /** Gives the next value, or none when the channel is closed and drained; false when there is nothing yet. */
        internal bool poll(out Heard value) {
            if (take(out value)) return true;
            if (!closed) return false;
            take(out value); // one sent just before the close
            return true;
        }
        internal bool readable { get { long c = Volatile.Read(ref taken); return Volatile.Read(ref sent) - c > 0 || closed; } }
        internal bool writable { get { long c = Volatile.Read(ref sent); return c - Volatile.Read(ref taken) < capacity || closed; } }

        internal async Task sendWaiting(Heard value) {
            for (int tries = 0; tries < 8 && settle(true); tries++) if (offer(value)) return;
            for (int turn = 0; turn < Spinning.Turns && Scheduler.crowded; turn++) { await Fiber.yield(); if (offer(value)) return; }
            var self = new Waiter();
            try {
                while (true) {
                    enqueue(senders, self);
                    if (offer(value)) return;
                    await pause(self, "channel send interrupted");
                    if (!self.queued && offer(value)) return;
                }
            } finally { leave(senders, self); }
        }
        internal async Task<Heard> receiveWaiting() {
            Heard value;
            for (int tries = 0; tries < 8 && settle(false); tries++) if (poll(out value)) return value;
            for (int turn = 0; turn < Spinning.Turns && Scheduler.crowded; turn++) { await Fiber.yield(); if (poll(out value)) return value; }
            var self = new Waiter();
            try {
                while (true) {
                    enqueue(receivers, self);
                    if (poll(out value)) return value;
                    await pause(self, "channel receive interrupted");
                    if (!self.queued && poll(out value)) return value;
                }
            } finally { leave(receivers, self); }
        }
        static Fiber.Parking pause(Waiter self, string interruption) {
            if (self.fiber.interrupted) throw Chan.interrupted(interruption);
            return Fiber.park(); // returns at once if it was woken since
        }
        bool settle(bool sending) {
            var spinning = sending ? sendSpinning : receiveSpinning;
            int budget = Math.Max(spinning.budget, look);
            for (int spent = look; spent <= budget; spent += look) {
                if (Spinning.crowded(spent)) return false;
                Thread.SpinWait(look);
                if (sending ? writable : readable) { spinning.succeeded(); return true; }
            }
            spinning.failed();
            return false;
        }

        void enqueue(Waiters side, Waiter self) {
            lock (gate) {
                if (self.queued) return;
                self.queued = true;
                // One that was woken but found nothing left keeps its turn.
                if (self.woken) { self.woken = side.waking = false; side.queue.AddFirst(self); } else side.queue.AddLast(self);
                ask();
            }
        }
        void leave(Waiters side, Waiter self) {
            Waiter next = null;
            lock (gate) {
                if (self.queued) { side.queue.Remove(self); self.queued = false; } else if (self.woken) side.waking = false;
                ask();
                if (side.wanted && (side == senders ? writable : readable)) next = first(side);
            }
            next?.fiber.unpark();
        }
        Waiter first(Waiters side) {
            var next = side.queue.First.Value;
            side.queue.RemoveFirst();
            next.woken = side.waking = true;
            next.queued = false;
            ask();
            return next;
        }
        void wakeOne(Waiters side) {
            Waiter next = null;
            lock (gate) {
                if (side.wanted) next = first(side);
                arms?.signal();
            }
            next?.fiber.unpark();
        }
        void ask() {
            bool any = arms != null && arms.size > 0;
            bool receiver = any || receivers.wanted, sender = any || senders.wanted;
            if (receiverWanted != receiver) { acquire(ref senderLock); receiverWanted = receiver; release(ref senderLock); }
            if (senderWanted != sender) { acquire(ref receiverLock); senderWanted = sender; release(ref receiverLock); }
        }
        /** The await arms changed; the gate is held. */
        internal void armsChanged(ChannelAwait now) { arms = now; ask(); }

        internal void close() {
            Waiter sender = null, receiver = null;
            lock (gate) {
                acquire(ref senderLock);
                bool was = closed;
                closed = true;
                release(ref senderLock);
                if (was) throw Chan.closedTwice();
                // Each woken task finds the channel ready and wakes the next.
                if (senders.wanted) sender = first(senders);
                if (receivers.wanted) receiver = first(receivers);
                arms?.signal();
            }
            sender?.fiber.unpark();
            receiver?.fiber.unpark();
        }
    }

    /** An Able channel: one with room, or the meeting of a sender and a receiver here. */
    [Effect("keeps 1 calls waits")]
    public sealed class Chan {
        [Effect("none")]
        public sealed class Received { public readonly object value; internal Received(object value) { this.value = value; } }

        sealed class Peer { public readonly Fiber fiber = Fiber.current; public object value; public volatile bool met; }

        internal readonly int capacity;
        internal readonly object gate = new();
        readonly BufferedChannel buffered; // null without room
        readonly LinkedList<Peer> senders = new(), receivers = new();
        readonly Spinning spinning = new();
        volatile bool closed_;
        ChannelAwait awaiting; // guarded by the gate

        Chan(long capacity) {
            if (capacity < 0 || capacity > Limits.most)
                throw new KernelFailure(Str.of("ChannelError"), Str.of(capacity < 0 ? "channel capacity is out of range" : Limits.arrayMessage(capacity)));
            this.capacity = (int)capacity;
            if (capacity > 0) buffered = new((int)capacity, gate);
        }
        public static Chan create(long capacity) => new(capacity);
        public static Chan createLong(long capacity) => new(capacity);

        internal static KernelFailure sendOnClosed() => new(Str.of("ChannelSendOnClosed"), Str.of("send on closed channel"));
        internal static KernelFailure closedTwice() => new(Str.of("ChannelClosed"), Str.of("close of closed channel"));
        internal static KernelFailure interrupted(string what) => new(Str.of("FutureError"), Str.of(what));

        // The halves that need no pause come first in the program (pkg/clr/pauses.go).
        public bool send_now(object value) => buffered != null ? buffered.offer(new(value)) : meet_now(value);
        public bool send_now(long value) => buffered != null ? buffered.offer(new(value)) : meet_now(value);
        bool meet_now(object value) {
            Peer met;
            lock (gate) {
                checkOpen();
                met = meetReceiver(value);
                if (met == null) return awaiting != null && awaiting.send(value);
                awaiting?.signal();
            }
            met.fiber.unpark();
            return true;
        }
        public Task send(object value) => buffered != null ? buffered.sendWaiting(new(value)) : sendMeeting(value);
        public Task send(long value) => buffered != null ? buffered.sendWaiting(new(value)) : sendMeeting(value);
        public bool receive_now(out object received) {
            if (buffered != null) {
                bool done = buffered.poll(out var value);
                received = Chan.received(value);
                return done;
            }
            lock (gate) {
                if (closed_) { received = null; return true; }
                received = poll();
                return received != null;
            }
        }
        public async Task<object> receive() {
            if (buffered == null) return await receiveMeeting();
            return received(await buffered.receiveWaiting());
        }
        // The same for a program that only looks at what came (pkg/clr/heard.go).
        public bool hear_now(out Heard heard) {
            if (buffered != null) return buffered.poll(out heard);
            bool done = receive_now(out object received);
            heard = Chan.heard(received);
            return done;
        }
        public async Task<Heard> hear() => buffered != null ? await buffered.receiveWaiting() : heard(await receiveMeeting());
        static Heard heard(object received) => received == null ? default : new(((Received)received).value);

        public bool trySend(object value) {
            if (buffered != null) return buffered.offer(new(value));
            lock (gate) return trySendLocked(value);
        }
        bool trySendLocked(object value) {
            checkOpen();
            if (meetReceiver(value) is Peer met) { met.fiber.unpark(); awaiting?.signal(); return true; }
            return awaiting != null && awaiting.send(value);
        }
        static object received(Heard value) => value.none ? null : new Received(value.inside);
        public object tryReceive() {
            if (buffered != null) { buffered.poll(out var value); return received(value); }
            lock (gate) return poll();
        }
        object orRetry() {
            return buffered.poll(out var value) ? received(value) : Futures.AWAIT_RETRY;
        }
        public object tryAwaitReceive() {
            if (buffered != null) return orRetry();
            lock (gate) return poll() ?? (closed_ ? null : Futures.AWAIT_RETRY);
        }
        public void close() {
            if (buffered != null) { buffered.close(); return; }
            lock (gate) {
                if (closed_) throw closedTwice();
                closed_ = true;
                foreach (var p in senders) p.fiber.unpark();
                foreach (var p in receivers) p.fiber.unpark();
                awaiting?.signal();
            }
        }
        public bool isClosed() => buffered != null ? buffered.closed : closed_;

        internal bool receiveReady => buffered != null ? buffered.readable : senders.Count > 0 || closed_;
        internal bool sendReady => buffered != null ? buffered.writable : closed_ || receivers.Count > 0;
        public bool awaitRecvReady() { lock (gate) return receiveReady; }
        public bool awaitSendReady() { lock (gate) return sendReady; }
        internal void armsChanged() => buffered?.armsChanged(awaiting);

        public java.lang.Runnable registerAwait(object owner, bool sending, object value, java.lang.Runnable waker) {
            lock (gate) return (awaiting ??= new ChannelAwait(this)).register(owner, sending, value, waker);
        }
        public bool awaitRecvReady(object owner) {
            if (buffered != null) return buffered.readable;
            lock (gate) return receiveReady || awaiting != null && awaiting.ready(owner, false);
        }
        public bool awaitSendReady(object owner) {
            if (buffered != null) return !buffered.closed ? buffered.writable : throw sendOnClosed();
            lock (gate) {
                checkOpen();
                return sendReady || awaiting != null && awaiting.ready(owner, true);
            }
        }
        public object commitAwaitReceive(object owner) {
            if (buffered != null) {
                object result = orRetry();
                retire(owner, false);
                return result;
            }
            lock (gate) {
                object result = awaiting?.completed(owner, false) ?? poll() ?? (closed_ ? null : Futures.AWAIT_RETRY);
                awaiting?.retire(owner, false);
                return result;
            }
        }
        public bool commitAwaitSend(object owner, object value) {
            if (buffered != null) {
                bool sent = buffered.offer(new(value));
                retire(owner, true);
                return sent;
            }
            lock (gate) {
                if (awaiting?.completed(owner, true) != null) return true;
                bool sent = trySendLocked(value);
                awaiting?.retire(owner, true);
                return sent;
            }
        }
        void retire(object owner, bool sending) {
            var arms = Volatile.Read(ref awaiting);
            if (arms == null || arms.size == 0) return;
            lock (gate) awaiting.retire(owner, sending);
        }

        Peer meetReceiver(object value) {
            if (receivers.First is not { } node) return null;
            receivers.RemoveFirst();
            node.Value.value = value;
            node.Value.met = true;
            return node.Value;
        }
        /** What a waiting sender or arm gives; the gate is held. */
        Received poll() {
            if (closed_) return null;
            if (senders.First is { } node) {
                senders.RemoveFirst();
                object value = node.Value.value;
                node.Value.met = true;
                node.Value.fiber.unpark();
                awaiting?.signal();
                return new Received(value);
            }
            return awaiting?.receive();
        }
        void checkOpen() { if (closed_) throw sendOnClosed(); }

        async Task sendMeeting(object value) {
            Peer self, met = null;
            lock (gate) {
                checkOpen();
                met = meetReceiver(value);
                if (met == null) {
                    if (awaiting != null && awaiting.send(value)) return;
                    self = new Peer { value = value };
                    senders.AddLast(self);
                } else self = null;
                awaiting?.signal();
            }
            if (met != null) { met.fiber.unpark(); return; }
            await meeting(self, senders, "channel send interrupted");
        }
        async Task<object> receiveMeeting() {
            Peer self;
            lock (gate) {
                if (closed_) return null;
                if (poll() is Received ready) return ready;
                self = new Peer();
                receivers.AddLast(self);
                awaiting?.signal();
            }
            return await meeting(self, receivers, "channel receive interrupted") ? new Received(self.value) : null;
        }
        /** Waits until the other side came; false when the channel was closed to a receiver. */
        async Task<bool> meeting(Peer self, LinkedList<Peer> queue, string interruption) {
            int budget = spinning.budget;
            for (int i = 0; i < budget && !self.met && !Spinning.crowded(i); i++) Thread.SpinWait(1);
            if (self.met) spinning.succeeded(); else spinning.failed();
            while (!self.met) {
                bool asked = self.fiber.interrupted;
                if (closed_ || asked) lock (gate) {
                    if (self.met) return true;
                    queue.Remove(self);
                    awaiting?.signal();
                    if (asked) throw interrupted(interruption);
                    if (queue == senders) checkOpen();
                    return false;
                }
                await Fiber.park();
            }
            return true;
        }
    }

    /** The arms of an await on a channel, guarded by its gate (ChannelAwait.java). */
    sealed class ChannelAwait(Chan channel) {
        sealed class Token {
            public object owner, value;
            public bool sending, complete, signalled;
            public java.lang.Runnable waker;
            public AwaitProtocol.Choice choice;
            public Fiber fiber;
            // An arbitrary waker of a program runs outside the gate.
            public void fire() {
                if (waker is AwaitProtocol.Choice) { waker.run(); return; }
                Fiber.start(() => { try { waker.run(); } catch (Exception) { } });
            }
        }
        sealed class Taken(Chan channel, ChannelAwait arms, Token token) : java.lang.Runnable {
            public void run() { lock (channel.gate) if (arms.tokens.Remove(token)) arms.changed(); }
        }
        readonly List<Token> tokens = [];
        volatile int count;
        internal int size => count;

        internal java.lang.Runnable register(object owner, bool sending, object value, java.lang.Runnable waker) {
            var choice = AwaitProtocol.choiceOf(waker);
            var token = new Token { owner = owner, sending = sending, value = value, waker = waker, choice = choice, fiber = choice?.owner ?? Fiber.current };
            tokens.Add(token);
            changed(); // before the look at readiness in signal()
            signal();
            return new Taken(channel, this, token);
        }
        void changed() { count = tokens.Count; channel.armsChanged(); }

        Token completedToken(object owner, bool sending) =>
            tokens.Find(t => t.owner == owner && t.fiber == Fiber.current && t.sending == sending && t.complete);
        internal bool ready(object owner, bool sending) => completedToken(owner, sending) != null || channel.capacity == 0 && peer(sending) != null;
        internal Chan.Received completed(object owner, bool sending) {
            var token = completedToken(owner, sending);
            if (token == null) return null;
            tokens.Remove(token);
            count = tokens.Count;
            return new Chan.Received(token.value);
        }
        internal void retire(object owner, bool sending) {
            if (tokens.RemoveAll(t => t.owner == owner && t.fiber == Fiber.current && t.sending == sending && !t.complete) > 0) changed();
        }
        internal bool send(object value) {
            while (peer(true) is Token p) {
                if (!p.choice.claim(p)) continue;
                p.value = value;
                p.complete = true;
                p.fire();
                return true;
            }
            return false;
        }
        internal Chan.Received receive() {
            while (peer(false) is Token p) {
                if (!p.choice.claim(p)) continue;
                p.complete = true;
                p.fire();
                return new Chan.Received(p.value);
            }
            return null;
        }
        Token peer(bool sending) =>
            tokens.Find(t => !t.complete && t.sending != sending && t.choice != null && t.fiber != Fiber.current && t.choice.available(t));
        internal void signal() {
            foreach (var t in tokens) {
                if (t.signalled) continue;
                bool ready = t.complete || (t.sending ? channel.sendReady : channel.receiveReady);
                if (!ready && channel.capacity == 0)
                    ready = tokens.Exists(o => o.fiber != t.fiber && o.sending != t.sending && !o.complete && o.choice != null && o.choice.available(o));
                if (!ready) continue;
                t.signalled = true;
                t.fire();
            }
        }
    }
}
