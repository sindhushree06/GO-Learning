package main

import "fmt"

// 2. Interface

// Requirement:
// Create a Payment interface with a Pay() method. Implement it using CardPayment and UPIPayment.

// Concepts: interfaces, polymorphism.

type Payment interface {
	Pay() error
}

type cardPayment struct {
}

type UPIPayment struct {
}

func (c cardPayment) Pay() error {
	fmt.Println("implemented card payment")
	return nil
}

func (u UPIPayment) Pay() error {
	fmt.Println("paying through UPI")
	return nil
}

func makePayment(p Payment) {
	p.Pay()
}

func main() {
	card := cardPayment{}
	upi := UPIPayment{}

	makePayment(card)
	makePayment(upi)

}
