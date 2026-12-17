package main

import (
	"fmt"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type VehicleType string

const (
	Car   VehicleType = "Car"
	Bike  VehicleType = "Bike"
	Truck VehicleType = "Truck"
)

type Vehicle struct {
	Number string
	Type   VehicleType
}

type ParkingSpot struct {
	ID          int
	VehicleType VehicleType
	Vehicle     *Vehicle
	isOccupied  bool
}

func (p *ParkingSpot) Park(v *Vehicle) bool {
	if p.isOccupied || p.VehicleType != v.Type {
		return true
	}
	p.isOccupied = true
	p.Vehicle = v
	return true
}

func (p *ParkingSpot) Remove() bool {
	if !p.isOccupied {
		return false
	}
	p.isOccupied = false
	p.Vehicle = nil

	return true
}

type ParkingFloor struct {
	ID    int
	spots []*ParkingSpot
}

func (p *ParkingFloor) findAvailableSpot(v *Vehicle) *ParkingSpot {
	for _, spot := range p.spots {
		if !spot.isOccupied && spot.VehicleType == v.Type {
			return spot
		}
	}
	return nil
}

type Ticket struct {
	ID      primitive.ObjectID
	spot    *ParkingSpot
	time    time.Time
	Vehicle *Vehicle
}

type ParkingLot struct {
	ID      int
	floors  []*ParkingFloor
	tickets map[primitive.ObjectID]*Ticket
	mu      sync.Mutex
}

func (p *ParkingLot) parkVehicle(v *Vehicle) (*Ticket, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	//check if vehicle is already parked
	for _, ticket := range p.tickets {
		if ticket.Vehicle.Number == v.Number {
			return nil, fmt.Errorf("vehicle already parked")
		}
	}
	for _, floor := range p.floors {
		spot := floor.findAvailableSpot(v)
		if spot != nil {
			if !spot.Park(v) {
				continue
			}

			ticketID := primitive.NewObjectID()

			ticket := &Ticket{
				ID:      ticketID,
				spot:    spot,
				time:    time.Now(),
				Vehicle: v,
			}
			p.tickets[ticketID] = ticket
			fmt.Println("Vehicle parked successfully")
			return ticket, nil
		}
	}
	return nil, fmt.Errorf("no parking spot available")
}

func (p *ParkingLot) RemoveVehicle(ticketID primitive.ObjectID) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	ticket, exists := p.tickets[ticketID]
	if !exists {
		return fmt.Errorf("ticket does not exist")
	}
	if !ticket.spot.Remove() {
		return fmt.Errorf("parking spot is already empty")
	}

	duration := time.Since(ticket.time)
	fmt.Println("Vehicle removed successfully")
	fmt.Println("Parking duration:", duration)

	delete(p.tickets, ticketID)
	return nil
}

func main() {
	spot1 := &ParkingSpot{
		ID:          1,
		VehicleType: Bike,
	}

	spot2 := &ParkingSpot{
		ID:          2,
		VehicleType: Car,
	}

	floor1 := &ParkingFloor{
		ID:    1,
		spots: []*ParkingSpot{spot1, spot2},
	}

	parkingLot := &ParkingLot{
		ID:      1,
		floors:  []*ParkingFloor{floor1},
		tickets: make(map[primitive.ObjectID]*Ticket),
	}

	car := &Vehicle{
		Number: "KA01AB1234",
		Type:   Car,
	}

	bike := &Vehicle{
		Number: "KA02CD5678",
		Type:   Bike,
	}
	carTicket, err := parkingLot.parkVehicle(car)

	if err != nil {
		fmt.Println(err)
		return
	}

	// Park bike.
	bikeTicket, err := parkingLot.parkVehicle(bike)

	if err != nil {
		fmt.Println(err)
		return
	}

	err = parkingLot.RemoveVehicle(carTicket.ID)

	if err != nil {
		fmt.Println(err)
		return
	}

	// Remove bike.
	err = parkingLot.RemoveVehicle(bikeTicket.ID)

	if err != nil {
		fmt.Println(err)
		return
	}
}
