// TCP echo throughput over loopback, matched to main.able: a server goroutine
// echoes one connection per round; a writer goroutine streams the payload in
// 64 KiB writes while the main goroutine reads the echo back.
package main

import (
	"fmt"
	"io"
	"math"
	"net"
	"sort"
	"time"
)

func serve(listener net.Listener) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		conn.(*net.TCPConn).SetNoDelay(true)
		buf := make([]byte, 65536)
		for {
			n, err := conn.Read(buf)
			if n > 0 {
				if _, werr := conn.Write(buf[:n]); werr != nil {
					panic(werr)
				}
			}
			if err == io.EOF {
				break
			}
			if err != nil {
				panic(err)
			}
		}
		conn.Close()
	}
}

func echoRound(addr string, block []byte, blocks int) float64 {
	start := time.Now()
	conn, err := net.Dial("tcp", addr)
	if err != nil {
		panic(err)
	}
	client := conn.(*net.TCPConn)
	client.SetNoDelay(true)
	done := make(chan struct{})
	go func() {
		for i := 0; i < blocks; i++ {
			if _, err := client.Write(block); err != nil {
				panic(err)
			}
		}
		client.CloseWrite()
		close(done)
	}()
	received := 0
	buf := make([]byte, 65536)
	for {
		n, err := client.Read(buf)
		received += n
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
	}
	<-done
	client.Close()
	if received != len(block)*blocks {
		panic(fmt.Sprintf("short echo: %d", received))
	}
	return time.Since(start).Seconds()
}

func main() {
	megabytes := 256
	block := make([]byte, 65536)
	for i := range block {
		block[i] = byte(i % 251)
	}
	blocks := megabytes * 16
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	go serve(listener)
	addr := listener.Addr().String()
	for i := 0; i < 3; i++ {
		echoRound(addr, block, blocks)
	}
	rates := make([]float64, 0, 7)
	for i := 0; i < 7; i++ {
		rates = append(rates, float64(megabytes)/echoRound(addr, block, blocks))
	}
	sort.Float64s(rates)
	fmt.Printf("tcp_echo %d MiB: median %d MiB/s, best %d MiB/s\n", megabytes, int64(math.Round(rates[3])), int64(math.Round(rates[6])))
	listener.Close()
}
