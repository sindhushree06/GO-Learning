package main

import "fmt"

// Start a goroutine that calculates 10 + 20 and sends the result through a channel.

func calulate(a int, b int, ch chan int) {
	sum := a + b
	ch <- sum
}

func main() {
	ch := make(chan int)
	go calulate(10, 20, ch)
	close(ch)
	fmt.Println(<-ch)
}
