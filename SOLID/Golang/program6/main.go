package main

import "fmt"

// 7. defer Execution Order

// Requirement:

// Write a function containing three defer statements:

// defer → "First"
// defer → "Second"
// defer → "Third"

// Print "Function body" before returning.

// Determine the exact output.

// Then modify the function so that you understand why the output occurs in that order.

// Concept: LIFO behavior of defer.

func func1() {
	fmt.Println("FIRST")
}

func func2() {
	fmt.Println("SECOND")
}

func func3() {
	fmt.Println("THIRD")
}

func main() {
	defer func1()
	defer func2()
	defer func3()
}
