package main

import "fmt"

//we should be able to add new functionality without changing the existing code

func ProcessPayment(method string) {
	if method == "upi" {
		fmt.Println("processing payment through upi")
	} else if method == "card" {
		fmt.Println("processing payment through card")
	}
}

//Now let's say we want to add new payment method like netbanking, we will have to change the existing code(add one more else-if) which violates the open closed principle

type ProcessPayment1 interface {
	Process(method string)
}

type upi struct{}
type card struct{}

func (u upi) Process(amount float64) {
	fmt.Println("processing payment through upi")
}

func (c card) Process(amount float64) {
	fmt.Println("processing payment through card")
}

// add new payment method through wallet
type wallet struct{}

func (w wallet) Process(amount float64) {
	fmt.Println("processing payment through wallet")
}
