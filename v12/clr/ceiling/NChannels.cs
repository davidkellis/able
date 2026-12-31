// Channels and tasks for the .NET shape: the algorithm of dynruntime/BufferedChannel, but a value keeps its
// type in the ring, and a task that has to wait gives its thread back (runtime async methods).
using System;
using System.Collections.Generic;
using System.Diagnostics;
using System.Runtime.CompilerServices;
using System.Threading;
using System.Threading.Tasks;

namespace N {
    [InlineArray(16)] struct Pad { long p; }
    abstract class ChanShared<T> {
        protected int capacity; protected T[] ring;
        protected volatile bool closed;
        protected volatile int receiversWaiting, sendersWaiting;
    }
    abstract class ChanPad0<T> : ChanShared<T> { Pad p; }
    abstract class ChanSend<T> : ChanPad0<T> { protected int senderLock, tail, sendWaits = 2; protected long takenSeen, sent; }
    abstract class ChanPad1<T> : ChanSend<T> { Pad p; }
    abstract class ChanReceive<T> : ChanPad1<T> { protected int receiverLock, head, receiveWaits = 2; protected long sentSeen, taken; }
    abstract class ChanPad2<T> : ChanReceive<T> { Pad p; }

    /** What receive found. */
    enum Got { value, empty, end }

    sealed class Chan<T> : ChanPad2<T> {
        sealed class Waiter {
            public TaskCompletionSource wake;
            public bool queued, woken;
        }
        readonly object gate = new();
        readonly LinkedList<Waiter> senders = new(), receivers = new();
        public Chan(int cap) { capacity = cap; ring = new T[Math.Min(cap, 16)]; }

        static void acquire(ref int side) { if (Interlocked.CompareExchange(ref side, 1, 0) != 0) contended(ref side); }
        static void contended(ref int side) {
            for (int spins = 1; ; spins++) {
                if (Volatile.Read(ref side) == 0 && Interlocked.CompareExchange(ref side, 1, 0) == 0) return;
                if ((spins & 255) != 0) Thread.SpinWait(1); else if (spins < 4096) Thread.Yield(); else Thread.Sleep(0);
            }
        }
        static void release(ref int side) => Volatile.Write(ref side, 0);

        /** Appends a value unless the channel is full. */
        public bool offer(T value) {
            acquire(ref senderLock);
            if (closed) { release(ref senderLock); throw new Raised("send on closed channel"); }
            long count = sent;
            if (count - takenSeen >= ring.Length) {
                takenSeen = Volatile.Read(ref taken);
                if (count - takenSeen >= ring.Length && !grow(count)) { release(ref senderLock); return false; }
            }
            int slot = tail;
            var r = ring;
            r[slot] = value;
            tail = ++slot == r.Length ? 0 : slot;
            Volatile.Write(ref sent, count + 1);
            release(ref senderLock);
            Interlocked.MemoryBarrier();
            if (receiversWaiting != 0) wakeOne(receivers);
            return true;
        }
        bool grow(long count) {
            int length = ring.Length;
            if (length == capacity) return false;
            acquire(ref receiverLock);
            int size = (int)(count - taken);
            var r = new T[(int)Math.Min(capacity, 2L * length)];
            for (int i = 0, h = head; i < size; i++) { r[i] = ring[h]; if (++h == length) h = 0; }
            ring = r; head = 0; tail = size;
            release(ref receiverLock);
            return true;
        }
        bool take(out T value) {
            acquire(ref receiverLock);
            long count = taken;
            if (count == sentSeen && count == (sentSeen = Volatile.Read(ref sent))) { release(ref receiverLock); value = default; return false; }
            int slot = head;
            var r = ring;
            value = r[slot];
            if (RuntimeHelpers.IsReferenceOrContainsReferences<T>()) r[slot] = default;
            head = ++slot == r.Length ? 0 : slot;
            Volatile.Write(ref taken, count + 1);
            release(ref receiverLock);
            Interlocked.MemoryBarrier();
            if (sendersWaiting != 0) wakeOne(senders);
            return true;
        }
        public Got poll(out T value) {
            if (take(out value)) return Got.value;
            if (!closed) return Got.empty;
            return take(out value) ? Got.value : Got.end;
        }
        bool readable() { long c = Volatile.Read(ref taken); return Volatile.Read(ref sent) - c > 0 || closed; }
        bool writable() { long c = Volatile.Read(ref sent); return c - Volatile.Read(ref taken) < capacity || closed; }

