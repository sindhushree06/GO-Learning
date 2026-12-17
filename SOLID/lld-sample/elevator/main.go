package main

import (
	"fmt"
	"math"
)

type Direction int

const (
	Idle Direction = iota
	Up
	Down
)

type ElevatorState int

const (
	Stopped ElevatorState = iota
	Moving
	DoorOpen
)

type Elevator struct {
	ID           int
	CurrentFloor int
	Direction    Direction
	State        ElevatorState
	Requests     map[int]bool
}

// Add a floor request
func (e *Elevator) SelectFloor(floor int) {
	e.Requests[floor] = true

	if e.Direction == Idle {
		if floor > e.CurrentFloor {
			e.Direction = Up
		} else if floor < e.CurrentFloor {
			e.Direction = Down
		}
	}

	fmt.Printf("Elevator %d received request for floor %d\n", e.ID, floor)
}

// Move elevator one floor at a time
func (e *Elevator) Move() {
	if len(e.Requests) == 0 {
		e.Direction = Idle
		e.State = Stopped
		return
	}

	e.State = Moving

	if e.Direction == Up {
		e.CurrentFloor++
	} else if e.Direction == Down {
		e.CurrentFloor--
	}

	fmt.Printf("Elevator %d is at floor %d\n", e.ID, e.CurrentFloor)

	// Check whether the current floor is requested
	if e.Requests[e.CurrentFloor] {
		delete(e.Requests, e.CurrentFloor)

		e.State = DoorOpen
		fmt.Printf("Elevator %d: Door opened at floor %d\n",
			e.ID, e.CurrentFloor)
	}
}

// Close door
func (e *Elevator) CloseDoor() {
	e.State = Stopped
	fmt.Printf("Elevator %d: Door closed\n", e.ID)

	// Continue moving if requests are pending
	if len(e.Requests) > 0 {
		if e.Direction == Idle {
			for floor := range e.Requests {
				if floor > e.CurrentFloor {
					e.Direction = Up
				} else if floor < e.CurrentFloor {
					e.Direction = Down
				}
				break
			}
		}
	}
}

// --------------------------------
// Strategy Pattern
// --------------------------------

type ElevatorStrategy interface {
	SelectElevator(elevators []*Elevator, floor int) *Elevator
}

type NearestElevatorSelectionStrategy struct{}

func (n *NearestElevatorSelectionStrategy) SelectElevator(
	elevators []*Elevator,
	floor int,
) *Elevator {

	var selected *Elevator
	minDistance := math.MaxInt

	for _, elevator := range elevators {
		distance := int(math.Abs(float64(elevator.CurrentFloor - floor)))

		if distance < minDistance {
			minDistance = distance
			selected = elevator
		}
	}

	return selected
}

// --------------------------------
// Elevator Controller
// --------------------------------

type ElevatorController struct {
	elevators []*Elevator
	strategy  ElevatorStrategy
	minFloor  int
	maxFloor  int
}

func NewElevatorController(
	count int,
	minFloor int,
	maxFloor int,
	strategy ElevatorStrategy,
) *ElevatorController {

	controller := &ElevatorController{
		strategy: strategy,
		minFloor: minFloor,
		maxFloor: maxFloor,
	}

	for i := 1; i <= count; i++ {
		elevator := &Elevator{
			ID:           i,
			CurrentFloor: minFloor,
			Direction:    Idle,
			State:        Stopped,
			Requests:     make(map[int]bool),
		}

		controller.elevators = append(controller.elevators, elevator)
	}

	return controller
}

// External request: person waiting on a floor
func (c *ElevatorController) RequestElevator(
	floor int,
	direction Direction,
) *Elevator {

	if floor < c.minFloor || floor > c.maxFloor {
		fmt.Println("Invalid floor")
		return nil
	}

	elevator := c.strategy.SelectElevator(c.elevators, floor)

	if elevator == nil {
		fmt.Println("No elevator available")
		return nil
	}

	fmt.Printf("Elevator %d selected\n", elevator.ID)

	elevator.SelectFloor(floor)

	return elevator
}

// --------------------------------
// Main
// --------------------------------

func main() {

	strategy := &NearestElevatorSelectionStrategy{}

	controller := NewElevatorController(2, 0, 10, strategy)

	// Person waiting at floor 2
	elevator := controller.RequestElevator(2, Up)

	if elevator == nil {
		return
	}

	fmt.Println("\n--- Elevator coming to pickup floor ---")

	// Simulate movement to floor 2
	for elevator.CurrentFloor != 2 {
		elevator.Move()

		if elevator.State == DoorOpen {
			break
		}
	}

	// Passenger enters and selects floor 5
	fmt.Println("\n--- Passenger selects floor 5 ---")

	elevator.CloseDoor()
	elevator.SelectFloor(5)

	fmt.Println("\n--- Elevator moving to destination ---")

	for elevator.CurrentFloor != 5 {
		elevator.Move()

		if elevator.State == DoorOpen {
			break
		}
	}

	fmt.Println("\nElevator reached destination!")
}
