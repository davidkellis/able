package main

import (
	"fmt"
	"os"
	"strconv"
)

func feed(requests chan int64, count int64, done chan int64) {
	for index := int64(0); index < count; index++ {
		requests <- index
	}
	done <- count
}

func work(requests, replies chan int64, count int64, done chan int64) {
	for index := int64(0); index < count; index++ {
		replies <- <-requests + 1
	}
	done <- count
}

func main() {
	count, err := strconv.ParseInt(os.Args[1], 10, 32)
	if err != nil {
		panic(err)
	}
	capacity, err := strconv.Atoi(os.Args[2])
	if err != nil {
		panic(err)
	}
	requests, replies := make(chan int64, capacity), make(chan int64, capacity)
	done := make(chan int64, 5)
	quarter := count / 4
	for range 3 {
		go work(requests, replies, quarter, done)
	}
	go work(requests, replies, count-3*quarter, done)
	go feed(requests, count, done)
	var sum int64
	for index := int64(0); index < count; index++ {
		sum += <-replies
	}
	var observed int64
	for range 5 {
		observed += <-done
	}
	fmt.Println(sum + (observed - 2*count))
}
