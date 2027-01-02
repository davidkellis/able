package able.prog;

import java.lang.invoke.*;
import java.util.concurrent.Callable;
import java.util.ArrayList;
import java.util.List;

/** Live imported callable values use the same producer preparation as named calls. */
public final class DynReferences {
    private DynReferences() {}
    private static final MethodHandle SELECT, INVOKE, RECEIVER;
    static {
        try {
            var lookup=MethodHandles.lookup();
            SELECT=lookup.findStatic(DynReferences.class,"select",MethodType.methodType(DynSpawns.Target.class,FieldValue.class));
            INVOKE=lookup.findStatic(DynReferences.class,"invoke",MethodType.methodType(FieldValue.class,Callable.class));
            RECEIVER=lookup.findStatic(DynReferences.class,"boundReceiver",MethodType.methodType(FieldValue.class,FieldValue.class));
        } catch (ReflectiveOperationException failure) { throw new ExceptionInInitializerError(failure); }
    }
    private static final class Reference implements FieldValue.ValueView, FieldText {
        final MethodHandle capture;
        final Class<?> caller;
        private final java.util.concurrent.ConcurrentHashMap<String,FieldValue> members=new java.util.concurrent.ConcurrentHashMap<>();
        Reference(MethodHandle capture, Class<?> caller) { this.capture=capture;this.caller=caller; }
        // `T.make` where the imported name T is a type of its package.
        public FieldValue fallbackMember(FieldValue receiver, String name) {
            if (!(receiver.value instanceof Dyn.Symbol symbol)) return null;
            FieldValue known=members.get(name);
            if (known!=null) return known;
            FieldValue member=symbol.member(name,caller);
            if (member==null) return null;
            FieldValue first=members.putIfAbsent(name,member);
            return first==null ? member : first;
        }
        public String $fieldText() { return "<function>"; }
    }
    private static final class Snapshot implements FieldValue.ValueView, FieldText {
        static final Snapshot INSTANCE=new Snapshot();
        public String $fieldText() { return "<function>"; }
    }
    private record Bound(FieldValue source, FieldValue receiver, String shape) {}
    private record BoundKey(Object source, String shape) {}
    private static Object sourceKey(FieldValue source) {
        return source.operations() instanceof Snapshot ? source.value : source;
    }
    static Object callKey(FieldValue value) {
        if (PolyCalls.isCallable(value)) return value.value.getClass();
        if (!(value.operations() instanceof BoundView)) return value.operations();
        Bound binding=(Bound)value.value;
        return new BoundKey(sourceKey(binding.source()),binding.shape());
    }
    /** The classes that a call site keeps when it links a call of this value. */
    static Object[] classes(FieldValue value) {
        FieldValue callee = value.operations() instanceof BoundView ? ((Bound)value.value).source() : value;
        Class<?> caller = callee.operations() instanceof Reference reference ? reference.caller : null;
        Class<?> owner = callee.value instanceof DynSpawns.Target target ? target.owner() : null;
        return new Object[] {callee.value,callee.operations(),caller,owner};
    }
    static boolean matchesKey(Object expected, FieldValue value) {
        if (expected instanceof Class<?> type) return PolyCalls.isCallable(value) && value.value.getClass()==type;
        if (!(expected instanceof BoundKey key)) return value.operations()==expected;
        if (!(value.operations() instanceof BoundView)) return false;
        Bound binding=(Bound)value.value;
        return sourceKey(binding.source())==key.source() && binding.shape().equals(key.shape());
    }
    private static final class BoundView implements FieldValue.ValueView, FieldText {
        static final BoundView INSTANCE=new BoundView();
        public String $fieldText() { return "<function>"; }
    }
    private static FieldValue bound(Bound value) {
        return new FieldValue(value,"dynamic-bound-reference",0,false,true,null,BoundView.INSTANCE)
            .withValueView(BoundView.INSTANCE);
    }
    public static FieldValue bind(FieldValue source, FieldValue receiver, String shape) throws Throwable {
        select(source); // Validate the visible symbol without invoking its body.
        return bound(new Bound(source,receiver,shape));
    }
    private static final String OPEN_RECEIVER="{\"kind\":24,\"class\":\"able/prog/FieldValue\",\"identity\":\"24:Lable/prog/FieldValue;\"}";
    /** The context of a call with this many open arguments. */
    static DynGenerics.Request openRequest(int arguments) {
        var types=new ArrayList<String>();
        var open=new ArrayList<Integer>();
        for (int i=0;i<arguments;i++) { types.add(OPEN_RECEIVER); open.add(i); }
        return new DynGenerics.Request("{\"version\":1,\"args\":["+String.join(",",types)+"]}",List.copyOf(open));
    }
    /** The interfaces whose implementations in a value's own package are in scope everywhere. */
    static final String KERNEL="\nable.kernel\n";
    /** A method of the value's own package's implementation for an interface of a package in contracts, or null. */
    static FieldValue implementationMethod(FieldValue receiver, String name, String contracts) {
        FieldValue source=DynMembers.implementationMethod(receiver.value,name,contracts);
        return source==null ? null : bound(new Bound(source,receiver,OPEN_RECEIVER));
    }
    /** The method that the package declaring a nominal value's type gives it, or null. */
    static FieldValue declaredMethod(FieldValue receiver, String name) {
        FieldValue source=DynMembers.declaredMethod(receiver.value,name);
        return source==null ? null : bound(new Bound(source,receiver,OPEN_RECEIVER));
    }
    /**
     * declaredMethod of a value whose type the caller's program does not declare,
     * or its package's implementation for an interface of a package in contracts.
     */
    public static FieldValue foreignMethod(FieldValue receiver, String name, String known, String contracts, Class<?> caller) {
        FieldValue method=nominalMethod(receiver,name,known,contracts,caller);
        if (method!=null || receiver.declared==null || receiver.declared.pkg().equals(NominalClasses.packageOf(caller))) return method;
        method=DeclaredUnions.method(receiver,name,contracts);
        return method==null ? null : bound(new Bound(method,receiver,OPEN_RECEIVER));
    }
    private static FieldValue nominalMethod(FieldValue receiver, String name, String known, String contracts, Class<?> caller) {
        if (!(receiver.value instanceof NominalFields) || receiver.value.getClass().getClassLoader()==caller.getClassLoader()) return null;
        String pkg=NominalClasses.packageOf(receiver.value.getClass());
        if (pkg==null || pkg.equals(NominalClasses.packageOf(caller)) || known.contains("\n"+pkg+"\n")) return null;
        FieldValue method=declaredMethod(receiver,name);
        return method!=null || contracts.isBlank() ? method : implementationMethod(receiver,name,contracts);
    }
    private static FieldValue boundReceiver(FieldValue value) { return ((Bound)value.value).receiver(); }
    static FieldValue reference(Object identity, MethodHandle capture, Class<?> caller) {
        Reference view=new Reference(capture,caller);
        return new FieldValue(identity,"dynamic-reference",0,false,true,null,view).withValueView(view);
    }
    public static boolean isReference(FieldValue value) {
        return value.operations() instanceof Reference || value.operations() instanceof Snapshot
            || value.operations() instanceof BoundView;
    }
    private static DynSpawns.Target select(FieldValue value) throws Throwable {
        if (value.operations() instanceof Snapshot) return (DynSpawns.Target)value.value;
        if (value.operations() instanceof Reference ref) {
            try { return (DynSpawns.Target)ref.capture.invokeExact(); }
            catch (IllegalStateException failure) { throw new KernelFailure("CallError",failure.getMessage()); }
        }
        throw new KernelFailure("CallError","runtime value is not an imported callable");
    }
    /** Cold version-owned function values; the call site owns the consumer facade. */
    static final class ValuePlan {
        final Class<?> result,caller;
        final MethodType expected;
        final String identity,declaration;
        final MethodHandle factory;
        ValuePlan(MethodType type, Class<?> facade, Class<?> caller, String identity, String declaration, String descriptor)
                throws ReflectiveOperationException {
            if (type.parameterCount()!=0) throw new IllegalArgumentException("invalid producer function-value site");
            this.result=type.returnType();this.caller=caller;this.identity=identity;this.declaration=declaration;
            this.expected=MethodType.fromMethodDescriptorString(descriptor,caller.getClassLoader());
            this.factory=MethodHandles.publicLookup().findStatic(facade,"project",MethodType.methodType(result,FieldValue.class));
        }
        MethodHandle getter(String name, MethodHandle body, String shape, Class<?> owner) {
            if (body==null) return failure("producer function value is unavailable: "+name);
            String[] wanted=DynScalars.declaredShape(declaration.isEmpty()?null:declaration,expected);
            String[] actual=DynScalars.declaredShape(shape,body.type());
            if (!body.type().equals(expected) || actual==null || wanted==null || !java.util.Arrays.equals(actual,wanted))
                return failure("producer function value has an incompatible signature: "+name);
            for (int i=0;i<wanted.length;i++)
                if (!DynFutures.compatible(actual[i],wanted[i],caller,owner))
                    return failure("producer function value has an incompatible payload owner: "+name);
            var target=new DynSpawns.Target(name,body,shape,owner,null);
            var value=new FieldValue(target,identity,0,false,true,null,Snapshot.INSTANCE).withValueView(Snapshot.INSTANCE);
            try {return MethodHandles.constant(result,factory.invoke(value));}
            catch(VirtualMachineError fatal) {throw fatal;}
            catch(Throwable failure) {return failure("producer function facade linkage failed: "+failure.getMessage());}
        }
        private MethodHandle failure(String message) {
            try {
                return MethodHandles.insertArguments(MethodHandles.lookup().findStatic(DynReferences.class,"functionValueFailure",
                    MethodType.methodType(Object.class,String.class)),0,message).asType(MethodType.methodType(result));
            } catch(ReflectiveOperationException impossible) {throw new ExceptionInInitializerError(impossible);}
        }
    }
    private static Object functionValueFailure(String message) {throw new KernelFailure("CallError",message);}

