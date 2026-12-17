package main

import "fmt"

// Requirement:

// Create:

// sendNumbers(ch chan<- int)
// receiveNumbers(ch <-chan int)

// Sender sends 1–5.

// Receiver prints them.

// Concepts: send-only and receive-only channels.

func sendNumbers(ch chan<- int) {
	for i := 1; i <= 5; i++ {
		ch <- i
	}
}

func receiveNumbers(ch <-chan int) {
	for i := 1; i <= 5; i++ {
		fmt.Println(i)
	}
}

func main() {
	ch := make(chan int, 5)
	sendNumbers(ch)
	receiveNumbers(ch)
}
