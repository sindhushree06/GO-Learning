package main

import "fmt"

// CHAIN OF RESPONSIBILITY
// A request passes through a chain of handlers one by one.
// Each handler either stops it (fails) or passes it to the next handler.
// Same idea as middleware in web frameworks.
//
// Payment example: before charging, check -> amount valid -> balance ok -> fraud check -> pay.

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type Request struct {
	Amount  int64
	Balance int64
}

type Handler interface {
	SetNext(h Handler) Handler
	Handle(r Request)
}

// base struct to avoid repeating SetNext / passing to next
type BaseHandler struct {
	next Handler
}

func (b *BaseHandler) SetNext(h Handler) Handler {
	b.next = h
	return h
}

func (b *BaseHandler) passToNext(r Request) {
	if b.next != nil {
		b.next.Handle(r)
	}
}

type AmountValidator struct{ BaseHandler }

func (a *AmountValidator) Handle(r Request) {
	if r.Amount <= 0 {
		fmt.Println("failed: invalid amount")
		return
	}
	fmt.Println("amount ok")
	a.passToNext(r)
}

type BalanceChecker struct{ BaseHandler }

func (b *BalanceChecker) Handle(r Request) {
	if r.Balance < r.Amount {
		fmt.Println("failed: insufficient balance")
		return
	}
	fmt.Println("balance ok")
	b.passToNext(r)
}

type FraudChecker struct{ BaseHandler }

func (f *FraudChecker) Handle(r Request) {
	if r.Amount > 50_000_00 {
		fmt.Println("failed: flagged as fraud")
		return
	}
	fmt.Println("fraud check ok")
	f.passToNext(r)
}

type PaymentExecutor struct{ BaseHandler }

func (p *PaymentExecutor) Handle(r Request) {
	fmt.Printf("payment of %s done\n", rupees(r.Amount))
}

func main() {
	chain := &AmountValidator{}
	chain.SetNext(&BalanceChecker{}).
		SetNext(&FraudChecker{}).
		SetNext(&PaymentExecutor{})

	chain.Handle(Request{Amount: 500_00, Balance: 1000_00})
	fmt.Println("----")
	chain.Handle(Request{Amount: 5000_00, Balance: 1000_00})
}
