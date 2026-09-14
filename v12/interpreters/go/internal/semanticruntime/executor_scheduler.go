package semanticruntime

import (
	"fmt"

	"able/interpreter-go/internal/semanticabi"
)

type semanticFutureStatus uint8

const (
	semanticFuturePending semanticFutureStatus = iota
	semanticFutureResolved
	semanticFutureCancelled
	semanticFutureFailed
)

type semanticFuture struct {
	id              semanticabi.ObjectID
	code            *executableCode
	arguments       []semanticabi.Cell
	status          semanticFutureStatus
	running         bool
	cancelRequested bool
	result          semanticabi.Cell
	failure         error
}

type semanticChannel struct {
	id       semanticabi.ObjectID
	capacity int
	values   []semanticabi.Cell
	closed   bool
}

type semanticMutex struct {
	id     semanticabi.ObjectID
	locked bool
	owner  semanticabi.ObjectID
}

type semanticScheduler struct {
	executor *Executor
	futures  map[semanticabi.ObjectID]*semanticFuture
	channels map[semanticabi.ObjectID]*semanticChannel
	mutexes  map[semanticabi.ObjectID]*semanticMutex
	queue    []*semanticFuture
	next     int
	current  []*semanticFuture
	hosts    []semanticabi.ObjectID
}

func newSemanticScheduler(executor *Executor) *semanticScheduler {
	return &semanticScheduler{
		executor: executor,
		futures:  make(map[semanticabi.ObjectID]*semanticFuture),
		channels: make(map[semanticabi.ObjectID]*semanticChannel),
		mutexes:  make(map[semanticabi.ObjectID]*semanticMutex),
	}
}

func (scheduler *semanticScheduler) spawn(code *executableCode, arguments []executionValue) (executionValue, error) {
	if code == nil {
		return executionValue{}, fmt.Errorf("semanticruntime: spawn has no closure")
	}
	cells := make([]semanticabi.Cell, len(arguments))
	for index, argument := range arguments {
		cell, err := scheduler.executor.materializeValue(argument)
		if err != nil {
			return executionValue{}, err
		}
		cells[index] = cell
	}
	id, err := scheduler.executor.instance.Hosts().Register(
		semanticabi.TagKindFuture,
		cells...,
	)
	if err != nil {
		return executionValue{}, err
	}
	future := &semanticFuture{
		id: id, code: code, arguments: cells, status: semanticFuturePending,
	}
	scheduler.futures[id] = future
	scheduler.queue = append(scheduler.queue, future)
	scheduler.hosts = append(scheduler.hosts, id)
	cell, err := scheduler.executor.instance.Hosts().Cell(semanticabi.TagKindFuture, id)
	return executionCell(cell), err
}

func (scheduler *semanticScheduler) future(value executionValue) (*semanticFuture, error) {
	if value.tag() != semanticabi.TagKindFuture {
		return nil, fmt.Errorf("semanticruntime: value is not a Future")
	}
	id := semanticabi.ObjectID(value.payload())
	future := scheduler.futures[id]
	if future == nil {
		return nil, fmt.Errorf("semanticruntime: unknown Future %d:%d", id.Index(), id.Generation())
	}
	return future, nil
}

func (scheduler *semanticScheduler) drive(future *semanticFuture) error {
	if future.status != semanticFuturePending || future.running {
		return nil
	}
	if future.cancelRequested {
		future.status = semanticFutureCancelled
		return scheduler.retainFuture(future)
	}
	future.running = true
	scheduler.current = append(scheduler.current, future)
	result, err := scheduler.executor.runCode(
		future.code,
		executionCells(future.arguments),
		nil,
	)
	scheduler.current = scheduler.current[:len(scheduler.current)-1]
	future.running = false
	switch {
	case future.cancelRequested:
		future.status = semanticFutureCancelled
	case err != nil:
		future.status = semanticFutureFailed
		future.failure = err
	default:
		cell, materializeErr := scheduler.executor.materializeValue(result)
		if materializeErr != nil {
			future.status = semanticFutureFailed
			future.failure = materializeErr
		} else {
			future.status = semanticFutureResolved
			future.result = cell
		}
	}
	return scheduler.retainFuture(future)
}

