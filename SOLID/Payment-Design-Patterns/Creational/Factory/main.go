package main

import "fmt"

// FACTORY
// A function decides WHICH object to create based on input.
// The caller does not use "new UPI / new Card" directly, it just asks the factory.
//
// Payment example: user selects "upi" or "card", factory returns the right payment object.

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type Payment interface {
	Pay(amount int64)
}

type UPIPayment struct{}

func (u *UPIPayment) Pay(amount int64) {
	fmt.Printf("paid %s using UPI\n", rupees(amount))
}

type CardPayment struct{}

func (c *CardPayment) Pay(amount int64) {
	fmt.Printf("paid %s using Card\n", rupees(amount))
}

// the factory
func NewPayment(method string) (Payment, error) {
	switch method {
	case "upi":
		return &UPIPayment{}, nil
	case "card":
		return &CardPayment{}, nil
	default:
		return nil, fmt.Errorf("unknown payment method: %s", method)
	}
}

func main() {
	p, err := NewPayment("upi")
	if err != nil {
		fmt.Println(err)
		return
	}
	p.Pay(500_00)
}
