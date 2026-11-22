package main

import (
	"fmt"
	"os"
	"strconv"
)

func worker(requests, replies chan int64, count int64, done chan int64) {
	for index := int64(0); index < count; index++ {
		replies <- <-requests + 1
	}
	done <- count
}

func ping(requests, replies chan int64, count int64) int64 {
	done := make(chan int64, 1)
	go worker(requests, replies, count, done)
	var sum int64
	for index := int64(0); index < count; index++ {
		requests <- index
		sum += <-replies
	}
	return sum + (<-done - count)
}

func queue(requests, replies chan int64, count int64) int64 {
	var sum int64
	for index := int64(0); index < count; index++ {
		requests <- index
		replies <- <-requests + 1
		sum += <-replies
	}
	return sum
}

func main() {
	count, err := strconv.ParseInt(os.Args[2], 10, 64)
	if err != nil {
		panic(err)
	}
	requests, replies := make(chan int64, 1), make(chan int64, 1)
	if os.Args[1] == "ping" {
		fmt.Println(ping(requests, replies, count))
	} else {
		fmt.Println(queue(requests, replies, count))
	}
}
