package main

import "fmt"

// ADAPTER
// Makes two incompatible interfaces work together, like a travel plug adapter.
//
// Payment example: our app expects Pay(amount int64) with the amount in paise.
// A third-party PayPal SDK wants MakePayment("25.50", "INR"), a decimal string
// plus currency. We can't change the SDK, so we write an adapter that converts
// our call into the SDK's call.

// what our app expects (amount in paise, never float64)
type PaymentProcessor interface {
	Pay(amount int64)
}

// third party SDK (we cannot modify this)
type PayPalSDK struct{}

func (p *PayPalSDK) MakePayment(amount string, currency string) {
	fmt.Printf("paypal sdk: charged %s %s\n", amount, currency)
}

// adapter
type PayPalAdapter struct {
	sdk *PayPalSDK
}

func (a *PayPalAdapter) Pay(amount int64) {
	// convert 2550 paise -> "25.50"
	decimal := fmt.Sprintf("%d.%02d", amount/100, amount%100)
	a.sdk.MakePayment(decimal, "INR")
}

func Checkout(p PaymentProcessor, amount int64) {
	p.Pay(amount)
}

func main() {
	adapter := &PayPalAdapter{sdk: &PayPalSDK{}}
	Checkout(adapter, 25_50)
}
