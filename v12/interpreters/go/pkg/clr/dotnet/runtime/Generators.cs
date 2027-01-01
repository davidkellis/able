using System;
using System.Runtime.CompilerServices;
using System.Runtime.ExceptionServices;
using System.Threading.Tasks;
using able.net;

namespace java.lang {
    [Effect("calls waits")]
    public interface AutoCloseable { void close(); }
}

namespace able.prog {
    /**
     * A generator: a body that pauses at each yield. Whoever asks for the next
     * value runs it on his own thread and as his own task; when the body waits
     * for something else, the thread waits with it.
     */
    [Effect("calls waits")]
    public abstract class GeneratorRuntime : java.lang.AutoCloseable {
        enum Phase { New, Running, Yielded, Done }
        Phase phase;
        bool stopping, busy;
        Fiber consumer;
        Action rest;
        Task body;

        public GeneratorRuntime() { }
        public abstract Task execute();
        public virtual bool direct() => false;
        public virtual bool step() => throw new InvalidOperationException("missing generator continuation");

        public static void closeObject(object value) { if (value is java.lang.AutoCloseable c) c.close(); }

        static KernelFailure failure(string text) => new(Str.of("GeneratorError"), Str.of(text));

        public bool advance() {
            if (busy) throw failure("iterator.next re-entered while suspended at yield");
            busy = true;
            try {
                if (phase == Phase.Done) return false;
                consumer = Fiber.current;
                if (!direct()) { drive(); return phase == Phase.Yielded; }
                phase = Phase.Running;
                bool yielded = false;
                try { yielded = step(); } finally { phase = yielded ? Phase.Yielded : Phase.Done; }
                return yielded;
            } finally { busy = false; }
        }
        /** Runs the body up to its next yield or its end. */
        void drive() {
            var self = consumer;
            bool first = phase == Phase.New;
            phase = Phase.Running;
            self.enterHere();
            try {
                if (first) body = execute();
                else {
                    var go = rest;
                    rest = null;
                    go();
                }
                while (phase == Phase.Running && !body.IsCompleted) self.step();
            } finally { self.leaveHere(); }
            if (phase == Phase.Yielded) return;
            phase = Phase.Done;
            if (body.Exception?.InnerException is Exception error and not Stop) ExceptionDispatchInfo.Throw(error);
        }
        public void requireActive() {
            if (phase != Phase.Running || Fiber.current != consumer) throw failure("generator driver used outside its body");
            if (stopping) throw new Stop();
        }
        public async Task publish() {
            requireActive();
            await new Yield(this);
            if (stopping) throw new Stop();
        }
        readonly struct Yield(GeneratorRuntime generator) : ICriticalNotifyCompletion {
            public Yield GetAwaiter() => this;
            public bool IsCompleted => false;
            public void GetResult() { }
            public void OnCompleted(Action then) => UnsafeOnCompleted(then);
            public void UnsafeOnCompleted(Action then) { generator.rest = then; generator.phase = Phase.Yielded; }
        }
        public void stop() {
            if (phase != Phase.Running || Fiber.current != consumer) throw failure("generator driver used outside its body");
            throw new Stop();
        }
        public void close() {
            if (phase == Phase.Running && Fiber.current == consumer) throw new Stop();
            if (busy) throw failure("generator is already running");
            if (phase == Phase.New || rest == null) { phase = Phase.Done; return; }
            busy = stopping = true;
            try {
                consumer = Fiber.current;
                while (phase != Phase.Done) drive(); // an ensure of the body may yield: that stops it too
            } finally { busy = false; }
        }

        /** Ends the body from inside. No rescue catches it, every ensure sees it. */
        internal sealed class Stop : Exception { }
        /** What a rescue begins with. */
        [Effect("none")] public static void rescued(Exception error) { if (error is Stop) ExceptionDispatchInfo.Throw(error); }
    }
}
