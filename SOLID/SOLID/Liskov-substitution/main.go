package main

import "fmt"

//child should be able to replace the parent without afecting the functionality of the program(without throwing errors,exception)

type PaymentMethod interface {
	Pay(amount float64)
}

type FreePayment struct{}

func (free FreePayment) Pay(amount float64) {
	panic("cannot process free payment")
}

// here child will be able to replace the parent
type upi struct{}

func (u upi) Pay(amount float64) {
	fmt.Println("processing payment through upi")
}
