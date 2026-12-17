package main

import "fmt"

// STATE
// An object behaves differently based on its current STATE.
// Each state is its own struct, so we avoid big if-else / switch blocks.
//
// Payment example: a payment moves through states
//   Created -> Paid -> Refunded
// You can't refund a payment that isn't paid, and you can't pay twice.

type PaymentState interface {
	Pay(p *Payment)
	Refund(p *Payment)
	Name() string
}

type Payment struct {
	state PaymentState
}

func NewPayment() *Payment {
	return &Payment{state: &CreatedState{}}
}

func (p *Payment) SetState(s PaymentState) {
	fmt.Printf("state: %s -> %s\n", p.state.Name(), s.Name())
	p.state = s
}

func (p *Payment) Pay()    { p.state.Pay(p) }
func (p *Payment) Refund() { p.state.Refund(p) }

// ----- states -----
type CreatedState struct{}

func (c *CreatedState) Pay(p *Payment)    { p.SetState(&PaidState{}) }
func (c *CreatedState) Refund(p *Payment) { fmt.Println("cannot refund: not paid yet") }
func (c *CreatedState) Name() string      { return "CREATED" }

type PaidState struct{}

func (s *PaidState) Pay(p *Payment)    { fmt.Println("already paid") }
func (s *PaidState) Refund(p *Payment) { p.SetState(&RefundedState{}) }
func (s *PaidState) Name() string      { return "PAID" }

type RefundedState struct{}

func (r *RefundedState) Pay(p *Payment)    { fmt.Println("cannot pay: already refunded") }
func (r *RefundedState) Refund(p *Payment) { fmt.Println("already refunded") }
func (r *RefundedState) Name() string      { return "REFUNDED" }

func main() {
	p := NewPayment()

	p.Refund() // not allowed
	p.Pay()
	p.Pay() // not allowed
	p.Refund()
	p.Pay() // not allowed
}
