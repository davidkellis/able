import able.prog.AwaitProtocol;

public final class AwaitSmallMaskCheck {
    static final class Arm implements AwaitProtocol.Arm {
        final int index;
        boolean ready, fallback;
        int probes, defaults, commits, registrations, cancellations;
        Runnable probe;
        StringBuilder trace;
        Arm(int index, boolean ready, boolean fallback) {
            this.index=index; this.ready=ready; this.fallback=fallback;
        }
        public boolean isDefault() {
            defaults++;
            if (trace != null) trace.append("d").append(index);
            return fallback;
        }
        public boolean isReady() {
            probes++;
            if (trace != null) trace.append("r").append(index);
            if (probe != null) probe.run();
            return ready;
        }
        public Object commit() {
            commits++;
            if (trace != null) trace.append("c").append(index);
            return index;
        }
        public Runnable register(Runnable waker) {
            registrations++;
            ready=true;
            waker.run();
            return () -> cancellations++;
        }
    }
    interface Action {void run() throws Throwable;}
    static void check(boolean value, String message) {
        if (!value) throw new AssertionError(message);
    }
    static void error(String message, Action action) throws Throwable {
        try {action.run();}
        catch (Throwable failure) {
            check(failure.getMessage()!=null && failure.getMessage().contains(message),"wrong failure: "+failure);
            return;
        }
        throw new AssertionError("missing failure: "+message);
    }
    static Arm[] arms(int size, boolean ready) {
        Arm[] arms=new Arm[size];
        for (int i=0;i<size;i++) arms[i]=new Arm(i,ready,false);
        return arms;
    }
    static void width(int size) throws Throwable {
        Arm[] arms=arms(size,true);
        int[] visits=new int[size];
        for (int turn=0;turn<2*size;turn++) visits[(Integer)AwaitProtocol.chooseCollected(arms)]++;
        for (int i=0;i<size;i++) {
            check(visits[i]==2,"rotation at width "+size+" index "+i);
            check(arms[i].defaults==2*size && arms[i].probes==2*size,"probe count at width "+size);
            check(arms[i].registrations==0,"registered a ready arm");
        }
        arms=arms(size,false);
        arms[size-1].fallback=true;
        check((Integer)AwaitProtocol.chooseCollected(arms)==size-1,"default at width "+size);
        for (int i=0;i<size;i++) {
            check(arms[i].probes==(i==size-1 ? 0 : 1),"default probe at width "+size);
            check(arms[i].registrations==0,"registered with ready default");
        }
    }
    public static void main(String[] args) throws Throwable {
        for (int size:new int[]{1,2,63,64,65,96}) width(size);
        StringBuilder trace=new StringBuilder();
        Arm first=new Arm(0,true,false), fallback=new Arm(1,false,true);
        first.trace=fallback.trace=trace;
        check((Integer)AwaitProtocol.chooseCollected(new Arm[]{first,fallback})==0,"wrong winner");
        check(trace.toString().equals("d0d1r0c0"),"protocol order: "+trace);

        Arm[] supplied=arms(2,true);
        Arm original=supplied[1], replacement=new Arm(99,true,false);
        supplied[0].probe=() -> supplied[1]=replacement;
        for (int turn=0;turn<4;turn++) {
            supplied[1]=original;
            check((Integer)AwaitProtocol.choose(supplied)!=99,"source mutation reached snapshot");
        }
        check(original.commits>0 && replacement.commits==0,"snapshot skipped original arm");

        Arm blocked=new Arm(0,false,false);
        check((Integer)AwaitProtocol.chooseCollected(new Arm[]{blocked})==0,"blocked winner");
        check(blocked.registrations==1 && blocked.cancellations==1 && blocked.commits==1,"registration cleanup");

        Arm left=new Arm(0,false,false), right=new Arm(1,false,false);
        int awakened=(Integer)AwaitProtocol.chooseCollected(new Arm[]{left,right});
        check(awakened==0 || awakened==1,"blocked pair winner");
        check(left.registrations==1 && right.registrations==1,"blocked pair registration");
        check(left.cancellations==1 && right.cancellations==1,"blocked pair cleanup");
        check(left.commits+right.commits==1,"blocked pair commits");
        Arm defaultFirst=new Arm(0,false,true), readySecond=new Arm(1,true,false);
        check((Integer)AwaitProtocol.chooseCollected(new Arm[]{defaultFirst,readySecond})==1,"ready beats first default");
        check(defaultFirst.probes==0 && readySecond.probes==1,"first-default probe order");

        RuntimeException marker=new RuntimeException("original probe failure");
        Arm throwing=new Arm(0,true,false);
        throwing.probe=() -> {throw marker;};
        try {AwaitProtocol.chooseCollected(new Arm[]{throwing});throw new AssertionError("missing probe failure");}
        catch (Throwable failure) {check(failure==marker,"probe failure identity");}
        check(throwing.commits==0 && throwing.registrations==0,"effects after probe failure");

        error("nothing to wait for: the list is empty",() -> AwaitProtocol.chooseCollected(new Arm[0]));
        error("await arm is nil",() -> AwaitProtocol.chooseCollected(new Arm[]{null}));
        Arm beforeNil=new Arm(0,true,false);
        error("await arm is nil",() -> AwaitProtocol.chooseCollected(new Arm[]{beforeNil,null}));
        check(beforeNil.defaults==1 && beforeNil.probes==0,"null arm validation order");
        error("await accepts at most one default arm",() -> AwaitProtocol.chooseCollected(new Arm[]{new Arm(0,false,true),new Arm(1,false,true)}));
        Arm cancelled=new Arm(0,true,false);
        Thread.currentThread().interrupt();
        try {error("await interrupted",() -> AwaitProtocol.chooseCollected(new Arm[]{cancelled}));}
        finally {Thread.interrupted();}
        check(cancelled.commits==0 && cancelled.registrations==0,"cancelled selection committed");
        System.out.println("ok");
    }
}
