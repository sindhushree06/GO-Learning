package main

import "fmt"

// Requirement:

// Create:

// One producer goroutine.
// One consumer goroutine.
// One channel.

// Producer should send numbers:

// 1, 2, 3, 4, 5

// Consumer should receive and print:

// Received: 1
// Received: 2
// ...

// After sending all numbers, the producer should close the channel.

// The consumer should stop when the channel is closed.

// Concepts: close(), ranging over channels.

func produce(ch chan int) {
	for i := 1; i <= 5; i++ {
		ch <- i
	}
	close(ch)
}

func consume(ch chan int) {
	for x := range ch {
		fmt.Println(x)
	}
}

func main() {
	ch := make(chan int)
	go produce(ch)
	consume(ch)
}
