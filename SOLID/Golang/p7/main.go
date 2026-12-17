package main

import (
	"fmt"
)

// 8. Panic and Recover

// Requirement:

// Create a function:

// divide(a, b int)

// If b == 0, intentionally cause a panic.

// The caller should recover from the panic and print:

// Recovered from panic

// The program must not crash.

// Concepts: panic, recover, defer.

func divide(a int, b int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("recovered", r)
		}
	}()
	if b == 0 {
		panic("can't divide by zero")
	}
}

func main() {
	divide(18, 0)
	fmt.Print("hello me")
}
