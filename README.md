# Parking Lot System

A comprehensive low-level design implementation of a multi-floor, multi-vehicle parking lot management system in Go, demonstrating the Strategy pattern, thread-safety, and real-world system design principles.

## Overview

This project implements a realistic parking lot management system with:

- **Multi-Floor Management**: Multiple parking floors with different spot types
- **Vehicle Type Support**: Bikes, Cars, and Trucks with different space requirements
- **Smart Spot Assignment**: Automatic assignment to nearest available spot
- **Flexible Pricing**: Pluggable fee calculation strategies
- **Thread-Safe Operations**: Safe concurrent access with mutex locks
- **Ticket System**: Entry/exit tracking with fee calculation
- **Capacity Management**: Real-time available spots tracking

## Key Features

### 1. **Vehicle Support**
- **Bike (Small)**: Smallest vehicle type, can use any spot
- **Car (Medium)**: Medium vehicle, can use medium/large spots
- **Truck (Large)**: Largest vehicle, can only use large spots

### 2. **Spot Types**
- **Small Spots**: Fit bikes only
- **Medium Spots**: Fit bikes and cars
- **Large Spots**: Fit all vehicle types

### 3. **Pricing Strategies**
The system supports multiple pricing models:

#### Hourly Pricing Strategy
```
Bike:  ₹20 per hour (minimum 1 hour)
Car:   ₹50 per hour
Truck: ₹100 per hour
```

#### Flat Rate Strategy
```
Bike:  ₹30 (flat)
Car:   ₹80 (flat)
Truck: ₹150 (flat)
```

### 4. **Ticket System**
- **Entry**: Vehicle is assigned spot, receives ticket
- **Parking Duration**: System tracks entry time
- **Exit**: Duration is calculated, fee is charged
- **Fee Calculation**: Uses pluggable strategy

## Project Structure

```
Parking lot system/
├── main.go           # Complete implementation
└── README.md         # This file
```

## Architecture Overview

### Design Patterns Used

#### 1. **Strategy Pattern** (Pricing)
```go
type FeeStrategy interface {
    Calculate(ticket *Ticket) float64
}

// Two implementations:
- HourlyFeeStrategy    // Time-based pricing
- FlatFeeStrategy      // Fixed pricing
```

Allows runtime switching of pricing without changing core logic:
```go
lot.SetFeeStrategy(NewHourlyFeeStrategy())  // Weekday
lot.SetFeeStrategy(NewFlatFeeStrategy())    // Weekend
```

#### 2. **Singleton Pattern** (Parking Lot)
```go
// Only one instance of parking lot exists
lot := GetParkingLot(name, floors, strategy)
```

#### 3. **Factory Pattern**
- `NewVehicle()`: Creates vehicle instances
- `NewParkingFloor()`: Creates floors with specified spot distribution
- `NewElevatorController()`: Creates the controller

### Class Diagram

```
┌──────────────┐
│   Vehicle    │◄────────────┐
├──────────────┤             │
│ LicensePlate │             │
│ Type         │             │
└──────────────┘             │
                             │
┌──────────────┐             │
│ ParkingSpot  │             │
├──────────────┤      ┌──────┴──────────┐
│ id           │      │                 │
│ size         │      │                 │
│ isOccupied   │      │ ┌────────────┐  │
│ vehicle ─────┼───────►│   Ticket   │  │
└──────────────┘      │ ├────────────┤  │
                      │ │ id         │  │
                      │ │ vehicle ───┼──┴──►
                      │ │ spot       │  │
                      │ │ entryTime  │  │
                      │ └────────────┘  │
                      │                 │
                      └──────┬──────────┘
                             │
                    ┌────────▼─────────┐
                    │  FeeStrategy     │
                    ├──────────────────┤
                    │ Calculate()      │◄──┐
                    └──────────────────┘   │
                             ▲              │
                    ┌────────┴────────┐    │
                    │                 │    │
        ┌───────────┴──────┐  ┌──────┴────────────┐
        │ HourlyFeeStrategy│  │  FlatFeeStrategy │
        └──────────────────┘  └──────────────────┘
```

## Data Models

### Vehicle Type
```go
type VehicleType int
const (
    BIKE  VehicleType = 0  // Fits SMALL spots
    CAR   VehicleType = 1  // Fits MEDIUM+ spots
    TRUCK VehicleType = 2  // Fits LARGE spots only
)
```

### Spot Size
```go
type SpotSize int
const (
    SMALL  SpotSize = 0  // Bikes only
    MEDIUM SpotSize = 1  // Bikes + Cars
    LARGE  SpotSize = 2  // All vehicles
)
```

