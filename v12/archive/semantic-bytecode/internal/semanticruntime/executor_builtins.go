package semanticruntime

import (
	"fmt"
	"math"
	"strings"

	"able/interpreter-go/internal/semanticabi"
)

func (executor *Executor) builtin(name string, arguments []executionValue, returnType string) (executionValue, error) {
	switch {
	case name == "string_interpolation":
		var builder strings.Builder
		for _, argument := range arguments {
			value, err := executor.formatValue(argument)
			if err != nil {
				return executionValue{}, err
			}
			builder.WriteString(value)
		}
		cell, err := executor.newString(builder.String())
		return executionCell(cell), err
	case name == "array_literal":
		return executor.newArrayFrom(arguments, len(arguments))
	case name == "__able_os_args":
		if len(arguments) != 0 {
			return executionValue{}, fmt.Errorf("semanticruntime: __able_os_args expects no arguments")
		}
		return executor.programArguments.array(executor)
	case name == "__able_String_to_builtin":
		return executor.stringToBuiltin(arguments)
	case name == "__able_String_from_builtin":
		return executor.stringFromBuiltin(arguments)
	case name == "__able_char_from_codepoint":
		return executor.charFromCodepoint(arguments)
	case name == "__able_range_inclusive":
		return executor.materializeRange(arguments, true)
	case name == "__able_range_exclusive":
		return executor.materializeRange(arguments, false)
	case strings.HasPrefix(name, "struct_literal|"):
		return executor.structLiteral(name, arguments, returnType)
	case strings.HasPrefix(name, "set_member|"):
		if len(arguments) != 2 {
			return executionValue{}, fmt.Errorf("semanticruntime: %s expects two arguments", name)
		}
		return executor.setMember(arguments[0], strings.TrimPrefix(name, "set_member|"), arguments[1])
	case strings.HasPrefix(name, "__able_array_"):
		return executor.arrayBuiltin(name, arguments)
	case strings.HasPrefix(name, "__able_index_"):
		return executor.nativeIndexBuiltin(name, arguments)
	default:
		return executionValue{}, fmt.Errorf("semanticruntime: unsupported builtin %s", name)
	}
}

func (executor *Executor) hostEffect(name string, kind EffectKind, source uint32, arguments []executionValue) (executionValue, error) {
	executor.stats.HostCrossings++
	switch name {
	case "able.host.print":
		parts := make([]string, len(arguments))
		for index, argument := range arguments {
			value, err := executor.formatValue(argument)
			if err != nil {
				return executionValue{}, err
			}
			parts[index] = value
		}
		if executor.hosts.Print != nil {
			executor.hosts.Print(strings.Join(parts, " "))
		}
		return voidValue(), nil
	case "able.math.hypot":
		if len(arguments) != 2 {
			return executionValue{}, fmt.Errorf("semanticruntime: hypot expects two arguments")
		}
		left, err := executor.cellFloat(arguments[0])
		if err != nil {
			return executionValue{}, err
		}
		right, err := executor.cellFloat(arguments[1])
		if err != nil {
			return executionValue{}, err
		}
		return floatValue(executor.hosts.Hypot(left, right)), nil
	case "fs_read_lines_prefix_text_fast":
		if kind != EffectFile {
			return executionValue{}, fmt.Errorf(
				"semanticruntime: filesystem prefix service has effect kind %d",
				kind,
			)
		}
		return executor.readLinesPrefixText(arguments)
	case "fs_split_lines_fast":
		if kind != EffectFile {
			return executionValue{}, fmt.Errorf(
				"semanticruntime: filesystem split service has effect kind %d",
				kind,
			)
		}
		return executor.splitLines(arguments)
	case "able.host.future.yield":
		if len(arguments) != 0 {
			return executionValue{}, fmt.Errorf("semanticruntime: future_yield expects no arguments")
		}
		return voidValue(), executor.effectScheduler().yield()
	case "able.host.future.cancelled":
		if len(arguments) != 0 {
			return executionValue{}, fmt.Errorf("semanticruntime: future_cancelled expects no arguments")
		}
		return executor.effectScheduler().cancelled()
	case "able.host.future.flush":
		if len(arguments) != 0 {
			return executionValue{}, fmt.Errorf("semanticruntime: future_flush expects no arguments")
		}
		return voidValue(), executor.effectScheduler().flush()
	case "able.host.future.pending_tasks":
		if len(arguments) != 0 {
			return executionValue{}, fmt.Errorf("semanticruntime: future_pending_tasks expects no arguments")
		}
		return integerValue(3, uint64(executor.effectScheduler().pendingTasks())), nil
	case "able.host.future.cancel":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Future.cancel expects a receiver")
		}
		return executor.effectScheduler().cancel(arguments[0])
	case "able.host.future.value":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Future.value expects a receiver")
		}
		return executor.effectScheduler().value(arguments[0])
	case "able.host.future.status":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Future.status expects a receiver")
		}
		return executor.effectScheduler().status(arguments[0])
	case "able.host.future.await":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: await expects one iterable")
		}
		return executor.effectScheduler().await(arguments[0])
	case "able.host.channel.new":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Channel.new expects capacity")
		}
		capacity, err := executor.cellIndex(arguments[0])
		if err != nil {
			return executionValue{}, err
		}
		return executor.effectScheduler().newChannel(capacity)
	case "able.host.channel.send":
		if len(arguments) != 2 {
			return executionValue{}, fmt.Errorf("semanticruntime: Channel.send expects receiver and value")
		}
		return executor.effectScheduler().send(arguments[0], arguments[1])
	case "able.host.channel.receive":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Channel.receive expects a receiver")
		}
		return executor.effectScheduler().receive(arguments[0])
	case "able.host.channel.try_send":
		if len(arguments) != 2 {
			return executionValue{}, fmt.Errorf("semanticruntime: Channel.try_send expects receiver and value")
		}
		return executor.effectScheduler().trySend(arguments[0], arguments[1])
	case "able.host.channel.try_receive":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Channel.try_receive expects a receiver")
		}
		return executor.effectScheduler().tryReceive(arguments[0])
	case "able.host.channel.close":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Channel.close expects a receiver")
		}
		return executor.effectScheduler().closeChannel(arguments[0])
	case "able.host.channel.is_closed":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Channel.is_closed expects a receiver")
		}
		return executor.effectScheduler().channelClosed(arguments[0])
	case "able.host.mutex.new":
		if len(arguments) != 0 {
			return executionValue{}, fmt.Errorf("semanticruntime: Mutex.new expects no arguments")
		}
		return executor.effectScheduler().newMutex()
	case "able.host.mutex.lock":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Mutex.lock expects a receiver")
		}
		return executor.effectScheduler().lock(arguments[0])
	case "able.host.mutex.unlock":
		if len(arguments) != 1 {
			return executionValue{}, fmt.Errorf("semanticruntime: Mutex.unlock expects a receiver")
		}
		return executor.effectScheduler().unlock(arguments[0])
	default:
		return executor.structuredHostEffect(name, kind, source, arguments)
	}
}

func voidValue() executionValue {
	cell, _ := executionImmediate(semanticabi.TagKindVoid, 0, 0)
	return cell
}

func floatValue(value float64) executionValue {
	cell, _ := executionImmediate(semanticabi.TagKindFloat, 2, math.Float64bits(value))
	return cell
}
