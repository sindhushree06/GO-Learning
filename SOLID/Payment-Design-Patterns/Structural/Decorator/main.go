package main

import "fmt"

type Payment interface {
	Pay(amount float64)
}

type BasicPayment struct{}

func (b *BasicPayment) Pay(amount float64) {
	fmt.Println("pay the amount", amount)
}

type LoggingDecorator struct {
	next Payment
}

func (l *LoggingDecorator) Pay(amount float64) {
	fmt.Println("logging started")
	l.next.Pay(amount)
	fmt.Println("logging completed")
}

type fraudCheckDecorator struct {
	next  Payment
	limit float64
}

func (f *fraudCheckDecorator) Pay(amount float64) {
	if amount > f.limit {
		fmt.Println("fraud detected and the amount is too lengthy")
		return
	}
	fmt.Println("no fraud detected")
	f.next.Pay(amount)
}

func main() {
	p := LoggingDecorator{
		next: &fraudCheckDecorator{
			next:  &BasicPayment{},
			limit: 12232323,
		},
	}
	p.Pay(1232)
	fmt.Println("---------")
	p.Pay(12345126123)
}
