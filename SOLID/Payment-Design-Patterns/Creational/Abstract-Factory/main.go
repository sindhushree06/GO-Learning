package main

import "fmt"

// ABSTRACT FACTORY
// A "factory of factories". It creates a FAMILY of related objects together.
//
// Payment example: each provider (Stripe, Razorpay) gives us 2 related objects:
//   - a Payment processor
//   - a Refund processor
// We pick the provider once, and get both objects from the same family.
// (You never want to pay with Stripe and refund with Razorpay.)
//
// Difference from Factory: Factory creates ONE object, Abstract Factory creates a GROUP.

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type Payment interface {
	Pay(amount int64)
}

type Refund interface {
	Refund(amount int64)
}

// abstract factory
type PaymentProviderFactory interface {
	CreatePayment() Payment
	CreateRefund() Refund
}

// ----- Stripe family -----
type StripePayment struct{}

func (s *StripePayment) Pay(amount int64) { fmt.Printf("stripe: paid %s\n", rupees(amount)) }

type StripeRefund struct{}

func (s *StripeRefund) Refund(amount int64) { fmt.Printf("stripe: refunded %s\n", rupees(amount)) }

type StripeFactory struct{}

func (f *StripeFactory) CreatePayment() Payment { return &StripePayment{} }
func (f *StripeFactory) CreateRefund() Refund   { return &StripeRefund{} }

// ----- Razorpay family -----
type RazorpayPayment struct{}

func (r *RazorpayPayment) Pay(amount int64) { fmt.Printf("razorpay: paid %s\n", rupees(amount)) }

type RazorpayRefund struct{}

func (r *RazorpayRefund) Refund(amount int64) { fmt.Printf("razorpay: refunded %s\n", rupees(amount)) }

type RazorpayFactory struct{}

func (f *RazorpayFactory) CreatePayment() Payment { return &RazorpayPayment{} }
func (f *RazorpayFactory) CreateRefund() Refund   { return &RazorpayRefund{} }

func GetProviderFactory(provider string) PaymentProviderFactory {
	if provider == "stripe" {
		return &StripeFactory{}
	}
	return &RazorpayFactory{}
}

func main() {
	factory := GetProviderFactory("stripe")

	payment := factory.CreatePayment()
	refund := factory.CreateRefund()

	payment.Pay(1000_00)
	refund.Refund(200_00)
}