        public async Task sendWaiting(T value) {
            for (int tries = 0; tries < 8 && settle(true); tries++) if (offer(value)) return;
            var self = new Waiter();
            try {
                while (true) {
                    enqueue(senders, self);
                    if (offer(value)) return;
                    await self.wake.Task;
                }
            } finally { leave(senders, self); }
        }
        /** The next value, or nothing once closed and drained. */
        public async Task<Opt<T>> receiveWaiting() {
            Got g;
            for (int tries = 0; tries < 8 && settle(false); tries++)
                if ((g = poll(out T v)) != Got.empty) return g == Got.end ? default : new Opt<T>(v);
            var self = new Waiter();
            try {
                while (true) {
                    enqueue(receivers, self);
                    if ((g = poll(out T v)) != Got.empty) return g == Got.end ? default : new Opt<T>(v);
                    await self.wake.Task;
                }
            } finally { leave(receivers, self); }
        }
        bool settle(bool sending) {
            int waits = sending ? sendWaits : receiveWaits;
            long ticks = Stopwatch.Frequency / 2_000_000;
            for (int i = 0; i < waits; i++, ticks <<= 1) {
                long start = Stopwatch.GetTimestamp();
                do Thread.SpinWait(1); while (Stopwatch.GetTimestamp() - start < ticks);
                if (sending ? writable() : readable()) { adapt(sending, Math.Min(waits + 1, 4)); return true; }
            }
            adapt(sending, Math.Max(waits - 1, 1));
            return false;
        }
        void adapt(bool sending, int waits) {
            if (sending) { if (sendWaits != waits) sendWaits = waits; } else if (receiveWaits != waits) receiveWaits = waits;
        }
        void enqueue(LinkedList<Waiter> q, Waiter self) {
            lock (gate) {
                if (self.queued) return;
                self.queued = true;
                self.wake = new TaskCompletionSource(TaskCreationOptions.RunContinuationsAsynchronously);
                if (self.woken) q.AddFirst(self); else q.AddLast(self);
                count();
            }
            Interlocked.MemoryBarrier();
        }
        void leave(LinkedList<Waiter> q, Waiter self) {
            lock (gate) {
                if (self.queued) { q.Remove(self); self.queued = false; count(); }
                if (q.Count > 0 && (q == senders ? writable() : readable())) wake(q);
            }
        }
        void wake(LinkedList<Waiter> q) {
            if (q.Count == 0) return;
            var next = q.First.Value;
            q.RemoveFirst();
            next.queued = false; next.woken = true;
            count();
            next.wake.TrySetResult();
        }
        void wakeOne(LinkedList<Waiter> q) { lock (gate) wake(q); }
        void count() { receiversWaiting = receivers.Count; sendersWaiting = senders.Count; }
        public void close() {
            lock (gate) {
                acquire(ref senderLock);
                if (closed) { release(ref senderLock); throw new Raised("close of closed channel"); }
                closed = true;
                release(ref senderLock);
                while (senders.Count > 0) wake(senders);
                while (receivers.Count > 0) wake(receivers);
            }
        }
    }

