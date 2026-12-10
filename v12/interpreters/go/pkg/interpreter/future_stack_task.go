package interpreter

import (
	"context"
	"sync/atomic"

	"able/interpreter-go/pkg/runtime"
)

// Serial tasks keep their Go call stack across nested interpreted calls. The
// existing stackful runner still hands control back to the serial scheduler.
func (i *Interpreter) scheduleFutureTask(task ProcTask, env *runtime.Environment) *runtime.FutureValue {
	if _, serial := i.executor.(*SerialExecutor); serial {
		return i.RunCompiledFuture(env, func(taskEnv *runtime.Environment) (runtime.Value, error) {
			payload := payloadFromState(i.runtimeDataFromEnv(taskEnv))
			return task(contextWithPayload(context.Background(), payload))
		})
	}
	return i.executor.RunFuture(task)
}

// A resumed native operation retries the same registered waiter. It must not
// unwind interpreted function frames owned by a stack-preserving serial task.
func resumeStackfulYield(payload *asyncContextPayload) bool {
	if payload == nil || !payload.compiled || payload.compiledYield == nil || payload.compiledResume == nil {
		return false
	}
	payload.compiledYield <- compiledYield{}
	<-payload.compiledResume
	return true
}

// waitFutureInTask parks a serial task until future settles, the way a
// blocked channel operation parks: the worker is released so the awaited task,
// and any task it depends on, can run. It returns false when the waiting task
// is cancelled first. A payload without a stackful goroutine cannot park and
// returns true; its caller then blocks in future.Await.
//
// The task always parks at least once after registering its awaiter, and the
// awaiter never clears awaitBlocked, so the awaiter's single requeue is the
// one that resumes the task even when the future settles before the park.
func waitFutureInTask(payload *asyncContextPayload, future *runtime.FutureValue) bool {
	if future.Status() != runtime.FuturePending || payload == nil || payload.resume == nil ||
		!payload.compiled || payload.compiledYield == nil || payload.compiledResume == nil {
		return true
	}
	var settled atomic.Bool
	future.AddAwaiter(func() {
		settled.Store(true)
		payload.resume()
	})
	for {
		payload.setAwaitBlocked(true)
		payload.compiledYield <- compiledYield{}
		<-payload.compiledResume
		payload.setAwaitBlocked(false)
		if settled.Load() {
			return true
		}
		if payload.handle != nil && payload.handle.CancelRequested() {
			return false
		}
	}
}

// On a pre-emptive executor a task blocks in place while it waits for a
// pending future, but still unwinds when it is itself cancelled. It returns
// false on cancellation.
func waitFutureCancellable(payload *asyncContextPayload, future *runtime.FutureValue) bool {
	if payload == nil || payload.handle == nil || future.Status() != runtime.FuturePending {
		return true
	}
	ctx := payload.handle.Context()
	if ctx == nil {
		return true
	}
	settled := make(chan struct{})
	future.AddAwaiter(func() { close(settled) })
	select {
	case <-settled:
		return true
	case <-ctx.Done():
		return future.Status() != runtime.FuturePending
	}
}
