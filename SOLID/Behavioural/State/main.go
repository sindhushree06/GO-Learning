package main

import "fmt"

// 1. State interface
type PaymentState interface {
	Process(payment *Payment)
	Succeed(payment *Payment)
	Fail(payment *Payment)
}

// 2. Payment struct
type Payment struct {
	state PaymentState
}

// 3. Payment methods delegate to the current state
func (p *Payment) Process() {
	p.state.Process(p)
}

func (p *Payment) Succeed() {
	p.state.Succeed(p)
}

func (p *Payment) Fail() {
	p.state.Fail(p)
}

// Change the current state
func (p *Payment) SetState(state PaymentState) {
	p.state = state
}

// 4. Pending state
type PendingState struct{}

func (s *PendingState) Process(p *Payment) {
	fmt.Println("Payment processing started")
	p.SetState(&ProcessingState{})
}

func (s *PendingState) Succeed(p *Payment) {
	fmt.Println("Cannot complete payment before processing")
}

func (s *PendingState) Fail(p *Payment) {
	fmt.Println("Cannot fail payment before processing")
}

// 5. Processing state
type ProcessingState struct{}

func (s *ProcessingState) Process(p *Payment) {
	fmt.Println("Payment is already processing")
}

func (s *ProcessingState) Succeed(p *Payment) {
	fmt.Println("Payment successful")
	p.SetState(&SuccessState{})
}

func (s *ProcessingState) Fail(p *Payment) {
	fmt.Println("Payment failed")
	p.SetState(&FailedState{})
}

// 6. Success state
type SuccessState struct{}

func (s *SuccessState) Process(p *Payment) {
	fmt.Println("Payment already completed")
}

func (s *SuccessState) Succeed(p *Payment) {
	fmt.Println("Payment is already successful")
}

func (s *SuccessState) Fail(p *Payment) {
	fmt.Println("Cannot fail a successful payment")
}

// 7. Failed state
type FailedState struct{}

func (s *FailedState) Process(p *Payment) {
	fmt.Println("Retrying payment")
	p.SetState(&ProcessingState{})
}

func (s *FailedState) Succeed(p *Payment) {
	fmt.Println("Cannot complete a failed payment without retrying")
}

func (s *FailedState) Fail(p *Payment) {
	fmt.Println("Payment has already failed")
}

// 8. Main function
func main() {
	payment := Payment{
		state: &PendingState{},
	}

	fmt.Println("--- Successful payment ---")
	payment.Process()
	payment.Succeed()
	payment.Process()

	fmt.Println("\n--- Failed payment with retry ---")
	payment2 := Payment{
		state: &PendingState{},
	}

	payment2.Process()
	payment2.Fail()
	payment2.Process()
	payment2.Succeed()
}
