package main

import "fmt"

//hide the complexity

// PlaseOrder{
//hides the complexity
// 	check inventory
// 	make the payment
// 	order placed
// 	reserve in inventory
// 	send notification
// }

//we will just write PlaceOrder and do not need to know the complexity inside that

type inventoryService struct{}

func (i *inventoryService) CheckStock() bool {
	fmt.Println("checking stock")
	//check invenotory
	return true
}

func (i *inventoryService) UpdateStock() bool {
	fmt.Println("updating the stock")
	//update the stock
	return true
}

type paymentService struct{}

func (pay *paymentService) Pay(amount float32) bool {
	fmt.Println("pay the amount")
	//pay the amount
	return true
}

type notificationService struct{}

func (n *notificationService) sendNotification() bool {
	fmt.Println("sending notification")
	//send notification
	return true
}

type OrderFascade struct {
	inventoryService    *inventoryService
	paymentService      *paymentService
	notificationService *notificationService
}

func (o *OrderFascade) PlaceOrder() {
	o.inventoryService.CheckStock()
	o.paymentService.Pay(2323)
	o.inventoryService.UpdateStock()
	o.notificationService.sendNotification()
}

func newFascade() *OrderFascade {
	return &OrderFascade{
		inventoryService:    &inventoryService{},
		paymentService:      &paymentService{},
		notificationService: &notificationService{},
	}
}

func main() {
	fascade := newFascade()
	fascade.PlaceOrder()
}
