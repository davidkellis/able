package interpreter

import (
	"reflect"
	"sync"
	"testing"

	"able/interpreter-go/pkg/runtime"
)

func channelAwaitTestContext(i *Interpreter, owner *runtime.FutureValue) *runtime.NativeCallContext {
	return &runtime.NativeCallContext{Env: i.GlobalEnvironment(), State: &asyncContextPayload{handle: owner}}
}

func channelAwaitTestWaker(wakes *int) runtime.Value {
	inst := &runtime.StructInstanceValue{Fields: make(map[string]runtime.Value)}
	inst.Fields["wake"] = &runtime.NativeBoundMethodValue{Receiver: inst, Method: runtime.NativeFunctionValue{
		Name: "wake", Arity: 0,
		Impl: func(*runtime.NativeCallContext, []runtime.Value) (runtime.Value, error) {
			*wakes++
			return runtime.NilValue{}, nil
		},
	}}
	return inst
}

func channelAwaitTestReady(t *testing.T, arm *channelAwaitable, ctx *runtime.NativeCallContext) bool {
	t.Helper()
	method := arm.toStruct().Fields["is_ready"].(*runtime.NativeBoundMethodValue)
	value, err := method.Method.Impl(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	return value.(runtime.BoolValue).Val
}

func TestChannelAwaitRegistrationWakesRendezvousPeer(t *testing.T) {
	i := newAsyncInterpreter(t)
	i.channels[1] = &channelState{ch: make(chan runtime.Value)}
	recv := &channelAwaitable{interp: i, handle: 1, op: channelAwaitOpReceive}
	send := &channelAwaitable{interp: i, handle: 1, op: channelAwaitOpSend}
	recvCtx := channelAwaitTestContext(i, &runtime.FutureValue{})
	sendCtx := channelAwaitTestContext(i, &runtime.FutureValue{})
	if channelAwaitTestReady(t, recv, recvCtx) || channelAwaitTestReady(t, send, sendCtx) {
		t.Fatal("empty rendezvous was initially ready")
	}
	recvWakes, sendWakes := 0, 0
	recvReg, err := recv.register(recvCtx, channelAwaitTestWaker(&recvWakes))
	if err != nil {
		t.Fatal(err)
	}
	defer i.cancelAwaitRegistration(recvReg, recvCtx.Env)
	sendReg, err := send.register(sendCtx, channelAwaitTestWaker(&sendWakes))
	if err != nil {
		t.Fatal(err)
	}
	defer i.cancelAwaitRegistration(sendReg, sendCtx.Env)
	if recvWakes == 0 || sendWakes == 0 {
		t.Fatalf("registration must wake the peer and recheck itself: receive=%d send=%d", recvWakes, sendWakes)
	}
	if !channelAwaitTestReady(t, recv, recvCtx) || !channelAwaitTestReady(t, send, sendCtx) {
		t.Fatal("registered peers must remain ready until commit")
	}
}

func TestChannelAwaitRegistrationRechecksReadyState(t *testing.T) {
	i := newAsyncInterpreter(t)
	state := &channelState{capacity: 1, ch: make(chan runtime.Value, 1)}
	i.channels[1] = state
	recv := &channelAwaitable{interp: i, handle: 1, op: channelAwaitOpReceive}
	ctx := channelAwaitTestContext(i, &runtime.FutureValue{})
	if channelAwaitTestReady(t, recv, ctx) {
		t.Fatal("empty buffer was ready")
	}
	// Readiness changes after the initial probe and before registration.
	state.ch <- runtime.StringValue{Val: "ready"}
	wakes := 0
	reg, err := recv.register(ctx, channelAwaitTestWaker(&wakes))
	if err != nil {
		t.Fatal(err)
	}
	defer i.cancelAwaitRegistration(reg, ctx.Env)
	if wakes == 0 {
		t.Fatal("registration lost readiness established after the initial probe")
	}
}

func TestChannelAwaitRegistrationCannotRendezvousWithOwnTask(t *testing.T) {
	i := newAsyncInterpreter(t)
	i.channels[1] = &channelState{ch: make(chan runtime.Value)}
	ctx := channelAwaitTestContext(i, &runtime.FutureValue{})
	wakes := 0
	for _, op := range []channelAwaitOperation{channelAwaitOpReceive, channelAwaitOpSend} {
		arm := &channelAwaitable{interp: i, handle: 1, op: op}
		reg, err := arm.register(ctx, channelAwaitTestWaker(&wakes))
		if err != nil {
			t.Fatal(err)
		}
		defer i.cancelAwaitRegistration(reg, ctx.Env)
	}
	for _, op := range []channelAwaitOperation{channelAwaitOpReceive, channelAwaitOpSend} {
		if channelAwaitTestReady(t, &channelAwaitable{interp: i, handle: 1, op: op}, ctx) {
			t.Fatal("two arms of the same task cannot complete each other's rendezvous")
		}
	}
	if wakes != 0 {
		t.Fatalf("same-task registrations woke each other %d times", wakes)
	}
}

func TestChannelAwaitRegistrationIsIndependentForReusedAwaitable(t *testing.T) {
	i := newAsyncInterpreter(t)
	state := &channelState{ch: make(chan runtime.Value)}
	i.channels[1] = state
	arm := &channelAwaitable{interp: i, handle: 1, op: channelAwaitOpReceive}
	wakes := 0
	ctx := channelAwaitTestContext(i, nil)
	first, err := arm.register(ctx, channelAwaitTestWaker(&wakes))
	if err != nil {
		t.Fatal(err)
	}
	defer i.cancelAwaitRegistration(first, ctx.Env)
	second, err := arm.register(ctx, channelAwaitTestWaker(&wakes))
	if err != nil {
		t.Fatal(err)
	}
	defer i.cancelAwaitRegistration(second, ctx.Env)
	if got := len(state.recvAwaiters); got != 2 {
		t.Fatalf("reused awaitable needs independent registrations: got %d", got)
	}
	i.cancelAwaitRegistration(first, ctx.Env)
	i.notifyChannelAwaiters(state, channelAwaitRecv)
	if got := len(state.recvAwaiters); got != 1 || wakes != 1 {
		t.Fatalf("first cancellation affected another registration: remaining=%d wakes=%d", got, wakes)
	}
}

func TestChannelAwaitRegistrationSupportsConcurrentReuse(t *testing.T) {
	i := newAsyncInterpreter(t)
	state := &channelState{ch: make(chan runtime.Value)}
	i.channels[1] = state
	arm := &channelAwaitable{interp: i, handle: 1, op: channelAwaitOpReceive}
	ctx := channelAwaitTestContext(i, nil)
	const count = 16
	regs := make([]runtime.Value, count)
	errs := make([]error, count)
	var wg sync.WaitGroup
	for n := range regs {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			regs[n], errs[n] = arm.register(ctx, nil)
		}(n)
	}
	wg.Wait()
	for n, reg := range regs {
		if errs[n] != nil {
			t.Fatal(errs[n])
		}
		defer i.cancelAwaitRegistration(reg, ctx.Env)
	}
	if got := len(state.recvAwaiters); got != count {
		t.Fatalf("concurrent registrations: got %d want %d", got, count)
	}
}