### Core Types
```go
type Vehicle struct {
    LicensePlate string
    Type         VehicleType
}

type ParkingSpot struct {
    id         string      // e.g., "F1-S3" (Floor 1, Spot 3)
    size       SpotSize
    isOccupied bool
    vehicle    *Vehicle
}

type Ticket struct {
    id        string
    vehicle   *Vehicle
    spot      *ParkingSpot
    entryTime time.Time
}

type ParkingLot struct {
    mu          sync.Mutex
    name        string
    floors      []*ParkingFloor
    feeStrategy FeeStrategy
}
```

## Core Operations

### 1. Park a Vehicle

```go
vehicle := NewVehicle(CAR, "KA-02-CD-5678")
ticket, err := lot.Park(vehicle)
if err != nil {
    fmt.Println("Parking failed:", err)
    return
}
// ticket contains spot info and entry time
```

**Process:**
1. Find the first floor with available spot
2. Check if spot can fit vehicle (size compatibility)
3. Mark spot as occupied
4. Generate and return ticket
5. Log the parking event

### 2. Vacate and Calculate Fee

```go
fee := lot.Vacate(ticket)
fmt.Printf("Parking fee: ₹%.2f\n", fee)
```

**Process:**
1. Free the parking spot
2. Calculate fee using strategy:
   - Hourly: Calculate duration × rate
   - Flat: Return fixed rate
3. Log the exit event
4. Return calculated fee

### 3. Switch Pricing Strategy

```go
// Weekday: Hourly pricing
lot.SetFeeStrategy(NewHourlyFeeStrategy())

// Weekend: Flat pricing
lot.SetFeeStrategy(NewFlatFeeStrategy())
```

Runtime strategy switching without any code changes.

### 4. Check Available Spots

```go
available := lot.AvailableSpots()
fmt.Printf("Available spots: %d\n", available)
```

## Running the Project

### Prerequisites

- Go 1.16 or higher

### Installation

```bash
git clone https://github.com/ankit-songara/parking-lot-system.git
cd "parking-lot-system"
```

### Build

```bash
go build -o parking-system.exe main.go
```

### Run

```bash
go run main.go
```

### Example Output

```
🏢 Kredivo Mall Parking opened | Available spots: 19

✅ Parked KA-01-AB-1234 (BIKE) at spot F1-S1 on floor 1
✅ Parked KA-02-CD-5678 (CAR) at spot F1-S4 on floor 1
✅ Parked KA-03-EF-9012 (CAR) at spot F1-S5 on floor 1
✅ Parked KA-04-GH-3456 (TRUCK) at spot F1-S8 on floor 1

📊 Available spots after parking: 15

🚗 KA-01-AB-1234 exited from spot F1-S1 | Fee: ₹20.00
🚗 KA-02-CD-5678 exited from spot F1-S4 | Fee: ₹50.00
🚗 KA-04-GH-3456 exited from spot F1-S8 | Fee: ₹100.00

📊 Available spots after exits: 18

🔄 Switching to flat rate pricing (weekend mode)...
✅ Parked KA-05-IJ-7890 (CAR) at spot F1-S1 on floor 1
🚗 KA-05-IJ-7890 exited from spot F1-S1 | Fee: ₹80.00
```

## Algorithm: Spot Finding

### Nearest-First Strategy

The system searches for available spots from floor 1 upward, returning the first available spot:

```
Park CAR on Floor 1:
  Small spots [F1-S1, F1-S2, F1-S3]:  All occupied
  Medium spots [F1-S4, F1-S5, F1-S6]:  F1-S4 available ← Return this
  Large spots:  Not checked yet
```

**Time Complexity**: O(n) where n = total spots
**Space Complexity**: O(1) — only tracking current spot

### Compatibility Checking

Each spot validates vehicle fit:

```go
func (s *ParkingSpot) CanFit(v *Vehicle) bool {
    return !s.isOccupied && int(s.size) >= int(v.Type)
}
```

**Rules:**
- SMALL spot (0) fits: BIKE (0) only
- MEDIUM spot (1) fits: BIKE (0), CAR (1)
- LARGE spot (2) fits: BIKE (0), CAR (1), TRUCK (2)

## Pricing Examples

### Hourly Strategy

```
Vehicle: CAR
Entry Time: 2:00 PM
Exit Time: 4:30 PM
Duration: 2.5 hours
Rate: ₹50/hour
Fee: 2.5 × 50 = ₹125
```

Minimum 1 hour charge applied if parking < 1 hour.

### Flat Strategy

```
Vehicle: TRUCK
Fee: ₹150 (regardless of duration)
```

## Thread Safety

The system is completely thread-safe:

```go
// Multiple goroutines can park/vacate simultaneously
go func() { lot.Park(bike1) }()
go func() { lot.Park(car1) }()
go func() { lot.Vacate(ticket1) }()
// No race conditions, no data corruption
```

**Locking Hierarchy:**
1. **Lot-level lock**: Protects overall lot operations
2. **Floor-level lock**: Protects floor spot assignments
3. **Spot-level**: No lock (immutable once assigned)

