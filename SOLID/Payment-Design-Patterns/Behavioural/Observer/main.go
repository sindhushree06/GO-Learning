package main

import "fmt"

// OBSERVER
// When one object changes, all its subscribers (observers) are notified automatically.
// Also called Pub-Sub.
//
// Payment example: when a payment succeeds, notify Email service,
// SMS service and Invoice service. The payment code doesn't need to know
// about any of them, and adding a new one doesn't change the payment code.

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type Observer interface {
	Update(orderID string, amount int64)
}

type EmailService struct{}

func (e *EmailService) Update(orderID string, amount int64) {
	fmt.Printf("email: payment of %s for %s successful\n", rupees(amount), orderID)
}

type SMSService struct{}

func (s *SMSService) Update(orderID string, amount int64) {
	fmt.Printf("sms: payment of %s for %s successful\n", rupees(amount), orderID)
}

type InvoiceService struct{}

func (i *InvoiceService) Update(orderID string, amount int64) {
	fmt.Printf("invoice generated for %s\n", orderID)
}

// subject (publisher)
type PaymentProcessor struct {
	observers []Observer
}

func (p *PaymentProcessor) Subscribe(o Observer) {
	p.observers = append(p.observers, o)
}

func (p *PaymentProcessor) notifyAll(orderID string, amount int64) {
	for _, o := range p.observers {
		o.Update(orderID, amount)
	}
}

func (p *PaymentProcessor) Pay(orderID string, amount int64) {
	fmt.Printf("processing payment for %s\n", orderID)
	p.notifyAll(orderID, amount)
}

func main() {
	processor := &PaymentProcessor{}
	processor.Subscribe(&EmailService{})
	processor.Subscribe(&SMSService{})
	processor.Subscribe(&InvoiceService{})

	processor.Pay("order_1", 750_00)
}
