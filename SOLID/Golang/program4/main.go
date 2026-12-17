package main

// Create a buffered channel with capacity 3.

// Send these values:

// 10
// 20
// 30

// Then receive and print all three values.

// After that, modify the program to send a 4th value before receiving anything and observe what happens.

// Concepts: buffered vs unbuffered channels.

import "fmt"

func main() {
	ch := make(chan int, 3)

	ch <- 10
	ch <- 20
	// <-ch
	ch <- 30

	// ch <- 40

	for i := 0; i < 3; i++ {
		fmt.Println(<-ch)
	}
}