func (scheduler *semanticScheduler) retainFuture(future *semanticFuture) error {
	if future.status == semanticFutureResolved {
		return scheduler.executor.instance.Hosts().Update(future.id, future.result)
	}
	return scheduler.executor.instance.Hosts().Update(future.id)
}

func (scheduler *semanticScheduler) runOne() (bool, error) {
	for scheduler.next < len(scheduler.queue) {
		future := scheduler.queue[scheduler.next]
		scheduler.next++
		if future.status != semanticFuturePending || future.running {
			continue
		}
		return true, scheduler.drive(future)
	}
	return false, nil
}

func (scheduler *semanticScheduler) flush() error {
	for {
		ran, err := scheduler.runOne()
		if err != nil {
			return err
		}
		if !ran {
			return nil
		}
	}
}

func (scheduler *semanticScheduler) yield() error {
	if len(scheduler.current) == 0 {
		return fmt.Errorf("semanticruntime: future_yield must run inside a task")
	}
	// Nested task execution is already the cooperative handoff requested by
	// the outer task. Do not recurse again: a dependent task could otherwise
	// observe its yielding predecessor as pending on the current Go stack.
	if len(scheduler.current) > 1 {
		return nil
	}
	_, err := scheduler.runOne()
	return err
}

func (scheduler *semanticScheduler) cancelled() (executionValue, error) {
	if len(scheduler.current) == 0 {
		return executionValue{}, fmt.Errorf("semanticruntime: future_cancelled must run inside a task")
	}
	return boolValue(scheduler.current[len(scheduler.current)-1].cancelRequested), nil
}

func (scheduler *semanticScheduler) cancel(value executionValue) (executionValue, error) {
	future, err := scheduler.future(value)
	if err != nil {
		return executionValue{}, err
	}
	if future.status == semanticFuturePending {
		future.cancelRequested = true
		if !future.running {
			future.status = semanticFutureCancelled
			if err := scheduler.retainFuture(future); err != nil {
				return executionValue{}, err
			}
		}
	}
	return voidValue(), nil
}

func (scheduler *semanticScheduler) value(value executionValue) (executionValue, error) {
	future, err := scheduler.future(value)
	if err != nil {
		return executionValue{}, err
	}
	if len(scheduler.current) == 0 {
		if err := scheduler.flush(); err != nil {
			return executionValue{}, err
		}
	}
	if future.status == semanticFuturePending {
		if err := scheduler.drive(future); err != nil {
			return executionValue{}, err
		}
	}
	switch future.status {
	case semanticFutureResolved:
		return executionCell(future.result), nil
	case semanticFutureCancelled:
		return executionValue{}, fmt.Errorf("Future cancelled")
	case semanticFutureFailed:
		return executionValue{}, fmt.Errorf("Future failed: %w", future.failure)
	default:
		return executionValue{}, fmt.Errorf("Future is still pending")
	}
}

func (scheduler *semanticScheduler) status(value executionValue) (executionValue, error) {
	future, err := scheduler.future(value)
	if err != nil {
		return executionValue{}, err
	}
	name := "Pending"
	switch future.status {
	case semanticFutureResolved:
		name = "Resolved"
	case semanticFutureCancelled:
		name = "Cancelled"
	case semanticFutureFailed:
		name = "Failed"
	}
	cell, err := scheduler.executor.newTypeRef(name)
	return executionCell(cell), err
}

func (scheduler *semanticScheduler) await(value executionValue) (executionValue, error) {
	if value.tag() != semanticabi.TagKindArray {
		return executionValue{}, fmt.Errorf("semanticruntime: await expects an Array")
	}
	slot, err := scheduler.executor.instance.Heap().resolveSlot(
		semanticabi.ObjectID(value.payload()),
	)
	if err != nil {
		return executionValue{}, err
	}
	values := slot.object.Fields[0].Cells
	if len(values) == 0 {
		return executionValue{}, fmt.Errorf("semanticruntime: await requires at least one arm")
	}
	for _, cell := range values {
		future, futureErr := scheduler.future(executionCell(cell))
		if futureErr != nil {
			return executionValue{}, futureErr
		}
		if future.status != semanticFuturePending {
			return scheduler.value(executionCell(cell))
		}
	}
	return scheduler.value(executionCell(values[0]))
}

