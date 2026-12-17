package main

import (
	"fmt"
	"sync"
)

// SINGLETON
// Only ONE object of a struct is created in the whole application.
// Everyone who asks for it gets the same object.
//
// Payment example: there should be only one PaymentGateway client
// (one connection, one config) shared across the app.
//
// Interview tip: in Go we use sync.Once so it is thread safe.

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type PaymentGateway struct {
	apiKey string
}

var instance *PaymentGateway
var once sync.Once

func GetPaymentGateway() *PaymentGateway {
	// once.Do runs only once, even if many goroutines call it together
	once.Do(func() {
		fmt.Println("creating payment gateway (only once)")
		instance = &PaymentGateway{apiKey: "secret-key-123"}
	})
	return instance
}

func (p *PaymentGateway) Pay(amount int64) {
	fmt.Printf("paid %s using key %s\n", rupees(amount), p.apiKey)
}

func main() {
	g1 := GetPaymentGateway()
	g2 := GetPaymentGateway()

	g1.Pay(100_00)
	g2.Pay(200_00)

	fmt.Println("same object?", g1 == g2) // true
}
