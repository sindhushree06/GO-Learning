package main

import "fmt"

// BRIDGE
// Split one big class hierarchy into TWO independent parts and connect them
// with a reference (the "bridge"). Both parts can grow separately.
//
// Payment example:
//   - Part 1: payment TYPE    -> OneTimePayment, SubscriptionPayment
//   - Part 2: payment GATEWAY -> Stripe, Razorpay
// Without bridge we need 4 structs (OneTimeStripe, OneTimeRazorpay, ...).
// With bridge we need 2 + 2, and any type can use any gateway.
// Adding a 3rd gateway = 1 new struct, not 2.

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

// part 2: implementation
type Gateway interface {
	Charge(amount int64)
}

type Stripe struct{}

func (s *Stripe) Charge(amount int64) { fmt.Printf("stripe charged %s\n", rupees(amount)) }

type Razorpay struct{}

func (r *Razorpay) Charge(amount int64) { fmt.Printf("razorpay charged %s\n", rupees(amount)) }

// part 1: abstraction (holds the bridge to Gateway)
type OneTimePayment struct {
	gateway Gateway
}

func (o *OneTimePayment) Pay(amount int64) {
	fmt.Println("one-time payment")
	o.gateway.Charge(amount)
}

type SubscriptionPayment struct {
	gateway Gateway
	months  int
}

func (s *SubscriptionPayment) Pay(monthlyFee int64) {
	for month := 1; month <= s.months; month++ {
		fmt.Printf("subscription month %d: ", month)
		s.gateway.Charge(monthlyFee)
	}
}

func main() {
	p1 := &OneTimePayment{gateway: &Stripe{}}
	p1.Pay(100_00)

	p2 := &SubscriptionPayment{gateway: &Razorpay{}, months: 3}
	p2.Pay(199_00)
}
