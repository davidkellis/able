package interpreter

import (
	"fmt"
	"math/big"
	"sync"

	"able/interpreter-go/pkg/runtime"
)

type channelAwaitKind int

const (
	channelAwaitSend channelAwaitKind = iota
	channelAwaitRecv
)

type channelAwaitRegistration struct {
	state  *channelState
	kind   channelAwaitKind
	waker  runtime.Value
	env    *runtime.Environment
	interp *Interpreter
	owner  *runtime.FutureValue

	mu        sync.Mutex
	cancelled bool
}

type channelAwaitOperation int

const (
	channelAwaitOpReceive channelAwaitOperation = iota
	channelAwaitOpSend
)

type channelAwaitable struct {
	interp   *Interpreter
	handle   int64
	op       channelAwaitOperation
	payload  runtime.Value
	callback runtime.Value
}

func (r *channelAwaitRegistration) cancel() {
	if r == nil || r.state == nil {
		return
	}
	r.mu.Lock()
	if r.cancelled {
		r.mu.Unlock()
		return
	}
	r.cancelled = true
	r.mu.Unlock()

	r.state.mu.Lock()
	switch r.kind {
	case channelAwaitSend:
		delete(r.state.sendAwaiters, r)
	case channelAwaitRecv:
		delete(r.state.recvAwaiters, r)
	}
	r.state.mu.Unlock()
}

func (r *channelAwaitRegistration) trigger() {
	if r == nil || r.interp == nil || r.waker == nil {
		return
	}
	r.mu.Lock()
	if r.cancelled {
		r.mu.Unlock()
		return
	}
	r.mu.Unlock()
	r.interp.invokeAwaitWaker(r.waker, r.env)
}

func (i *Interpreter) addChannelAwaiter(state *channelState, kind channelAwaitKind, waker runtime.Value, env *runtime.Environment, owner *runtime.FutureValue) *channelAwaitRegistration {
	if state == nil {
		return nil
	}
	reg := &channelAwaitRegistration{
		state:  state,
		kind:   kind,
		waker:  waker,
		env:    env,
		interp: i,
		owner:  owner,
	}
	state.mu.Lock()
	switch kind {
	case channelAwaitSend:
		if state.sendAwaiters == nil {
			state.sendAwaiters = make(map[*channelAwaitRegistration]struct{})
		}
		state.sendAwaiters[reg] = struct{}{}
	case channelAwaitRecv:
		if state.recvAwaiters == nil {
			state.recvAwaiters = make(map[*channelAwaitRegistration]struct{})
		}
		state.recvAwaiters[reg] = struct{}{}
	}
	state.mu.Unlock()
	return reg
}

func (i *Interpreter) notifyChannelAwaiters(state *channelState, kind channelAwaitKind) {
	i.notifyChannelAwaitersExceptOwner(state, kind, nil)
}

func (i *Interpreter) notifyChannelAwaitersExceptOwner(state *channelState, kind channelAwaitKind, owner *runtime.FutureValue) {
	if state == nil {
		return
	}
	state.mu.Lock()
	var regs []*channelAwaitRegistration
	switch kind {
	case channelAwaitSend:
		for reg := range state.sendAwaiters {
			regs = append(regs, reg)
		}
	case channelAwaitRecv:
		for reg := range state.recvAwaiters {
			regs = append(regs, reg)
		}
	}
	state.mu.Unlock()
	for _, reg := range regs {
		if owner == nil || reg.owner != owner {
			reg.trigger()
		}
	}
}

func (a *channelAwaitable) isReady() (bool, error) {
	return a.isReadyForOwner(nil)
}

func (a *channelAwaitable) isReadyForOwner(owner *runtime.FutureValue) (bool, error) {
	if a == nil || a.interp == nil {
		return false, fmt.Errorf("awaitable not initialized")
	}
	if a.handle == 0 {
		return false, nil
	}
	state, err := a.interp.channelStateFromHandle(a.handle)
	if err != nil {
		return false, err
	}
	pendingSend := a.interp.pendingSendWaiter(owner)
	pendingRecv := a.interp.pendingReceiveWaiter(owner)
	state.mu.Lock()
	defer state.mu.Unlock()
	if a.op == channelAwaitOpSend && pendingSend != nil && pendingSend.state == state && pendingSend.delivered {
		return true, nil
	}
	if a.op == channelAwaitOpReceive && pendingRecv != nil && pendingRecv.state == state && pendingRecv.ready {
		return true, nil
	}
	closed := state.closed
	capacity := state.capacity
	sendWaiters, recvWaiters := state.sendWaiters, state.recvWaiters
	for _, waiter := range state.serialSendWaiters {
		if owner == nil || waiter.handle != owner {
			sendWaiters++
		}
	}
	for _, waiter := range state.serialRecvWaiters {
		if owner == nil || waiter.handle != owner {
			recvWaiters++
		}
	}
	sendAwaiters, recvAwaiters := 0, 0
	for reg := range state.sendAwaiters {
		if owner == nil || reg.owner != owner {
			sendAwaiters++
		}
	}
	for reg := range state.recvAwaiters {
		if owner == nil || reg.owner != owner {
			recvAwaiters++
		}
	}
	length := len(state.ch)
	if serialLen := len(state.serialQueue); serialLen > length {
		length = serialLen
	}

	switch a.op {
	case channelAwaitOpReceive:
		if length > 0 {
			return true, nil
		}
		if capacity == 0 && (sendWaiters > 0 || sendAwaiters > 0) {
			return true, nil
		}
		if closed {
			return true, nil
		}
		return false, nil
	case channelAwaitOpSend:
		if closed {
			return false, a.interp.concurrencyError("ChannelSendOnClosed", "send on closed channel")
		}
		if capacity == 0 {
			return recvWaiters > 0 || recvAwaiters > 0, nil
		}
		return length < capacity, nil
	default:
		return false, fmt.Errorf("unknown awaitable operation")
	}
}

