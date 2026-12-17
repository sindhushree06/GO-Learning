package main

import (
	"errors"
	"fmt"
	"math"
)

// ELEVATOR SYSTEM (Low Level Design)
//
// Requirements:
//   - one building, N floors, M elevators
//   - hall buttons: on each floor a person presses UP or DOWN
//   - car buttons: inside the elevator a person presses a destination floor
//   - controller decides WHICH elevator answers a hall call
//   - each elevator keeps moving in one direction while it has stops ahead,
//     then turns around (the LOOK algorithm, like a disk head)
//
// Simulation is tick based: every Step() each elevator moves one floor
// or stops at the current floor. This keeps it simple and testable.
//
// Design patterns used:
//   - Strategy: how to pick an elevator for a hall call (swappable)
//   - Observer: display panels get notified when an elevator moves
//   - Facade:   ElevatorController is the only thing the outside world talks to

// ===================== enums =====================

type Direction int

const (
	Idle Direction = iota
	Up
	Down
)

func (d Direction) String() string {
	switch d {
	case Up:
		return "UP"
	case Down:
		return "DOWN"
	}
	return "IDLE"
}

type RequestType int

const (
	PickupUp    RequestType = iota // hall button UP pressed on a floor
	PickupDown                     // hall button DOWN pressed on a floor
	Destination                    // floor button pressed inside the elevator
)

// Request is comparable, so we can use it as a map key (a set of stops)
type Request struct {
	Floor int
	Type  RequestType
}

// ===================== observer =====================

type ElevatorObserver interface {
	OnFloorChange(elevatorID, floor int, dir Direction)
}

type DisplayPanel struct{}

func (d *DisplayPanel) OnFloorChange(elevatorID, floor int, dir Direction) {
	fmt.Printf("  [display] elevator %d at floor %d going %s\n", elevatorID, floor, dir)
}

// ===================== elevator =====================

type Elevator struct {
	ID           int
	CurrentFloor int
	Direction    Direction
	requests     map[Request]bool
	observers    []ElevatorObserver
}

func NewElevator(id int) *Elevator {
	return &Elevator{ID: id, Direction: Idle, requests: make(map[Request]bool)}
}

func (e *Elevator) AddObserver(o ElevatorObserver) {
	e.observers = append(e.observers, o)
}

func (e *Elevator) AddRequest(r Request) {
	e.requests[r] = true
}

func (e *Elevator) PendingRequests() int {
	return len(e.requests)
}

// Step moves the elevator one floor, or stops at the current floor
func (e *Elevator) Step() {
	if len(e.requests) == 0 {
		e.Direction = Idle
		return
	}

	if e.shouldStopHere() {
		e.openDoors()
		return
	}

	// keep going the same way while there are stops ahead, otherwise turn around
	if e.Direction == Idle || !e.hasRequestsAhead(e.Direction) {
		if e.hasRequestsAhead(Up) {
			e.Direction = Up
		} else {
			e.Direction = Down
		}
	}

	if e.Direction == Up {
		e.CurrentFloor++
	} else {
		e.CurrentFloor--
	}
	e.notify()
}

func (e *Elevator) hasRequestsAhead(dir Direction) bool {
	for r := range e.requests {
		if dir == Up && r.Floor > e.CurrentFloor {
			return true
		}
		if dir == Down && r.Floor < e.CurrentFloor {
			return true
		}
	}
	return false
}

// canServe decides if we stop for this request at the current floor.
// We don't pick up someone going DOWN while we are going UP,
// unless this is the last stop before turning around.
func (e *Elevator) canServe(r Request) bool {
	switch {
	case r.Floor != e.CurrentFloor:
		return false
	case r.Type == Destination:
		return true
	case e.Direction == Idle:
		return true
	case !e.hasRequestsAhead(e.Direction):
		return true // turning around here anyway
	case r.Type == PickupUp:
		return e.Direction == Up
	default:
		return e.Direction == Down
	}
}

func (e *Elevator) shouldStopHere() bool {
	for r := range e.requests {
		if e.canServe(r) {
			return true
		}
	}
	return false
}

func (e *Elevator) openDoors() {
	for r := range e.requests {
		if e.canServe(r) {
			delete(e.requests, r)
		}
	}
	fmt.Printf("  elevator %d: doors open at floor %d\n", e.ID, e.CurrentFloor)
}

func (e *Elevator) notify() {
	for _, o := range e.observers {
		o.OnFloorChange(e.ID, e.CurrentFloor, e.Direction)
	}
}

// ===================== strategy =====================

type ElevatorSelectionStrategy interface {
	SelectElevator(elevators []*Elevator, floor int, dir Direction) *Elevator
}

// NearestElevatorStrategy picks the closest elevator that is idle
// or already moving towards the floor in the same direction.
type NearestElevatorStrategy struct{}

