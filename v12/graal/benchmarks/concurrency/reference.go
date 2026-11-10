package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"strconv"
	"time"
)

func stream(count int64, capacity int) int64 {
	channel := make(chan int64, capacity)
	done := make(chan struct{})
	go func() {
		for index := int64(0); index < count; index++ {
			channel <- index
		}
		close(channel)
		close(done)
	}()
	var total int64
	for index := int64(0); index < count; index++ {
		value, ok := <-channel
		if !ok {
			panic("early channel close")
		}
		total += value
	}
	<-done
	return total
}

func pipeStream(count int64) int64 {
	data := make([]byte, count)
	for index := range data {
		data[index] = byte(index % 251)
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		panic(err)
	}
	done := make(chan error, 1)
	go func() {
		left := data
		for len(left) != 0 {
			n, e := writer.Write(left)
			if e != nil {
				_ = writer.Close()
				done <- e
				return
			}
			if n == 0 {
				_ = writer.Close()
				done <- io.ErrShortWrite
				return
			}
			left = left[n:]
		}
		done <- writer.Close()
	}()
	received, readError := io.ReadAll(reader)
	closeError := reader.Close()
	writeError := <-done
	if readError != nil {
		panic(readError)
	}
	if closeError != nil {
		panic(closeError)
	}
	if writeError != nil {
		panic(writeError)
	}
	var total int64
	for _, value := range received {
		total += int64(value)
	}
	return total
}

var cleanupCount int64

func shield(value int64) int64 {
	defer func() { cleanupCount++ }()
	return value
}
func ensureCleanup(count int64) int64 {
	cleanupCount = 0
	var total int64
	for index := int64(0); index < count; index++ {
		total += shield(index)
	}
	return total + cleanupCount
}

func step(name string, count int64) int64 {
	if count < 0 {
		count = 0
	}
	switch name {
	case "channel_buffered":
		return stream(count, 128)
	case "channel_rendezvous":
		return stream(count, 0)
	case "pipe_stream":
		return pipeStream(count)
	case "ensure_cleanup":
		return ensureCleanup(count)
	default:
		panic("unknown workload")
	}
}

func main() {
	runtime.GOMAXPROCS(1)
	if len(os.Args) != 6 {
		panic("usage: reference workload count expected warmups samples")
	}
	arguments := make([]int64, 4)
	for index, text := range os.Args[2:] {
		value, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			panic(err)
		}
		arguments[index] = value
	}
	count, expected, warmups, samples := arguments[0], arguments[1], arguments[2], arguments[3]
	output := json.NewEncoder(os.Stdout)
	for sample := -warmups; sample < samples; sample++ {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		checksum := step(os.Args[1], count)
		elapsed := time.Since(start).Nanoseconds()
		runtime.ReadMemStats(&after)
		if checksum != expected {
			panic(fmt.Sprintf("checksum %d, expected %d", checksum, expected))
		}
		phase := "sample"
		if sample < 0 {
			phase = "warmup"
		}
		if err := output.Encode(map[string]any{"phase": phase, "ns": elapsed, "checksum": checksum, "allocated_bytes": after.TotalAlloc - before.TotalAlloc}); err != nil {
			panic(err)
		}
	}
}