func (scheduler *semanticScheduler) newChannel(capacity int) (executionValue, error) {
	if capacity < 0 {
		return executionValue{}, fmt.Errorf("semanticruntime: negative Channel capacity")
	}
	id, err := scheduler.executor.instance.Hosts().Register(semanticabi.TagKindHostHandle)
	if err != nil {
		return executionValue{}, err
	}
	scheduler.channels[id] = &semanticChannel{id: id, capacity: capacity}
	scheduler.hosts = append(scheduler.hosts, id)
	cell, err := scheduler.executor.instance.Hosts().Cell(semanticabi.TagKindHostHandle, id)
	return executionCell(cell), err
}

func (scheduler *semanticScheduler) channel(value executionValue) (*semanticChannel, error) {
	if value.tag() != semanticabi.TagKindHostHandle {
		return nil, fmt.Errorf("semanticruntime: value is not a Channel handle")
	}
	id := semanticabi.ObjectID(value.payload())
	channel := scheduler.channels[id]
	if channel == nil {
		return nil, fmt.Errorf("semanticruntime: unknown Channel %d:%d", id.Index(), id.Generation())
	}
	return channel, nil
}

func (scheduler *semanticScheduler) send(handle, value executionValue) (executionValue, error) {
	channel, err := scheduler.channel(handle)
	if err != nil {
		return executionValue{}, err
	}
	cell, err := scheduler.executor.materializeValue(value)
	if err != nil {
		return executionValue{}, err
	}
	if channel.capacity == 0 {
		channel.values = append(channel.values, cell)
		if err := scheduler.executor.instance.Hosts().Update(channel.id, channel.values...); err != nil {
			return executionValue{}, err
		}
		for len(channel.values) != 0 {
			ran, runErr := scheduler.runOne()
			if runErr != nil {
				return executionValue{}, runErr
			}
			if !ran {
				return executionValue{}, fmt.Errorf("semanticruntime: unbuffered Channel send deadlock")
			}
		}
		return voidValue(), nil
	}
	for channel.capacity > 0 && len(channel.values) >= channel.capacity {
		ran, runErr := scheduler.runOne()
		if runErr != nil {
			return executionValue{}, runErr
		}
		if !ran {
			return executionValue{}, fmt.Errorf("semanticruntime: Channel send deadlock")
		}
	}
	channel.values = append(channel.values, cell)
	if err := scheduler.executor.instance.Hosts().Update(channel.id, channel.values...); err != nil {
		return executionValue{}, err
	}
	return voidValue(), nil
}

func (scheduler *semanticScheduler) receive(handle executionValue) (executionValue, error) {
	channel, err := scheduler.channel(handle)
	if err != nil {
		return executionValue{}, err
	}
	for len(channel.values) == 0 {
		if channel.closed {
			return nilValue(), nil
		}
		ran, runErr := scheduler.runOne()
		if runErr != nil {
			return executionValue{}, runErr
		}
		if !ran {
			return executionValue{}, fmt.Errorf("semanticruntime: Channel receive deadlock")
		}
	}
	value := channel.values[0]
	channel.values = channel.values[1:]
	if err := scheduler.executor.instance.Hosts().Update(channel.id, channel.values...); err != nil {
		return executionValue{}, err
	}
	return executionCell(value), nil
}

func (scheduler *semanticScheduler) trySend(
	handle executionValue,
	value executionValue,
) (executionValue, error) {
	channel, err := scheduler.channel(handle)
	if err != nil {
		return executionValue{}, err
	}
	if channel.closed ||
		(channel.capacity > 0 && len(channel.values) >= channel.capacity) {
		return boolValue(false), nil
	}
	cell, err := scheduler.executor.materializeValue(value)
	if err != nil {
		return executionValue{}, err
	}
	channel.values = append(channel.values, cell)
	if err := scheduler.executor.instance.Hosts().Update(
		channel.id,
		channel.values...,
	); err != nil {
		return executionValue{}, err
	}
	return boolValue(true), nil
}

func (scheduler *semanticScheduler) tryReceive(
	handle executionValue,
) (executionValue, error) {
	channel, err := scheduler.channel(handle)
	if err != nil {
		return executionValue{}, err
	}
	if len(channel.values) == 0 {
		return nilValue(), nil
	}
	value := channel.values[0]
	channel.values = channel.values[1:]
	if err := scheduler.executor.instance.Hosts().Update(
		channel.id,
		channel.values...,
	); err != nil {
		return executionValue{}, err
	}
	return executionCell(value), nil
}

