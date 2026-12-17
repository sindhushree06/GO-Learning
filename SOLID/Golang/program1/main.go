package main

import (
	"fmt"
	"sync"
)

//Write a program that starts 2 goroutines. Each goroutine should print its ID.

//Requirements:

//Use sync.WaitGroup
//main() should wait for all goroutines to finish.

func func1(id int, wg *sync.WaitGroup) {
	wg.Done()
	fmt.Println(id)
}

func func2(id int, wg *sync.WaitGroup) {
	wg.Done()
	fmt.Println(id)
}

func main() {
	wg := sync.WaitGroup{}
	wg.Add(2)
	go func1(1, &wg)
	go func2(2, &wg)
	wg.Wait()

}
