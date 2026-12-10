package interpreter

import (
	"able/interpreter-go/pkg/runtime"
	"context"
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

// A serial task that observes a pending future parks like a blocked channel
// operation: the worker goroutine is released so the awaited task, and any
// task that must run before it settles, can make progress. It returns false
// when the observing task is cancelled while it waits.
func waitFutureStackful(payload *asyncContextPayload, future *runtime.FutureValue) bool {
	if payload == nil || payload.resume == nil {
		return true
	}
	future.AddAwaiter(func() {
		payload.setAwaitBlocked(false)
		payload.resume()
	})
	for future.Status() == runtime.FuturePending {
		if payload.handle != nil && payload.handle.CancelRequested() {
			payload.setAwaitBlocked(false)
			return false
		}
		payload.setAwaitBlocked(true)
		if !resumeStackfulYield(payload) {
			payload.setAwaitBlocked(false)
			return true
		}
	}
	payload.setAwaitBlocked(false)
	return true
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