func (a *channelAwaitable) register(callCtx *runtime.NativeCallContext, waker runtime.Value) (runtime.Value, error) {
	if a == nil || a.interp == nil {
		return nil, fmt.Errorf("awaitable not initialized")
	}
	if a.handle == 0 {
		return a.interp.makeAwaitRegistrationValue(nil), nil
	}
	state, err := a.interp.channelStateFromHandle(a.handle)
	if err != nil {
		return nil, err
	}
	var env *runtime.Environment
	if callCtx != nil {
		env = callCtx.Env
	}
	owner := a.interp.getFutureHandle(callCtx)
	kind, peer := channelAwaitSend, channelAwaitRecv
	if a.op == channelAwaitOpReceive {
		kind, peer = channelAwaitRecv, channelAwaitSend
	}
	reg := a.interp.addChannelAwaiter(state, kind, waker, env, owner)
	// Installing a rendezvous arm can make another task ready even before
	// either task enters the channel operation. Arms of one task cannot pair.
	if state.capacity == 0 {
		a.interp.notifyChannelAwaitersExceptOwner(state, peer, owner)
	}
	// Close the poll/register window, including closed-channel errors which
	// the next readiness probe must report through the ordinary await path.
	if ready, readyErr := a.isReadyForOwner(owner); ready || readyErr != nil {
		reg.trigger()
	}
	return a.interp.makeAwaitRegistrationValue(reg.cancel), nil
}

func (a *channelAwaitable) commit(callCtx *runtime.NativeCallContext) (runtime.Value, error) {
	if a == nil || a.interp == nil {
		return nil, fmt.Errorf("awaitable not initialized")
	}
	switch a.op {
	case channelAwaitOpReceive:
		value, err := a.interp.channelReceiveOp(callCtx, runtime.IntegerValue{
			Val:        big.NewInt(a.handle),
			TypeSuffix: runtime.IntegerI64,
		})
		if err != nil {
			return nil, err
		}
		if a.callback == nil {
			return value, nil
		}
		return a.interp.callCallableValue(a.callback, []runtime.Value{value}, callCtx.Env, nil)
	case channelAwaitOpSend:
		if _, err := a.interp.channelSendOp(callCtx, runtime.IntegerValue{
			Val:        big.NewInt(a.handle),
			TypeSuffix: runtime.IntegerI64,
		}, a.payload); err != nil {
			return nil, err
		}
		if a.callback == nil {
			return runtime.NilValue{}, nil
		}
		return a.interp.callCallableValue(a.callback, nil, callCtx.Env, nil)
	default:
		return nil, fmt.Errorf("unknown awaitable operation")
	}
}

func (a *channelAwaitable) toStruct() *runtime.StructInstanceValue {
	inst := &runtime.StructInstanceValue{
		Fields: make(map[string]runtime.Value),
	}
	isReady := runtime.NativeFunctionValue{
		Name:  "Awaitable.is_ready",
		Arity: 0,
		Impl: func(callCtx *runtime.NativeCallContext, _ []runtime.Value) (runtime.Value, error) {
			ready, err := a.isReadyForOwner(a.interp.getFutureHandle(callCtx))
			if err != nil {
				return nil, err
			}
			return runtime.BoolValue{Val: ready}, nil
		},
	}
	register := runtime.NativeFunctionValue{
		Name:  "Awaitable.register",
		Arity: 1,
		Impl: func(callCtx *runtime.NativeCallContext, args []runtime.Value) (runtime.Value, error) {
			if len(args) == 0 {
				return nil, fmt.Errorf("register expects waker argument")
			}
			waker := args[len(args)-1]
			return a.register(callCtx, waker)
		},
	}
	commit := runtime.NativeFunctionValue{
		Name:  "Awaitable.commit",
		Arity: 0,
		Impl: func(callCtx *runtime.NativeCallContext, _ []runtime.Value) (runtime.Value, error) {
			return a.commit(callCtx)
		},
	}
	isDefault := runtime.NativeFunctionValue{
		Name:  "Awaitable.is_default",
		Arity: 0,
		Impl: func(_ *runtime.NativeCallContext, _ []runtime.Value) (runtime.Value, error) {
			return runtime.BoolValue{Val: false}, nil
		},
	}
	inst.Fields["is_ready"] = &runtime.NativeBoundMethodValue{Receiver: inst, Method: isReady}
	inst.Fields["register"] = &runtime.NativeBoundMethodValue{Receiver: inst, Method: register}
	inst.Fields["commit"] = &runtime.NativeBoundMethodValue{Receiver: inst, Method: commit}
	inst.Fields["is_default"] = &runtime.NativeBoundMethodValue{Receiver: inst, Method: isDefault}
	return inst
}