    public static FieldValue captureForSpawn(FieldValue value) throws Throwable {
        if (value.operations() instanceof BoundView) {
            Bound captured=(Bound)value.value;
            return bound(new Bound(captureForSpawn(captured.source()),captured.receiver(),captured.shape()));
        }
        if (!isReference(value)) return value;
        return new FieldValue(select(value),value.identity,0,false,true,null,Snapshot.INSTANCE)
            .withValueView(Snapshot.INSTANCE);
    }
    static MethodHandle target(Class<?> caller, MethodType site, DynGenerics.Request request, boolean explicit, boolean spawn) {
        MethodType preparation=site.changeReturnType(Callable.class).changeParameterType(0,DynSpawns.Target.class);
        MethodHandle factory=DynSpawns.site(caller,preparation,request,explicit).dynamicInvoker();
        factory=MethodHandles.filterArguments(factory,0,SELECT);
        return spawn ? factory : MethodHandles.filterReturnValue(factory,INVOKE);
    }
    static MethodHandle targetForValue(Class<?> caller, MethodType site, DynGenerics.Request request,
            boolean explicit, boolean spawn, FieldValue value) {
        if (!(value.operations() instanceof BoundView)) return target(caller,site,request,explicit,spawn);
        if (request==null) throw new KernelFailure("CallError","bound method call context is unavailable");
        Bound binding=(Bound)value.value;
        String body=prepend(request.body(),"args",binding.shape());
        body=prepend(body,"literals","\"\"");
        var open=new ArrayList<Integer>();open.add(0);
        for (int index:request.open()) open.add(index+1);
        var extended=new DynGenerics.Request(body,List.copyOf(open));
        MethodType expanded=site.insertParameterTypes(1,FieldValue.class);
        MethodHandle invoke=target(caller,expanded,extended,explicit,spawn);
        // The call-site guard fixes only the source and request shape. The
        // receiver remains an invocation operand and may differ on every call.
        invoke=MethodHandles.insertArguments(invoke,0,binding.source());
        return MethodHandles.filterArguments(invoke,0,RECEIVER);
    }