// an elevator moving away has to finish its trip first, so make it expensive
const busyPenalty = 1000

func (s *NearestElevatorStrategy) SelectElevator(elevators []*Elevator, floor int, dir Direction) *Elevator {
	var best *Elevator
	bestCost := math.MaxInt

	for _, e := range elevators {
		cost := s.cost(e, floor, dir)
		// on a tie, pick the elevator with less work
		if cost < bestCost || (cost == bestCost && e.PendingRequests() < best.PendingRequests()) {
			best = e
			bestCost = cost
		}
	}
	return best
}

func (s *NearestElevatorStrategy) cost(e *Elevator, floor int, dir Direction) int {
	distance := abs(e.CurrentFloor - floor)
	switch {
	case e.Direction == Idle:
		return distance
	case e.Direction == Up && dir == Up && floor >= e.CurrentFloor:
		return distance // on the way
	case e.Direction == Down && dir == Down && floor <= e.CurrentFloor:
		return distance // on the way
	default:
		return distance + busyPenalty
	}
}

// LeastBusyStrategy picks the elevator with the fewest pending stops.
// Shows that the controller can swap strategies without changing its code.
type LeastBusyStrategy struct{}

func (s *LeastBusyStrategy) SelectElevator(elevators []*Elevator, floor int, dir Direction) *Elevator {
	best := elevators[0]
	for _, e := range elevators[1:] {
		if e.PendingRequests() < best.PendingRequests() {
			best = e
		}
	}
	return best
}

// ===================== controller (facade) =====================

type ElevatorController struct {
	elevators []*Elevator
	minFloor  int
	maxFloor  int
	strategy  ElevatorSelectionStrategy
}

func NewElevatorController(numElevators, numFloors int, strategy ElevatorSelectionStrategy) *ElevatorController {
	c := &ElevatorController{minFloor: 0, maxFloor: numFloors - 1, strategy: strategy}
	for i := 1; i <= numElevators; i++ {
		c.elevators = append(c.elevators, NewElevator(i))
	}
	return c
}

func (c *ElevatorController) SetStrategy(s ElevatorSelectionStrategy) {
	c.strategy = s
}

func (c *ElevatorController) AddObserver(o ElevatorObserver) {
	for _, e := range c.elevators {
		e.AddObserver(o)
	}
}

// RequestElevator is the hall button outside the elevator
func (c *ElevatorController) RequestElevator(floor int, dir Direction) error {
	if err := c.validateFloor(floor); err != nil {
		return err
	}
	if dir == Idle {
		return errors.New("direction must be UP or DOWN")
	}

	e := c.strategy.SelectElevator(c.elevators, floor, dir)
	reqType := PickupUp
	if dir == Down {
		reqType = PickupDown
	}
	e.AddRequest(Request{Floor: floor, Type: reqType})
	fmt.Printf("hall call: floor %d %s -> assigned elevator %d\n", floor, dir, e.ID)
	return nil
}

// SelectFloor is the floor button inside an elevator
func (c *ElevatorController) SelectFloor(elevatorID, floor int) error {
	if err := c.validateFloor(floor); err != nil {
		return err
	}
	if elevatorID < 1 || elevatorID > len(c.elevators) {
		return fmt.Errorf("elevator %d does not exist", elevatorID)
	}

	c.elevators[elevatorID-1].AddRequest(Request{Floor: floor, Type: Destination})
	fmt.Printf("inside elevator %d: pressed floor %d\n", elevatorID, floor)
	return nil
}

// Step moves the whole system forward by one tick
func (c *ElevatorController) Step() {
	for _, e := range c.elevators {
		e.Step()
	}
}

func (c *ElevatorController) validateFloor(floor int) error {
	if floor < c.minFloor || floor > c.maxFloor {
		return fmt.Errorf("floor %d does not exist", floor)
	}
	return nil
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// ===================== simulation =====================

func main() {
	controller := NewElevatorController(2, 10, &NearestElevatorStrategy{})
	controller.AddObserver(&DisplayPanel{})

	// two people press hall buttons at the start
	controller.RequestElevator(5, Up)   // floor 5, wants to go up
	controller.RequestElevator(3, Down) // floor 3, wants to go down

	for tick := 1; tick <= 12; tick++ {
		fmt.Printf("--- tick %d ---\n", tick)

		// people get in and press their destination
		if tick == 5 {
			controller.SelectFloor(2, 0) // person picked up at floor 3 goes to 0
		}
		if tick == 7 {
			controller.SelectFloor(1, 8) // person picked up at floor 5 goes to 8
		}

		controller.Step()
	}

	// invalid input is rejected
	if err := controller.RequestElevator(15, Up); err != nil {
		fmt.Println("error:", err)
	}
}
