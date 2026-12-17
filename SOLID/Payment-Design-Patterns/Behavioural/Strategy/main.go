package main

import "fmt"

// STRATEGY
// Choose an algorithm (way of doing something) at RUNTIME.
// Each algorithm is in its own struct, and we can swap them easily.
//
// Payment example: the checkout service can pay using UPI, Card or Wallet.
// We just set the strategy the user picked.

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type PaymentStrategy interface {
	Pay(amount int64)
}

type UPIStrategy struct{}

func (u *UPIStrategy) Pay(amount int64) { fmt.Printf("paid %s using UPI\n", rupees(amount)) }

type CardStrategy struct{}

func (c *CardStrategy) Pay(amount int64) { fmt.Printf("paid %s using Card\n", rupees(amount)) }

type WalletStrategy struct{}

func (w *WalletStrategy) Pay(amount int64) { fmt.Printf("paid %s using Wallet\n", rupees(amount)) }

// context
type CheckoutService struct {
	strategy PaymentStrategy
}

func (c *CheckoutService) SetStrategy(s PaymentStrategy) {
	c.strategy = s
}

func (c *CheckoutService) Checkout(amount int64) {
	c.strategy.Pay(amount)
}

func main() {
	checkout := &CheckoutService{}

	checkout.SetStrategy(&UPIStrategy{})
	checkout.Checkout(100_00)

	checkout.SetStrategy(&CardStrategy{}) // switched at runtime
	checkout.Checkout(200_00)
}
