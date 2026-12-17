package main

import (
	"errors"
	"fmt"
)

// COMPOSITE
// Treat a single object and a GROUP of objects in the same way.
// A group can contain other groups, so it forms a TREE.
//
// Payment example: friends split a restaurant bill.
//   Bill
//   ├── Alice's share (a group: wallet + card)
//   └── Bob's share   (single UPI payment)
// The Bill, Alice's share and a single payment all have the same Pay() method.
//
// Real-world rule: if one part fails, the parts already paid must be refunded
// (rollback), otherwise someone is charged for a bill that was never paid.

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type Payment interface {
	Pay() error
	Refund()
	Amount() int64
}

// leaf: a single payment. "fail" lets us pretend this payment gets declined.
type SinglePayment struct {
	method string
	amount int64
	fail   bool
}

func (s *SinglePayment) Pay() error {
	if s.fail {
		return fmt.Errorf("%s payment of %s declined", s.method, rupees(s.amount))
	}
	fmt.Printf("%s paid %s\n", s.method, rupees(s.amount))
	return nil
}

func (s *SinglePayment) Refund() {
	fmt.Printf("%s refunded %s\n", s.method, rupees(s.amount))
}

func (s *SinglePayment) Amount() int64 { return s.amount }

// composite: a group of payments (can hold single payments or other groups)
type GroupPayment struct {
	name  string
	parts []Payment
}

func (g *GroupPayment) Add(p Payment) {
	g.parts = append(g.parts, p)
}

func (g *GroupPayment) Pay() error {
	var paid []Payment
	for _, p := range g.parts {
		if err := p.Pay(); err != nil {
			// rollback everything this group already paid
			for _, done := range paid {
				done.Refund()
			}
			return errors.New(g.name + " failed: " + err.Error())
		}
		paid = append(paid, p)
	}
	return nil
}

func (g *GroupPayment) Refund() {
	for _, p := range g.parts {
		p.Refund()
	}
}

func (g *GroupPayment) Amount() int64 {
	var total int64
	for _, p := range g.parts {
		total += p.Amount()
	}
	return total
}

func main() {
	alice := &GroupPayment{name: "alice's share"}
	alice.Add(&SinglePayment{method: "wallet", amount: 200_00})
	alice.Add(&SinglePayment{method: "card", amount: 300_00})

	bob := &SinglePayment{method: "upi", amount: 500_00, fail: true}

	bill := &GroupPayment{name: "bill"}
	bill.Add(alice) // a group inside a group
	bill.Add(bob)

	fmt.Printf("bill total: %s\n", rupees(bill.Amount()))
	if err := bill.Pay(); err != nil {
		fmt.Println("error:", err)
	}
}
