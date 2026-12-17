package main

import "fmt"

//keep interfaces small and specific instead of large and generic
//clients should not be forced to depend on interfaces they do not use

type PaymentMethod interface {
	Process(amount float64)
	Refund(amount float64)
	SaveCard()
}

// for card
type card struct{}

func (c card) Process(amount float64) {
	fmt.Println("processing the payment through card")
}

func (c card) Refund(amount float64) {
	fmt.Println("refund to card")
}

func (c card) SaveCard() {
	fmt.Println("saving card details")
}

// for upi(upi is forced to implemnt SaveCard method which it does not use, this violates the interface segregation principle)
type upi struct{}

func (u upi) Process(amount float64) {
	fmt.Println("processing the payment through upi")
}

func (u upi) Refund(amount float64) {
	fmt.Println("refund to upi")
}

func (u upi) SaveCard() {
	panic("cannot save card for upi")
}

// so split the interface into smaller interfaces
type Payment interface {
	Process(amount float64)
}

type Refundable interface {
	Refund(amount float64)
}

type CardSaver interface {
	SaveCard()
}

//now upi will only implement the payment,Refundable and not CardSaver interface, and card will implement all the three interfaces
