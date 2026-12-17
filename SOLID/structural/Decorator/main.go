package main

import (
	"fmt"
	"time"
)

// decorator is used to add new functionality to the existing object without modifying its original code
type Pay interface {
	Pay(float32)
}

type PaymentService struct{}

func (p *PaymentService) Pay(amount float32) {
	fmt.Println("do the payment")
}

type LoggingDecorator struct {
	payment Pay
}

type timingDecorator struct {
	payment Pay
}

func (l *LoggingDecorator) Pay(amount float32) {
	fmt.Println("payment started")

	l.payment.Pay(amount)

	fmt.Println("payment done")
}

func (t *timingDecorator) Pay(amount float32) {
	start := time.Now()
	t.payment.Pay(amount)
	fmt.Println("time taken is", time.Since(start))
}

func main() {
	p := &PaymentService{}
	logging := &LoggingDecorator{
		payment: p,
	}

	timing := &timingDecorator{
		payment: logging,
	}

	timing.Pay(23)
}
