package main

import "fmt"

// TEMPLATE METHOD
// Define the fixed STEPS of a process once. Each type fills in only the
// steps that are different.
//
// Payment example: every payment follows the same flow:
//   validate -> charge -> send receipt
// Only "charge" is different for UPI and Card.
//
// Go has no inheritance, so we pass the varying part as an interface.

// money is stored in paise (1 rupee = 100 paise) as int64, never float64
func rupees(paise int64) string {
	return fmt.Sprintf("₹%d.%02d", paise/100, paise%100)
}

type PaymentSteps interface {
	Charge(amount int64)
}

// the template: fixed order of steps
func ProcessPayment(steps PaymentSteps, amount int64) {
	validate(amount)
	steps.Charge(amount) // only this step changes
	sendReceipt(amount)
}

// common steps
func validate(amount int64) {
	fmt.Printf("validating %s\n", rupees(amount))
}

func sendReceipt(amount int64) {
	fmt.Printf("receipt sent for %s\n", rupees(amount))
}

type UPIPayment struct{}

func (u *UPIPayment) Charge(amount int64) {
	fmt.Println("charging via UPI (collect request to user's app)")
}

type CardPayment struct{}

func (c *CardPayment) Charge(amount int64) { fmt.Println("charging via Card (with OTP)") }

func main() {
	ProcessPayment(&UPIPayment{}, 100_00)
	fmt.Println("----")
	ProcessPayment(&CardPayment{}, 200_00)
}