    // Only cold linkage edits this compiler-owned JSON. Scan top-level keys so
    // nested nominal fields and escaped strings cannot be mistaken for one.
    static String prepend(String body, String key, String value) {
        int depth=0,at=-1;
        String quoted="\""+key+"\"";
        for (int index=0;index<body.length();index++) {
            char item=body.charAt(index);
            if (item=='\"') {
                int begin=index++;
                while (index<body.length() && body.charAt(index)!='\"') {
                    if (body.charAt(index)=='\\') index++;
                    index++;
                }
                if (depth==1 && body.regionMatches(begin,quoted,0,quoted.length())
                        && index-begin+1==quoted.length() && index+1<body.length() && body.charAt(index+1)==':') {
                    at=index+2;break;
                }
            } else if (item=='{' || item=='[') depth++;
            else if (item=='}' || item==']') depth--;
        }
        if (at<0) return body.substring(0,body.length()-1)+","+quoted+":["+value+"]}";
        if (body.startsWith("null",at)) return body.substring(0,at)+"["+value+"]"+body.substring(at+4);
        if (body.charAt(at)!='[') throw new KernelFailure("CallError","invalid bound method call context");
        return body.substring(0,at+1)+value+(body.charAt(at+1)==']'?"":",")+body.substring(at+1);
    }
    private static FieldValue invoke(Callable<?> prepared) throws Exception {
        return ((FieldValue)Futures.result(prepared.call())).outcomeValue();
    }
}
