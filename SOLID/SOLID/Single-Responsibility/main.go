package main

import "fmt"

// here one component does not have one responsibility
type PaymentService struct{}

func (p PaymentService) Process(amount float64) {
	println("processing payment")

	//db logic
	fmt.Println("saving transaction")

	//send notification
	fmt.Println("sending email or message")
}

//below also violates
//any changes that is being done to the struct will affect all the methods
//unnecessary testing of all the methods if we want to change one method

type PaymentService2 struct{}

func (p PaymentService2) Process1(amount float64) {
	println("processing payment")
}

func (t PaymentService2) Save(amount float64) {
	fmt.Println("saving transaction")
}

func (n PaymentService2) Notify(message string) {
	fmt.Println("sending notification:", message)
}

//one component should have one responsibility
//each struct has one job only

type PaymentService1 struct{}

type TransactionRepository struct{}

type NotificationService struct{}

func (p PaymentService1) Process1(amount float64) {
	println("processing payment")
}

func (t TransactionRepository) Save(amount float64) {
	fmt.Println("saving transaction")
}

func (n NotificationService) Notify(message string) {
	fmt.Println("sending notification:", message)
}
