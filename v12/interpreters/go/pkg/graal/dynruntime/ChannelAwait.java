package able.prog;

import java.util.ArrayDeque;

/** Lazy select registrations, protected by the channel's ordinary state lock. */
final class ChannelAwait {
    private final Chan channel;
    private final ArrayDeque<Token> tokens = new ArrayDeque<>();

    ChannelAwait(Chan channel) { this.channel = channel; }

    Runnable register(Object owner, boolean sending, Object value, Runnable waker) {
        Token token = new Token(owner, sending, value, waker);
        tokens.addLast(token);
        channel.armsChanged(); // before the readiness check in signal()
        signal();
        return () -> {
            channel.lock.lock();
            try { if (tokens.remove(token)) channel.armsChanged(); }
            finally { channel.lock.unlock(); }
        };
    }

    int size() { return tokens.size(); }

    boolean ready(Object owner, boolean sending) {
        if (completedToken(owner, sending) != null) return true;
        return channel.capacity == 0 && peer(sending) != null;
    }

    Chan.Received completed(Object owner, boolean sending) {
        Token token = completedToken(owner, sending);
        if (token == null) return null;
        tokens.remove(token);
        return new Chan.Received(token.value);
    }

    void retire(Object owner, boolean sending) {
        if (tokens.removeIf(token -> token.owner == owner && token.thread == Thread.currentThread() &&
                token.sending == sending && !token.complete)) channel.armsChanged();
    }

    private Token completedToken(Object owner, boolean sending) {
        for (Token token : tokens)
            if (token.owner == owner && token.thread == Thread.currentThread() &&
                    token.sending == sending && token.complete) return token;
        return null;
    }

    boolean send(Object value) {
        Token peer;
        while ((peer = peer(true)) != null) {
            if (!peer.choice.claim(peer)) continue;
            peer.value = value;
            peer.complete = true;
            peer.fire();
            return true;
        }
        return false;
    }

    Chan.Received receive() {
        Token peer;
        while ((peer = peer(false)) != null) {
            if (!peer.choice.claim(peer)) continue;
            peer.complete = true;
            peer.fire();
            return new Chan.Received(peer.value);
        }
        return null;
    }

    private Token peer(boolean sending) {
        for (Token token : tokens)
            if (!token.complete && token.sending != sending && token.choice != null &&
                    token.thread != Thread.currentThread() && token.choice.available(token)) return token;
        return null;
    }

    void signal() {
        for (Token token : tokens) {
            if (token.signalled) continue;
            boolean ready = token.complete || (token.sending ? channel.awaitSendReadyLocked() : channel.awaitRecvReadyLocked());
            if (!ready && channel.capacity == 0) {
                for (Token other : tokens)
                    if (other.thread != token.thread && other.sending != token.sending &&
                            !other.complete && other.choice != null && other.choice.available(other)) {
                        ready = true;
                        break;
                    }
            }
            if (!ready) continue;
            token.signalled = true;
            // The engine's waker only publishes a flag and unparks its waiter.
            // Arbitrary Able wakers run outside the channel state lock.
            token.fire();
        }
    }

    private static final class Token {
        final Object owner;
        final boolean sending;
        final Runnable waker;
        final AwaitProtocol.Choice choice;
        final Thread thread;
        Object value;
        boolean complete, signalled;
        Token(Object owner, boolean sending, Object value, Runnable waker) {
            this.owner = owner;
            this.sending = sending;
            this.value = value;
            this.waker = waker;
            choice = AwaitProtocol.registrationChoice(waker);
            thread = choice == null ? Thread.currentThread() : choice.owner();
        }
        void fire() {
            if (waker instanceof AwaitProtocol.Choice) waker.run();
            else Thread.startVirtualThread(() -> {
                try { waker.run(); } catch (Throwable ignored) { }
            });
        }
    }
}
