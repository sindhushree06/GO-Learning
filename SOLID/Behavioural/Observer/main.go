package main

import "fmt"

type Observer interface {
	Notify(string)
}

type Orderservice struct {
	observers []Observer
}

func (o *Orderservice) subscribe(observer Observer) {
	o.observers = append(o.observers, observer)
}

func (o *Orderservice) PlaceOrder(message string) {
	for _, observer := range o.observers {
		observer.Notify(message)
	}
}

type EmailNotification struct{}

type MobileNotification struct{}

func (e *EmailNotification) Notify(message string) {
	fmt.Println("sending email notification for", message)
}

func (e *MobileNotification) Notify(message string) {
	fmt.Println("sending mobile notification for", message)
}

func main() {
	service := Orderservice{}
	service.subscribe(&EmailNotification{})
	service.subscribe(&MobileNotification{})

	service.PlaceOrder("placed order 1")

}
