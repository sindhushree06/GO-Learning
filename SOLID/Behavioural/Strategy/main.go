package main

import (
	"errors"
	"fmt"
)

// strategy means choosing the algorithm at runtime
type PaymentStrategy interface {
	Pay(amount float64)
}

type PaymentService struct {
	strategy PaymentStrategy
}

type upiPayment struct{}

func (u *upiPayment) Pay(amount float64) {
	fmt.Println("payment through upi")
}

type StripePayment struct{}

func (s *StripePayment) Pay(amount float64) {
	fmt.Println("payment through stripe")
}

func (s *PaymentService) SetStrategy(strategy PaymentStrategy) *PaymentService {
	s.strategy = strategy
	return s
}

func getFactory(input string) PaymentStrategy {
	if input == "upi" {
		return &upiPayment{}
	} else if input == "stripe" {
		return &StripePayment{}
	}
	return nil
}

func (s *PaymentService) ProcessPayment(amount float64) error {
	if s.strategy == nil {
		return errors.New("strategy not set")
	}
	s.strategy.Pay(345)
	return nil
}

func main() {
	input := "upi"

	factory := getFactory(input)
	service := PaymentService{
		strategy: factory,
	}

	service.ProcessPayment(345)

}