func (scheduler *semanticScheduler) closeChannel(
	handle executionValue,
) (executionValue, error) {
	channel, err := scheduler.channel(handle)
	if err != nil {
		return executionValue{}, err
	}
	if channel.closed {
		return executionValue{}, fmt.Errorf(
			"semanticruntime: close of closed Channel",
		)
	}
	channel.closed = true
	return voidValue(), nil
}

func (scheduler *semanticScheduler) channelClosed(
	handle executionValue,
) (executionValue, error) {
	channel, err := scheduler.channel(handle)
	if err != nil {
		return executionValue{}, err
	}
	return boolValue(channel.closed), nil
}

func (scheduler *semanticScheduler) nextChannel(
	handle executionValue,
) (executionValue, bool, error) {
	channel, err := scheduler.channel(handle)
	if err != nil {
		return executionValue{}, false, err
	}
	for len(channel.values) == 0 {
		if channel.closed {
			return nilValue(), true, nil
		}
		ran, runErr := scheduler.runOne()
		if runErr != nil {
			return executionValue{}, false, runErr
		}
		if !ran {
			return executionValue{}, false, fmt.Errorf(
				"semanticruntime: Channel iteration deadlock",
			)
		}
	}
	value := channel.values[0]
	channel.values = channel.values[1:]
	if err := scheduler.executor.instance.Hosts().Update(
		channel.id,
		channel.values...,
	); err != nil {
		return executionValue{}, false, err
	}
	return executionCell(value), false, nil
}

func (scheduler *semanticScheduler) pendingTasks() int {
	pending := 0
	for _, future := range scheduler.queue {
		if future.status == semanticFuturePending {
			pending++
		}
	}
	return pending
}

func (scheduler *semanticScheduler) newMutex() (executionValue, error) {
	id, err := scheduler.executor.instance.Hosts().Register(semanticabi.TagKindHostHandle)
	if err != nil {
		return executionValue{}, err
	}
	scheduler.mutexes[id] = &semanticMutex{id: id}
	scheduler.hosts = append(scheduler.hosts, id)
	cell, err := scheduler.executor.instance.Hosts().Cell(semanticabi.TagKindHostHandle, id)
	return executionCell(cell), err
}

func (scheduler *semanticScheduler) mutex(value executionValue) (*semanticMutex, error) {
	if value.tag() != semanticabi.TagKindHostHandle {
		return nil, fmt.Errorf("semanticruntime: value is not a Mutex handle")
	}
	id := semanticabi.ObjectID(value.payload())
	mutex := scheduler.mutexes[id]
	if mutex == nil {
		return nil, fmt.Errorf("semanticruntime: unknown Mutex %d:%d", id.Index(), id.Generation())
	}
	return mutex, nil
}

func (scheduler *semanticScheduler) lock(value executionValue) (executionValue, error) {
	mutex, err := scheduler.mutex(value)
	if err != nil {
		return executionValue{}, err
	}
	for mutex.locked {
		ran, runErr := scheduler.runOne()
		if runErr != nil {
			return executionValue{}, runErr
		}
		if !ran {
			return executionValue{}, fmt.Errorf("semanticruntime: Mutex lock deadlock")
		}
	}
	mutex.locked = true
	if len(scheduler.current) != 0 {
		mutex.owner = scheduler.current[len(scheduler.current)-1].id
	}
	return voidValue(), nil
}

func (scheduler *semanticScheduler) unlock(value executionValue) (executionValue, error) {
	mutex, err := scheduler.mutex(value)
	if err != nil {
		return executionValue{}, err
	}
	if !mutex.locked {
		return executionValue{}, scheduler.executor.nominalRaised(
			"MutexUnlocked",
			"unlock of unlocked mutex",
		)
	}
	mutex.locked = false
	mutex.owner = 0
	return voidValue(), nil
}

func (scheduler *semanticScheduler) release() {
	for index := len(scheduler.hosts) - 1; index >= 0; index-- {
		_ = scheduler.executor.instance.Hosts().Release(scheduler.hosts[index])
	}
	clear(scheduler.futures)
	clear(scheduler.channels)
	clear(scheduler.mutexes)
	scheduler.queue = nil
	scheduler.next = 0
	scheduler.current = nil
	scheduler.hosts = nil
}