## Testing

### Example Test Case

```go
func TestParkingLot_ParkAndVacate(t *testing.T) {
    floor := NewParkingFloor(1, 5, 5, 5)
    lot := GetParkingLot("Test Lot", []*ParkingFloor{floor}, NewHourlyFeeStrategy())
    
    // Test 1: Park a car
    car := NewVehicle(CAR, "KA-01-AB-1234")
    ticket, err := lot.Park(car)
    if err != nil {
        t.Fatalf("Park failed: %v", err)
    }
    
    // Test 2: Vacate and check fee
    fee := lot.Vacate(ticket)
    if fee < 50 {
        t.Errorf("fee too low: %f", fee)
    }
}
```

## Real-World Scenarios

### Scenario 1: Full Lot
```go
// Lot becomes full
ticket, err := lot.Park(vehicle)
if err == ErrLotFull {
    fmt.Println("Cannot park - lot is full")
}
```

### Scenario 2: Wrong Vehicle for Spot
```go
// Truck trying to park in small spot
truck := NewVehicle(TRUCK, "TRUCK-1")
ticket, err := lot.Park(truck)
// System automatically finds LARGE spot
```

### Scenario 3: Peak Hours Pricing
```go
// Switch to higher rates during peak hours
peakStrategy := &HourlyFeeStrategy{
    ratePerHour: map[VehicleType]float64{
        BIKE:  30.0,   // Increased from 20
        CAR:   70.0,   // Increased from 50
        TRUCK: 150.0,  // Increased from 100
    },
}
lot.SetFeeStrategy(peakStrategy)
```

### Scenario 4: Concurrent Parking
```go
// 100 vehicles trying to park simultaneously
var wg sync.WaitGroup
for i := 0; i < 100; i++ {
    wg.Add(1)
    go func(i int) {
        defer wg.Done()
        vehicle := NewVehicle(CAR, fmt.Sprintf("CAR-%d", i))
        lot.Park(vehicle)
    }(i)
}
wg.Wait()
// All safely parked without race conditions
```

## Extensibility

### Add New Spot Type
```go
const XLARGE SpotSize = 3  // New spot type for buses
```

### Add New Vehicle Type
```go
const BUS VehicleType = 3
```

### Add New Pricing Strategy
```go
type ProgressiveFeeStrategy struct{}

func (p *ProgressiveFeeStrategy) Calculate(ticket *Ticket) float64 {
    hours := time.Since(ticket.entryTime).Hours()
    
    if hours <= 1 {
        return 100
    } else if hours <= 3 {
        return 100 + (hours-1)*40
    } else {
        return 100 + 2*40 + (hours-3)*20  // Discounted after 3 hours
    }
}
```

## Performance Characteristics

| Operation | Time Complexity | Space Complexity |
|-----------|-----------------|------------------|
| Park vehicle | O(floors × spots/floor) | O(1) |
| Vacate vehicle | O(1) | O(1) |
| Calculate fee | O(1) | O(1) |
| Get available spots | O(floors × spots) | O(1) |
| Switch strategy | O(1) | O(1) |

**Typical Performance:**
- 3 floors × 20 spots = 60 spots total
- Park operation: ~100 microseconds
- Vacate operation: ~10 microseconds
- Available spots: ~50 microseconds

## Future Enhancements

- [ ] Reservation system (book ahead)
- [ ] Handicap parking spots with priority
- [ ] Monthly membership plans
- [ ] Dynamic pricing based on occupancy
- [ ] Entry/exit gate system
- [ ] Parking violation management
- [ ] Integration with payment systems
- [ ] Mobile app for spot availability
- [ ] Analytics and reporting
- [ ] Multi-location support

## Common Interview Questions

**Q: How would you handle vehicle not found at exit?**
```go
// Ticket validation
ticket, err := validateTicket(ticketID)
if err != nil {
    return nil, ErrInvalidTicket
}
```

**Q: What if someone parks in wrong spot?**
```go
// The system assigns spots, users don't choose
// Enforcement via access gates
```

**Q: How to implement reservation?**
```go
// Add reserved status to spots
type SpotStatus int
const (
    AVAILABLE SpotStatus = 0
    OCCUPIED  SpotStatus = 1
    RESERVED  SpotStatus = 2
)
```

**Q: Handle multiple parking lots?**
```go
// Use a lot manager
type ParkingLotManager struct {
    lots map[string]*ParkingLot
}
```

## Resources

- [Strategy Pattern](https://refactoring.guru/design-patterns/strategy)
- [Singleton Pattern](https://refactoring.guru/design-patterns/singleton)
- [Go Concurrency Best Practices](https://go.dev/blog/pipelines)

## License

MIT License

## Author

Ankit Songara

---

**Note:** This is an educational implementation. Real parking systems include payment processing, mobile apps, analytics, and integration with gate systems.
