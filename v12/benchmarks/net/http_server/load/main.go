// Closed-loop HTTP/1.1 load generator: <conns> keep-alive connections each
// send GET /hello and wait for the full response before the next request.
// Runs <warmup> seconds untimed, then reports requests per second over
// <seconds> seconds. Usage: load [addr conns warmup seconds]
package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

func worker(addr string, count *atomic.Int64, stop *atomic.Bool, wg *sync.WaitGroup) {
	defer wg.Done()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}
	defer conn.Close()
	reader := bufio.NewReaderSize(conn, 4096)
	request := []byte("GET /hello HTTP/1.1\r\nHost: bench\r\n\r\n")
	for !stop.Load() {
		if _, err := conn.Write(request); err != nil {
			panic(err)
		}
		length := -1
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				panic(err)
			}
			if line == "\r\n" {
				break
			}
			if len(line) > 15 && strings.EqualFold(line[:15], "content-length:") {
				length, _ = strconv.Atoi(strings.TrimSpace(line[15:]))
			}
		}
		if length < 0 {
			panic("response without Content-Length")
		}
		if _, err := io.CopyN(io.Discard, reader, int64(length)); err != nil {
			panic(err)
		}
		count.Add(1)
	}
}

func main() {
	addr, conns, warmup, seconds := "127.0.0.1:18080", 16, 5, 10
	if len(os.Args) == 5 {
		addr = os.Args[1]
		conns, _ = strconv.Atoi(os.Args[2])
		warmup, _ = strconv.Atoi(os.Args[3])
		seconds, _ = strconv.Atoi(os.Args[4])
	}
	var count atomic.Int64
	var stop atomic.Bool
	var wg sync.WaitGroup
	for i := 0; i < conns; i++ {
		wg.Add(1)
		go worker(addr, &count, &stop, &wg)
	}
	time.Sleep(time.Duration(warmup) * time.Second)
	start, before := time.Now(), count.Load()
	time.Sleep(time.Duration(seconds) * time.Second)
	done, elapsed := count.Load()-before, time.Since(start).Seconds()
	stop.Store(true)
	wg.Wait()
	fmt.Printf("%d conns: %.0f req/s\n", conns, float64(done)/elapsed)
}