    static class ChannelRollup {
        static readonly Str e = Str.of("e"), r = Str.of("r"), t = Str.of("t"), a = Str.of("a"), i = Str.of("i");
        static bool selected(Str w) {
            long size = w.len_bytes();
            return size >= 6 && size <= 10 && w.contains(e) && (w.contains(r) || w.contains(t));
        }
        static long score(Str w) {
            long bonus = w.contains(a) ? 13 : w.contains(i) ? 7 : 3;
            return checked(w.len_bytes() * 11 + bonus);
        }
        static async Task<long> send(Array<Str> words, Chan<Str> source) {
            for (int index = 0, fuel = 1024; index < words.len(); index = checked(index + 1)) {
                var w = words.get(index);
                if (!w.ok) Fail.unwrap();
                if (!source.offer(w.value)) await source.sendWaiting(w.value);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            source.close();
            return 0;
        }
        static async Task<long> filter(Chan<Str> source, Chan<long> scores) {
            int fuel = 1024;
            while (true) {
                var g = source.poll(out Str word);
                if (g == Got.empty) { var o = await source.receiveWaiting(); g = o.ok ? Got.value : Got.end; word = o.value; }
                if (g == Got.end) break;
                if (selected(word)) { long s = score(word); if (!scores.offer(s)) await scores.sendWaiting(s); }
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            scores.close();
            return 0;
        }
        static async Task<bool> run(string[] args) {
            var words = FileLines.all(args[0], int.Parse(args[1]));
            Chan<Str> source = new(16384);
            Chan<long> scores = new(16384);
            Poll.on = true;
            _ = Task.Run(() => send(words, source));
            _ = Task.Run(() => filter(source, scores));
            int count = 0, fuel = 1024;
            long total = 0;
            while (true) {
                var g = scores.poll(out long v);
                if (g == Got.empty) { var o = await scores.receiveWaiting(); g = o.ok ? Got.value : Got.end; v = o.value; }
                if (g == Got.end) break;
                count = checked(count + 1); total = checked(total + v);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            Out.line($"{words.len()}:{count}:{total}");
            return true;
        }
        public static void main(string[] a) => Task.Run(() => run(a)).GetAwaiter().GetResult();
    }

    static class FuturePipeline {
        static long block_score(long job) {
            long offset = checked(job * 64), index = 0, total = 0;
            int fuel = 1024;
            while (index < 64) {
                long v = checked(offset + index);
                total = checked(total + v * (v % 17 + 3));
                index = checked(index + 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            return total;
        }
        static async Task<long> produce(Chan<long> jobs, long count) {
            long index = 0;
            int fuel = 1024;
            while (index < count) {
                if (!jobs.offer(index)) await jobs.sendWaiting(index);
                index = checked(index + 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            jobs.close();
            return index;
        }
        static async Task<long> work(Chan<long> jobs, Chan<long> results) {
            long processed = 0;
            int fuel = 1024;
            while (true) {
                var g = jobs.poll(out long job);
                if (g == Got.empty) { var o = await jobs.receiveWaiting(); g = o.ok ? Got.value : Got.end; job = o.value; }
                if (g == Got.end) { if (!results.offer(-1)) await results.sendWaiting(-1); break; }
                long s = block_score(job);
                if (!results.offer(s)) await results.sendWaiting(s);
                processed = checked(processed + 1);
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            return processed;
        }
        static async Task<bool> run(string[] a) {
            long count = int.Parse(a[0]);
            Chan<long> jobs = new(8192), results = new(8196), ready = new(1);
            Poll.on = true;
            var cancel = new CancellationTokenSource();
            var producer = Task.Run(() => produce(jobs, count));
            var workers = new Task<long>[4];
            for (int k = 0; k < 4; k++) workers[k] = Task.Run(() => work(jobs, results));
            var cancelled = Task.Run(async () => { ready.offer(1); while (!cancel.IsCancellationRequested) await Task.Yield(); return 0L; });
            var canceller = Task.Run(async () => { if (ready.poll(out _) == Got.empty) await ready.receiveWaiting(); cancel.Cancel(); return 0L; });
            long completed = 0, finished = 0, total = 0;
            int fuel = 1024;
            while (finished < 4) {
                var g = results.poll(out long v);
                if (g == Got.empty) { var o = await results.receiveWaiting(); g = o.ok ? Got.value : Got.end; v = o.value; }
                if (g == Got.end) break;
                if (v == -1) finished = checked(finished + 1);
                else { completed = checked(completed + 1); total = checked(total + v); }
                if (Poll.on && --fuel <= 0) { Poll.now(); fuel = 1024; }
            }
            long produced = await producer, sum = 0;
            foreach (var w in workers) sum = checked(sum + await w);
            await canceller;
            Out.line($"{count}:{completed}:{total}:{produced}:{sum}:{(cancel.IsCancellationRequested ? 1 : 0)}");
            return true;
        }
        public static void main(string[] a) => Task.Run(() => run(a)).GetAwaiter().GetResult();
    }
}
