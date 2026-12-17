package main

import "fmt"

type Payment interface {
	Pay(amount float64)
}

type Refund interface {
	Refund(amount float64)
}

type RazorPay struct{}

func (r *RazorPay) Pay(amount float64) {
	fmt.Println("pay through razorpay")
}

func (r *RazorPay) Refund(amount float64) {
	fmt.Println("refund through razorpay")
}

type stripe struct{}

func (r *stripe) Pay(amount float64) {
	fmt.Println("pay through stripe")
}

func (r *stripe) Refund(amount float64) {
	fmt.Println("refund through stripe")
}

type objectFactory interface {
	CreatePayment() Payment
	CreateRefund() Refund
}

type RazorPayFactory struct{}

func (r *RazorPayFactory) CreatePayment() Payment {
	return &RazorPay{}
}

func (r *RazorPayFactory) CreateRefund() Refund {
	return &RazorPay{}
}

type stripeFactory struct{}

func (r *stripeFactory) CreatePayment() Payment {
	return &stripe{}
}

func (r *stripeFactory) CreateRefund() Refund {
	return &stripe{}
}

func main() {
	payment := RazorPayFactory{}

	pay := payment.CreatePayment()
	refund := payment.CreateRefund()
	pay.Pay(243)
	refund.Refund(342)
}
