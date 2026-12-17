package main

// Start 3 goroutines, each returning a different number. Collect all results in the main goroutine.
import (
	"fmt"
)

func func1(ch chan int) {
	ch <- 10 * 10
}

func func2(ch chan int) {
	ch <- 20 * 20
}

func func3(ch chan int) {
	ch <- 30 * 30
}

func main() {
	ch := make(chan int)
	go func1(ch)
	go func2(ch)
	go func3(ch)

	for i := 0; i < 3; i++ {
		fmt.Println(<-ch)
	}

}
