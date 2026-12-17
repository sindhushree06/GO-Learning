package main

import "fmt"

type Pay interface {
	pay(amount float32)
}

type razorPaySDK struct{}

func (r *razorPaySDK) makePayment(amount float32) {
	fmt.Println("paid through razorpay")
}

// this is razorpay adapter
type RazorpayAdapter struct {
	razorpay *razorPaySDK
}

func (r *RazorpayAdapter) pay(amount float32) {
	r.razorpay.makePayment(amount)
}

func main() {
	razorpay := RazorpayAdapter{}

	razorpay.pay(3232)
}
