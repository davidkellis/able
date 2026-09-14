package main

type futureResult[T any] struct {
	value   T
	failure *control
}

type future[T any] struct {
	done   chan struct{}
	result futureResult[T]
}

func spawn[T any](work func() (T, *control)) *future[T] {
	handle := &future[T]{done: make(chan struct{})}
	go func() {
		handle.result.value, handle.result.failure = work()
		close(handle.done)
	}()
	return handle
}

func (handle *future[T]) value() (T, *control) {
	<-handle.done
	return handle.result.value, handle.result.failure
}

// Able's future_flush is a scheduler diagnostic, not a synchronization
// boundary. A Go goroutine becomes runnable when spawn returns.
func futureFlush() {}
