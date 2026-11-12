package able.prog;

import java.util.concurrent.FutureTask;

public final class FutureArgument_aaaaaaaaaaaaaaaaaaaaaaaa {
    public static long value(FutureTask<?> task) {
        DynamicArgumentOrderCheck.order += "second";
        throw new IllegalStateException("second");
    }
}
