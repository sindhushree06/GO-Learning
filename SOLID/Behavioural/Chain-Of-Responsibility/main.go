package main

import "fmt"

type Handler interface {
	handle()
}

type AutHandler struct {
	next Handler
}

func (a *AutHandler) handle() {
	fmt.Println("authentication started")
	auth := true
	//do auth

	if !auth {
		fmt.Println("auth failed")
		return
	}

	//successfull

	if a.next != nil {
		a.next.handle()
	}
}

type ValidateHandler struct {
	next Handler
}

func (v *ValidateHandler) handle() {
	fmt.Println("validation started")

	validate := true

	if !validate {
		fmt.Println("validation failed")
		return
	}

	//on successfull

	if v.next != nil {
		v.next.handle()
	}
}

type OrderHandler struct{}

func (o *OrderHandler) handle() {
	fmt.Println("order created successfully")
}

func main() {
	orderHandler := &OrderHandler{}

	validationHandler := &ValidateHandler{
		next: orderHandler,
	}

	authHandler := &AutHandler{
		next: validationHandler,
	}

	authHandler.handle()

}
