package able.prog;

import java.lang.invoke.MethodHandle;
import java.lang.invoke.MethodHandles;
import java.lang.invoke.MethodType;
import java.util.concurrent.Callable;

/** Language Error operations shared by nominal graphs in every dynamic loader. */
public final class ErrorMembers {
    private ErrorMembers() {}
    private static final MethodHandle MESSAGE, CAUSE, PREPARE;
    private static final Calls MESSAGE_CALLS = new Calls(false), CAUSE_CALLS = new Calls(true);
    static {
        try {
            var lookup = MethodHandles.lookup();
            var call = MethodType.methodType(FieldValue.class,FieldValue.class);
            MESSAGE = lookup.findStatic(ErrorMembers.class,"message",call);
            CAUSE = lookup.findStatic(ErrorMembers.class,"cause",call);
            PREPARE = lookup.findStatic(ErrorMembers.class,"prepare",
                MethodType.methodType(Callable.class,FieldValue.class));
        } catch (ReflectiveOperationException failure) {
            throw new ExceptionInInitializerError(failure);
        }
    }

    public static boolean hasMember(String name) {
        return name.equals("message") || name.equals("cause") || name.equals("value");
    }

    public static FieldValue member(FieldValue receiver, String name,
            String messageType, String causeType, String errorType, String nilType, String stringType) {
        // Stored fields retain their ordinary precedence, including nil values.
        if (receiver.value instanceof NominalFields fields) {
            FieldValue field = fields.$field(name);
            if (field != null) return field;
        }
        if (name.equals("value")) return ((Error)receiver.value).$errorValue();
        return method(receiver,name,messageType,causeType,errorType,nilType,stringType);
    }

    public static FieldValue method(FieldValue receiver, String name,
            String messageType, String causeType, String errorType, String nilType, String stringType) {
        boolean cause = name.equals("cause");
        if (!cause && !name.equals("message")) return null;
        Bound bound = new Bound(receiver,cause,errorType,nilType,stringType);
        return new FieldValue(bound,cause ? causeType : messageType,0,false,true,
            receiver.transportOwner(),bound).withValueView(cause ? CAUSE_CALLS : MESSAGE_CALLS);
    }

    private static final class Bound {
        final FieldValue receiver;
        final boolean cause;
        final String errorType, nilType, stringType;
        Bound(FieldValue receiver, boolean cause, String errorType, String nilType, String stringType) {
            this.receiver=receiver; this.cause=cause;
            this.errorType=errorType; this.nilType=nilType; this.stringType=stringType;
        }
    }

    private static final class Calls implements FieldValue.ValueView {
        final boolean cause;
        Calls(boolean cause) {this.cause=cause;}
        public boolean observes() {return false;}
        public FieldValue observe(Object value) {throw new IllegalStateException("Error method is not a Future");}
        public MethodHandle callTarget(int arity) {return arity==0 ? (cause ? CAUSE : MESSAGE) : null;}
        public MethodHandle prepareTarget(int arity) {return arity==0 ? PREPARE : null;}
    }

    private static FieldValue message(FieldValue function) {
        Bound bound=(Bound)function.value;
        String value=((Error)bound.receiver.value).message();
        return new FieldValue(value,bound.stringType,5,false,true,
            bound.receiver.transportOwner(),value);
    }

    private static FieldValue cause(FieldValue function) {
        Bound bound=(Bound)function.value;
        Outcome result=((Error)bound.receiver.value).cause();
        if (!result.ok) return new FieldValue(null,bound.nilType,6,false,false,
            bound.receiver.transportOwner(),null).asOutcome();
        Error value=(Error)result.value;
        return new FieldValue(value,bound.errorType,0,false,false,
            bound.receiver.transportOwner(),value).withValueView(bound.receiver.operations()).asOutcome();
    }

    private static Callable<?> prepare(FieldValue function) {return new Task(function);}
    private static final class Task implements Callable<Object> {
        final FieldValue function;
        Task(FieldValue function) {this.function=function;}
        public Object call() {
            return (((Bound)function.value).cause ? cause(function) : message(function)).asOutcome();
        }
    }
}
