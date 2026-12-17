package main

import (
	"errors"
	"fmt"
)

// COMMAND
// Wrap a request (action) into an object. Because it is an object,
// we can put it in a queue, RETRY it if it fails, and keep a LOG of it.
//
// Payment example: "Charge" and "Refund" are commands. A payment queue runs them,
// retries when the bank times out, and keeps an audit log of every attempt.
//
// Note: we do NOT "undo" a payment. Once money is charged, the only way back
// is a new Refund. That's why the useful features here are queue + retry + log.
//
// Interview tip: retrying a payment is only safe if the bank call is idempotent
// (same orderID charged twice = charged once). Real gateways use an "idempotency key".

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type Command interface {
	Execute() error
	Name() string
}

// receiver: the one that actually does the work
// failuresLeft lets us pretend the bank times out a few times
type Bank struct {
	failuresLeft int
}

func (b *Bank) Charge(orderID string, amount int64) error {
	if b.failuresLeft > 0 {
		b.failuresLeft--
		return errors.New("bank timeout")
	}
	fmt.Printf("bank: charged %s for %s\n", rupees(amount), orderID)
	return nil
}

func (b *Bank) Refund(orderID string, amount int64) error {
	fmt.Printf("bank: refunded %s for %s\n", rupees(amount), orderID)
	return nil
}

type ChargeCommand struct {
	bank    *Bank
	orderID string // also works as the idempotency key
	amount  int64
}

func (c *ChargeCommand) Execute() error { return c.bank.Charge(c.orderID, c.amount) }
func (c *ChargeCommand) Name() string   { return "charge " + c.orderID }

type RefundCommand struct {
	bank    *Bank
	orderID string
	amount  int64
}

func (r *RefundCommand) Execute() error { return r.bank.Refund(r.orderID, r.amount) }
func (r *RefundCommand) Name() string   { return "refund " + r.orderID }

// invoker: stores commands, runs them with retry, keeps a log
type PaymentQueue struct {
	queue      []Command
	maxRetries int
	auditLog   []string
}

func (q *PaymentQueue) Add(c Command) {
	q.queue = append(q.queue, c)
}

func (q *PaymentQueue) Process() {
	for _, c := range q.queue {
		success := false
		for attempt := 1; attempt <= q.maxRetries; attempt++ {
			err := c.Execute()
			if err == nil {
				q.auditLog = append(q.auditLog, fmt.Sprintf("%s: success on attempt %d", c.Name(), attempt))
				success = true
				break
			}
			q.auditLog = append(q.auditLog, fmt.Sprintf("%s: attempt %d failed (%v)", c.Name(), attempt, err))
		}
		if !success {
			q.auditLog = append(q.auditLog, c.Name()+": gave up, sent to failed queue")
		}
	}
	q.queue = nil
}

func main() {
	bank := &Bank{failuresLeft: 2} // first 2 calls will time out
	q := &PaymentQueue{maxRetries: 3}

	q.Add(&ChargeCommand{bank: bank, orderID: "order_1", amount: 300_00})
	q.Add(&RefundCommand{bank: bank, orderID: "order_0", amount: 100_00})

	q.Process()

	fmt.Println("---- audit log ----")
	for _, line := range q.auditLog {
		fmt.Println(line)
	}
}
