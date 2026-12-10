package interpreter

// Waiting without stalling the serial executor.
//
// The serial executor runs tasks one at a time on a worker; code outside any
// task (main, top-level evaluation) runs in a synchronous section that keeps
// the worker idle. Every wait for work that another task or the host must
// finish (channel operations, value(), blocking host calls) takes one of two
// forms, so a wait never holds the worker while that work is pending:
//   - Outside a task, the caller lends the worker (lendWorker), sleeps until
//     the wait completes, and takes the worker back between tasks
//     (reclaimWorker): waitSync for channels and value(), runOutsideTasks
//     for blocking host calls.
//   - Inside a task, the task parks: it sets awaitBlocked and hands its
//     stackful goroutine back to the scheduler, and whoever completes the
//     wait requeues it with payload.resume (channel waiters,
//     waitFutureInTask, runParked). Cancellation requeues a parked task
//     through ResumeHandle so the wait can unwind.
// Goroutine-executor tasks block their own goroutine (waitFutureCancellable,
// markBlocked for host calls).

import (
	"errors"

	"able/interpreter-go/pkg/runtime"
)

// syncChannelWait is returned by the serial channel paths when a send or
// receive issued outside any task (main or top-level code) has to wait. The
// operation is already registered as a waiter on the channel; the caller lets
// queued tasks run until a peer completes it (spec §12.2.4: blocking
// operations in the entrypoint must not stop other tasks from progressing).
type syncChannelWait struct {
	state  *channelState
	wake   chan struct{}
	done   func() bool
	result func() (runtime.Value, error)
}

func (w *syncChannelWait) Error() string {
	return "channel operation waiting in synchronous context"
}

// newSyncWaitPayload returns a payload whose resume callback wakes a
// synchronous waiter instead of requeueing a task.
func newSyncWaitPayload() (*asyncContextPayload, chan struct{}) {
	wake := make(chan struct{}, 1)
	payload := &asyncContextPayload{resume: func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	}}
	return payload, wake
}

func (i *Interpreter) syncReceiveWait(state *channelState) error {
	payload, wake := newSyncWaitPayload()
	waiter := &channelReceiveWaiter{state: state, payload: payload}
	state.serialRecvWaiters = append(state.serialRecvWaiters, waiter)
	shouldNotify := state.capacity == 0 && len(state.serialRecvWaiters) == 1
	state.mu.Unlock()
	if shouldNotify {
		i.notifyChannelAwaiters(state, channelAwaitSend)
	}
	return &syncChannelWait{
		state: state,
		wake:  wake,
		done:  func() bool { return waiter.ready },
		result: func() (runtime.Value, error) {
			if waiter.closed || waiter.value == nil {
				return runtime.NilValue{}, nil
			}
			return waiter.value, nil
		},
	}
}

func (i *Interpreter) syncSendWait(state *channelState, value runtime.Value) error {
	payload, wake := newSyncWaitPayload()
	waiter := &channelSendWaiter{state: state, payload: payload, value: value}
	state.serialSendWaiters = append(state.serialSendWaiters, waiter)
	shouldNotify := state.capacity == 0 && len(state.serialSendWaiters) == 1
	state.mu.Unlock()
	if shouldNotify {
		i.notifyChannelAwaiters(state, channelAwaitRecv)
	}
	return &syncChannelWait{
		state: state,
		wake:  wake,
		done:  func() bool { return waiter.delivered || waiter.err != nil },
		result: func() (runtime.Value, error) {
			if waiter.err != nil {
				return nil, waiter.err
			}
			return runtime.NilValue{}, nil
		},
	}
}

// finishSyncChannelWait completes an operation that returned syncChannelWait;
// other errors and values pass through unchanged.
func (i *Interpreter) finishSyncChannelWait(serial *SerialExecutor, value runtime.Value, err error) (runtime.Value, error) {
	var wait *syncChannelWait
	if !errors.As(err, &wait) {
		return value, err
	}
	serial.waitSync(func() bool {
		wait.state.mu.Lock()
		defer wait.state.mu.Unlock()
		return wait.done()
	}, wait.wake)
	wait.state.mu.Lock()
	defer wait.state.mu.Unlock()
	return wait.result()
}

// waitSync runs queued tasks on the worker until done reports true. When every
// runnable task has finished and done is still false, it sleeps until wake
// fires (a peer task completed the operation, possibly after a timer or host
// event requeued it). A program where nothing can ever wake the caller blocks
// forever, as a Go program blocked on a channel does.
func (e *SerialExecutor) waitSync(done func() bool, wake <-chan struct{}) {
	e.lendWorker()
	defer e.reclaimWorker()
	for {
		e.mu.Lock()
		for (len(e.queue) > 0 || e.workerInFlight > 0 || (e.active && !e.paused)) && !e.closed {
			e.cond.Wait()
		}
		e.mu.Unlock()
		if done() {
			return
		}
		<-wake
	}
}

// lendWorker lets the worker run queued tasks while a caller outside any task
// waits, even inside a synchronous section.
func (e *SerialExecutor) lendWorker() {
	e.mu.Lock()
	e.forceAuto++
	e.cond.Broadcast()
	e.mu.Unlock()
}

// reclaimWorker ends a lendWorker and returns once the worker is between
// tasks, so evaluation stays serial.
func (e *SerialExecutor) reclaimWorker() {
	e.mu.Lock()
	if e.forceAuto > 0 {
		e.forceAuto--
	}
	for ((e.active && !e.paused) || e.workerInFlight > 0) && !e.closed {
		e.cond.Wait()
	}
	e.mu.Unlock()
}

// waitSyncForFuture keeps a synchronous value() call from blocking the serial
// worker: a task parked on a timer or host event is requeued later, and the
// worker must be allowed to run it while main waits for the future.
func (i *Interpreter) waitSyncForFuture(serial *SerialExecutor, future *runtime.FutureValue) {
	if future.Status() != runtime.FuturePending {
		return
	}
	wake := make(chan struct{}, 1)
	future.AddAwaiter(func() {
		select {
		case wake <- struct{}{}:
		default:
		}
	})
	serial.waitSync(func() bool { return future.Status() != runtime.FuturePending }, wake)
}
