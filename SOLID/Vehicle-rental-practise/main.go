package main

import "time"

type RentalPlatform struct {
	Name      string
	Branches  []Branche
	Customers []Customer
	Bookings  []Booking
}

type Branch struct {
	ID       int
	Name     string
	Vehicles []Vehicle
}

type VehicleType string

type Vehicle struct {
	ID          int
	VehicleType VehicleType
	BranchID    int
	Price       int
}

type Customer struct {
	ID      int
	Name    string
	Email   string
	PhoneNo string
}

type Booking struct {
	ID        int
	VehicleID int
	startTime time.Time
	endTime   time.Time
	status    string //booked or cancelled
}

type Slot struct {
	ID         int
	VehicleID  int
	isOccupied bool
}
