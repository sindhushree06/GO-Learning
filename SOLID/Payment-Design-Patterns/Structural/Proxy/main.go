package main

import (
	"errors"
	"fmt"
)

// PROXY
// A "middle man" object that has the SAME interface as the real object
// and controls access to it (auth, rate limit, caching).
//
// Payment example: before calling the real bank service, the proxy:
//   1. checks if the user is allowed to pay
//   2. limits how many payments a user can make (rate limit)
// The caller doesn't know it is talking to a proxy.
//
// Proxy vs Decorator: code looks similar. Proxy CONTROLS ACCESS to the object,
// Decorator ADDS NEW FEATURES to the object.

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type PaymentService interface {
	Pay(userID string, amount int64) error
}

// real object
type BankPaymentService struct{}

func (b *BankPaymentService) Pay(userID string, amount int64) error {
	fmt.Printf("bank: %s paid %s\n", userID, rupees(amount))
	return nil
}

// proxy
type PaymentProxy struct {
	real         PaymentService
	allowedUsers map[string]bool
	maxPayments  int
	paymentCount map[string]int
}

func NewPaymentProxy(real PaymentService, allowedUsers map[string]bool, maxPayments int) *PaymentProxy {
	return &PaymentProxy{
		real:         real,
		allowedUsers: allowedUsers,
		maxPayments:  maxPayments,
		paymentCount: make(map[string]int),
	}
}

func (p *PaymentProxy) Pay(userID string, amount int64) error {
	if !p.allowedUsers[userID] {
		return errors.New("access denied for " + userID)
	}
	if p.paymentCount[userID] >= p.maxPayments {
		return errors.New("rate limit reached for " + userID)
	}
	p.paymentCount[userID]++
	return p.real.Pay(userID, amount)
}

func main() {
	var service PaymentService = NewPaymentProxy(
		&BankPaymentService{},
		map[string]bool{"alice": true},
		2, // max 2 payments per user
	)

	attempts := []string{"alice", "bob", "alice", "alice"}
	for _, user := range attempts {
		if err := service.Pay(user, 100_00); err != nil {
			fmt.Println("proxy:", err)
		}
	}
}
