package main

import ("time"
"math")

type Vehicle struct{
	ID int
	Name string
	Category VehicleCategory
	price int
}

type VehicleCategory string

const (
	SUV VehicleCategory="suv"
	Sedan VehicleCategory="sedan"
	Hatchback VehicleCategory="Hatchback"
)

type Customer struct{
	ID int
	Name string
}

type Branch struct{
	ID int
	Vehicles []*Vehicle
}

type Booking struct{
	ID int
	VehicleID int
	CustomerID int
	BranchID int
	StartTime time.Time
	EndTime time.Time
}

type RentalSystem struct{
	Branches map[int]*Branch
	Bookings []*Booking
	Customers map[int]*Customer
	NextBookingID int
}

func NewVehicle() *RentalSystem{
	rs:=RentalSystem{
		Branches:make(map[int]*Branch),
		Bookings:[]*Booking{},
		Customers:make(map[int]*Customer),
		NextBookingID:1,
	}
}

func (b *Branch) AddVehicle(vehicle *Vehicle){
	b.Vehicles=append(b.Vehicles,vehicle)
}

func (rs *RentalSystem) AddBranch(branch *Branch) error{
	if branch==nil{
		return fmt.ErrorF("branch cannot be nil")
	}

	//check if branch already exists before adding a new branch
	if _,exists:=rs.Branches[branch.ID];exists{
		return fmt.Errorf("branch already exists")
	}

	rs.Branches=append(rs.Branches,branch)
	return nil
}

func (rs *RentalSystem) AddVehicle(branchID int,vehicle *Vehicle) error{
	branch,exists:=rs.Branches[branchID]
	if !exists{
		return fmt.Errorf("branch does not exists")
	}
	vehicleID:=vehicle.ID
	for _,branch:=rs.Branches{
		for _,vehicle:=branch.vehicles{
			if(vehicle.ID==vehicleID){
				return fmt.Errorf("vehicle with this ID already exists")
			}
		}
	}

	if !isValidCategory(category VehicleCategory){
		return fmt.Errorf("category specified is not valid")
	}
	branch.Vehicles=append(branch.Vehicles,vehicle)
	return nil

}

func (rs *RentalSystem) AddCustomer(id int,name string)error{
	customer,exists:=rs.Customers[id]
	if exists{
		return fmt.Errorf("customer already exists")
	}
	cstomer:=&Customer{
		ID:id,
		name:name,
	}
	rs.Customers=append(rs.Customers,customer)
}

func isValidCategory(category VehicleCategory) bool{
	return category==SUV || category==Sedan || category==Hatchback
}

func isOverlapping(start1 time.Time,end1 time.Time,start2 time.Time,end2 time.Time) bool{
	 return start1.Before(end2) && start2.Before(end1)
}

func (rs *RentalSstem) CreateBooking(booking *Booking){
	rs.Bookings=append(rs.Bookings,booking)
}

func VehicleFactory(id int,name string,category VehicleCategory,price int)(*Vehicle,error){
	if(id<=0){
		return nil,fmt.Errorf("invalid id")
	}

	if strings.TrimSpace(name)==""{
		return nil,fmt.Errorf("invalid name provided")
	}

	if !isValidCategory(category){
		return nil,fmt.Errorf("invalid category")
	}

	if(price<=0){
		return nil,fmt.Errorf("price can't be less than 0")
	}

 	return &Vehicle{
		ID:vehicleID,
		Name:name,
		Category:category,
		price:price,
	}
}

//we can have strategy to select the vehicle based on user inp like first available ones,least price one

type VehicleStrategy interface{
	SelectVehicle(vehicles *[]Vehicle) error
}

type FirstAvailableStrategy struct{}

func (f *FirstAvailableStrategy) SelectVehicle(vehicles []*Vehicle) *Vehicle{
	if(len(vehicles)==0){
		return nil
	}
	return vehicles[0]
}

type CheapestStrategy struct{}

func (c *CheapestStrategy) SelectVehicle(vehicles []*Vehicle) *Vehicle{
	cheapest:=vehicles[0]
	for _,vehicle:=range vehicles{
		if(vehicle.price<cheapest){
			cheapest=vehicle
		}
	}
	return cheapest
}

func (rs *RentalSystem) SelectAvailableVehicle(branchID int,category VehicleCategory,startTime time.Time,endTime time.Time)(*[]Vehicle,error){
	branch,exists:=rs.Branches[branchID]
	availableVehicles:=[]*Vehicle{}

	for _,vehicle:=branch.Vehicles{
		if(vehicle.Category==category){
			if !isVehicleAvailable(vehicle.ID,startTime,endTime){
				return nil,fmt.Errorf("vehicle not available and is already booked for this time")
			}else{
				availableVehicles=append(availableVehicles,vehicle)
			}
		}
	}
	return avialbleVehicles,nil
}

func (rs *RentalSystem) isVehicleAvailable(vehicleID int,startTime time.Time,endTime time.Time) bool{
	for _,booking:=range rs.Bookings{
		if(booking.VehicleID==vehicleID){
			if isOverlapping(booking.startTime,booking.endTime,startTime,endTime){
				return false
			}
		}
	}
	return true
}

//book the vehicle
//1.validate the customer
//2.check if the branch exists and vehicle available by category
//3.select vehicle using stratgey
//4.create a booking
//5.Store a booking

func (rs *RentalSystem) BookVehicle(customerID int,branchID int,category VehicleCategory,strategy VehicleStrategy,startTime time.Time,endTime time.Time)(*Booking,error){
	//validate the customer
	customer,exists:=rs.Customers[customerID]
	if !exists{
		return fmt.Errorf("customer does not exists")
	}

	branch,exists:=rs.Branches[branchID]

	if !exists{
		return fmt.Errorf("branch does not exists")
	}

	//select vehicle using strategy
	vehicles:=rs.SelectAvailableVehicle(branchID,category,startTime,endTime)
	if vehicles==nil{
		return nil,fmt.Errorf("vehicle not available")
	}

	vehicle:=strategy.SelectVehicle(vehicles)
	booking:=Booking{
		ID:rs.NextBookingID,
		VehicleID :vehicle.ID,
		CustomerID:customerID,
		BranchID:branchID,
		StartTime :startTime,
		EndTime:endTime,
	}

	rs.Bookings=append(rs.Bookings,booking)
	rs.NextBookingID++

	return booking,nil
}

func main(){

}