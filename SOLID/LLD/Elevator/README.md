# Elevator System (LLD)

Run: `go run LLD/Elevator/main.go`

## How to approach it in the interview

1. **Requirements first** (ask, don't assume)
   - N floors, M elevators
   - Hall buttons (UP / DOWN) on each floor, floor buttons inside each elevator
   - Controller assigns a hall call to one elevator
   - Out of scope: weight limit, emergency, maintenance mode (mention them, don't build them)

2. **Entities**

   | Class | Job |
   |---|---|
   | `ElevatorController` | Entry point. Validates input, picks an elevator, ticks the system |
   | `Elevator` | Current floor, direction, set of pending stops. Decides where to move next |
   | `Request` | `{Floor, Type}` where Type is PickupUp / PickupDown / Destination |
   | `Direction` | UP / DOWN / IDLE |
   | `ElevatorSelectionStrategy` | Picks which elevator answers a hall call |

3. **Movement: LOOK algorithm**
   - Keep moving in the current direction while there are stops ahead.
   - Stop at a floor if someone inside wants to get off there, or someone is waiting there **going the same direction**.
   - No stops ahead → turn around. No stops at all → IDLE.
   - Why not first-come-first-served? The elevator would go up and down for every request and waste trips.

4. **Why a set of requests (`map[Request]bool`)?**
   Pressing the same button twice must not add a duplicate stop.

## Design patterns used (and why)

- **Strategy**: `NearestElevatorStrategy` and `LeastBusyStrategy`. The dispatch logic is the part most likely to change, so it's swappable without touching the controller.
- **Observer**: `DisplayPanel` gets notified when an elevator changes floor. You could add a logger or monitoring the same way.
- **Facade**: the outside world only calls `ElevatorController` (`RequestElevator`, `SelectFloor`, `Step`).

Not used, on purpose:
- **State pattern** for Idle/Up/Down. With only 3 states and simple rules, an enum is clearer. If you add Maintenance, DoorsOpen or Emergency states with different rules, switch to the State pattern.
- **Singleton** for the controller. It's easy to say "one building = one controller," but a singleton makes testing harder. Creating it once in `main` gives the same result.

## Follow-up questions to expect

- **Concurrency**: in real life each elevator runs in its own goroutine (a `time.Ticker` loop), and button presses come from other goroutines. Then the `requests` map needs a `sync.Mutex`, or requests should be sent over a channel to each elevator.
- **Better dispatch**: account for an elevator's pending stops, not only distance.
- **Capacity**: add a weight / max-people check before accepting a pickup.
- **Peak hours**: in the morning, park idle elevators at the ground floor.
