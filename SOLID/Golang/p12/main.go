package main

// 16. Mutex Counter

// Requirement:

// Create 100 goroutines.

// Each increments a shared counter.

// Use sync.Mutex.

// Expected result:

// 100

// Concepts: mutex, critical section.

import (
	"fmt"
	"sync"
)

var counter int

func increment(wg *sync.WaitGroup, mutex *sync.Mutex) {
	wg.Done()
	mutex.Lock()
	counter++
	mutex.Unlock()
}

func main() {
	counter = 0

	wg := sync.WaitGroup{}
	mutex := sync.Mutex{}

	for i := 1; i <= 100; i++ {
		wg.Add(1)
		go increment(&wg, &mutex)
	}
	wg.Wait()
	fmt.Print(counter)
}
