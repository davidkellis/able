package able.prog;

import java.util.concurrent.FutureTask;

public final class AwaitNativeSupport {
    private AwaitNativeSupport() {}
    public static Runnable register(int kind, Object owner, Object carrier, Object payload, Runnable waker) {
        if ((kind == 2 || kind == 3) && carrier == null) return () -> {};
        return switch (kind) {
            case 0 -> Futures.register((FutureTask<?>) carrier, waker);
            case 2 -> ((Chan) carrier).registerAwait(owner, false, null, waker);
            case 3 -> ((Chan) carrier).registerAwait(owner, true, payload, waker);
            case 4 -> ((Mutex) carrier).register(waker);
            default -> () -> {};
        };
    }
}
