package main

import "fmt"

// BUILDER
// Build a big object step by step instead of one huge constructor
// with many parameters.
//
// Payment example: a PaymentRequest has many optional fields
// (currency, description, customer email...). Builder lets us set only what we need.

type PaymentRequest struct {
	Amount      int64 // in paise (1 rupee = 100 paise), never float64
	Currency    string
	Method      string
	Email       string
	Description string
}

type PaymentRequestBuilder struct {
	req PaymentRequest
}

func NewPaymentRequestBuilder(amount int64) *PaymentRequestBuilder {
	// set defaults here
	return &PaymentRequestBuilder{
		req: PaymentRequest{Amount: amount, Currency: "INR", Method: "upi"},
	}
}

// each method returns the builder so we can chain calls
func (b *PaymentRequestBuilder) Currency(c string) *PaymentRequestBuilder {
	b.req.Currency = c
	return b
}

func (b *PaymentRequestBuilder) Method(m string) *PaymentRequestBuilder {
	b.req.Method = m
	return b
}

func (b *PaymentRequestBuilder) Email(e string) *PaymentRequestBuilder {
	b.req.Email = e
	return b
}

func (b *PaymentRequestBuilder) Description(d string) *PaymentRequestBuilder {
	b.req.Description = d
	return b
}

func (b *PaymentRequestBuilder) Build() PaymentRequest {
	return b.req
}

func main() {
	req := NewPaymentRequestBuilder(999_00).
		Method("card").
		Email("user@example.com").
		Description("order #42").
		Build()

	fmt.Printf("%+v\n", req)
}
