package main

import (
	"errors"
	"fmt"
)

// FACADE
// Give ONE simple method that hides many complex steps behind it.
//
// Payment example: to checkout we need to validate, check balance, charge,
// and send a receipt. The client just calls checkout.PlaceOrder().

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type Validator struct{}

func (v *Validator) Validate(amount int64) bool {
	fmt.Println("validating request")
	return amount > 0
}

type Wallet struct{ balance int64 }

func (w *Wallet) HasBalance(amount int64) bool {
	fmt.Println("checking balance")
	return w.balance >= amount
}

func (w *Wallet) Debit(amount int64) {
	w.balance -= amount
	fmt.Printf("debited %s, balance left %s\n", rupees(amount), rupees(w.balance))
}

type Notifier struct{}

func (n *Notifier) SendReceipt(amount int64) {
	fmt.Printf("receipt sent for %s\n", rupees(amount))
}

// facade
type CheckoutFacade struct {
	validator *Validator
	wallet    *Wallet
	notifier  *Notifier
}

func NewCheckoutFacade() *CheckoutFacade {
	return &CheckoutFacade{
		validator: &Validator{},
		wallet:    &Wallet{balance: 1000_00},
		notifier:  &Notifier{},
	}
}

func (c *CheckoutFacade) PlaceOrder(amount int64) error {
	if !c.validator.Validate(amount) {
		return errors.New("invalid amount")
	}
	if !c.wallet.HasBalance(amount) {
		return errors.New("insufficient balance")
	}
	c.wallet.Debit(amount)
	c.notifier.SendReceipt(amount)
	return nil
}

func main() {
	checkout := NewCheckoutFacade()

	// client only calls one method
	if err := checkout.PlaceOrder(300_00); err != nil {
		fmt.Println("error:", err)
	}
	fmt.Println("----")
	if err := checkout.PlaceOrder(5000_00); err != nil {
		fmt.Println("error:", err)
	}
}