func TestChannelAwaitRegistrationChecksPendingOperationAndChannel(t *testing.T) {
	i := newAsyncInterpreter(t)
	first := &channelState{ch: make(chan runtime.Value)}
	i.channels[1] = first
	i.channels[2] = &channelState{ch: make(chan runtime.Value)}
	owner := &runtime.FutureValue{}
	ctx := channelAwaitTestContext(i, owner)
	i.setPendingReceiveWaiter(&channelReceiveWaiter{handle: owner, state: first, ready: true})
	for _, test := range []struct {
		handle int64
		op     channelAwaitOperation
		want   bool
	}{
		{1, channelAwaitOpReceive, true},
		{2, channelAwaitOpReceive, false},
		{1, channelAwaitOpSend, false},
	} {
		arm := &channelAwaitable{interp: i, handle: test.handle, op: test.op}
		if got := channelAwaitTestReady(t, arm, ctx); got != test.want {
			t.Fatalf("channel=%d operation=%d ready=%v want=%v", test.handle, test.op, got, test.want)
		}
	}
}

func TestAwaitRechecksBeforeCancellingRegistrationInBothModes(t *testing.T) {
	const source = `
package demo
import able.kernel.{Awaitable, AwaitWaker, AwaitRegistration}
struct RegistrationFailure {}
impl Error for RegistrationFailure {
  fn message(self:Self)->String {"registration cancelled before readiness recheck"}
  fn cause(self:Self)->?Error {nil}
}
struct State {active:bool, registrations:i32, cancelled:i32, commits:i32}
struct Deferred {state:State}
impl Awaitable String for Deferred {
  fn is_ready(self:Self)->bool {self.state.active}
  fn register(self:Self,waker:AwaitWaker)->AwaitRegistration {
    self.state.registrations+=1_i32
    if self.state.registrations>1_i32 {raise RegistrationFailure {}}
    self.state.active=true
    waker.wake()
    AwaitRegistration {cancel:fn()->void {
      self.state.active=false
      self.state.cancelled+=1_i32
      void
    }}
  }
  fn commit(self:Self)->String {self.state.commits+=1_i32;"done"}
}
fn main()->void {
  state:=State {active:false,registrations:0_i32,cancelled:0_i32,commits:0_i32}
  task:=spawn {await [Deferred {state:state}]}
  print(task.value());print(state.registrations);print(state.commits);print(state.cancelled)
}
`
	for _, mode := range []testExecMode{testExecTreewalker, testExecBytecode} {
		t.Run(string(mode), func(t *testing.T) {
			got, err := runStdlibExecSourceWithExecutor(t, source, mode, NewGoroutineExecutor(nil))
			want := []string{"done", "1", "1", "1"}
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("run: %v; stdout=%v want=%v", err, got, want)
			}
		})
	}
}
