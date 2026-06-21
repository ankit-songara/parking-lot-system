package main

import (
	"fmt"       // printing output
	"math/rand" // for generating random ticket IDs
	"sync"      // for sync.Mutex — thread safety
	"time"      // for tracking entry time
)

// ─────────────────────────────────────────────
// ENUMS — VehicleType and SpotSize
// ─────────────────────────────────────────────

// VehicleType represents the size category of a vehicle
type VehicleType int

const (
	BIKE  VehicleType = 0 // smallest
	CAR   VehicleType = 1 // medium
	TRUCK VehicleType = 2 // largest
)


// SpotSize represents how big a parking spot is
type SpotSize int

const (
	SMALL  SpotSize = 0 // only fits bikes
	MEDIUM SpotSize = 1 // fits bikes and cars
	LARGE  SpotSize = 2 // fits everything
)

// ─────────────────────────────────────────────
// VEHICLE — what enters the parking lot
// ─────────────────────────────────────────────

// Vehicle represents any vehicle entering the lot
type Vehicle struct {
	LicensePlate string      // unique identifier
	Type         VehicleType // BIKE, CAR, or TRUCK
}

// NewVehicle is the Factory — centralizes vehicle creation
// instead of callers doing Vehicle{} directly everywhere
func NewVehicle(vType VehicleType, plate string) *Vehicle {
	return &Vehicle{
		LicensePlate: plate,
		Type:         vType,
	}
}

// ─────────────────────────────────────────────
// PARKING SPOT — one physical spot in the lot
// ─────────────────────────────────────────────

// ParkingSpot represents a single parking space
type ParkingSpot struct {
	id         string   // e.g. "F1-S3" (floor 1, spot 3)
	size       SpotSize // SMALL, MEDIUM, or LARGE
	isOccupied bool     // true if a vehicle is parked here
	vehicle    *Vehicle // which vehicle is parked (nil if empty)
}

// CanFit checks if this spot can accommodate the vehicle
// rule: spot size must be >= vehicle type size
func (s *ParkingSpot) CanFit(v *Vehicle) bool {
	// !isOccupied → spot is free
	// int(s.size) >= int(v.Type) → spot is big enough
	return !s.isOccupied && int(s.size) >= int(v.Type)
}

// Park assigns a vehicle to this spot
func (s *ParkingSpot) Park(v *Vehicle) {
	s.vehicle = v       // remember which vehicle is here
	s.isOccupied = true // mark as taken
}

// Vacate removes the vehicle from this spot
func (s *ParkingSpot) Vacate() {
	s.vehicle = nil      // remove vehicle reference
	s.isOccupied = false // mark as free
}

// ─────────────────────────────────────────────
// PARKING FLOOR — one level of the parking lot
// ─────────────────────────────────────────────

// ParkingFloor represents one floor of the building
type ParkingFloor struct {
	mu    sync.Mutex     // lock per floor — only one assignment per floor at a time
	id    int            // floor number (1, 2, 3...)
	spots []*ParkingSpot // all spots on this floor
}

// NewParkingFloor creates a floor with a mix of spot sizes
func NewParkingFloor(id, smallCount, mediumCount, largeCount int) *ParkingFloor {
	spots := []*ParkingSpot{} // start with empty slice

	// create small spots
	for i := 0; i < smallCount; i++ {
		spots = append(spots, &ParkingSpot{ // append adds to slice
			id:   fmt.Sprintf("F%d-S%d", id, len(spots)+1), // e.g. F1-S1
			size: SMALL,
		})
	}
	// create medium spots
	for i := 0; i < mediumCount; i++ {
		spots = append(spots, &ParkingSpot{
			id:   fmt.Sprintf("F%d-S%d", id, len(spots)+1),
			size: MEDIUM,
		})
	}
	// create large spots
	for i := 0; i < largeCount; i++ {
		spots = append(spots, &ParkingSpot{
			id:   fmt.Sprintf("F%d-S%d", id, len(spots)+1),
			size: LARGE,
		})
	}

	return &ParkingFloor{id: id, spots: spots}
}

// FindAvailableSpot finds the first spot that fits the vehicle
// returns nil if no spot available on this floor
func (f *ParkingFloor) FindAvailableSpot(v *Vehicle) *ParkingSpot {
	f.mu.Lock()         // lock floor so two goroutines don't assign same spot
	defer f.mu.Unlock() // unlock when function exits

	for _, spot := range f.spots { // range over all spots on this floor
		if spot.CanFit(v) { // check if spot is free AND big enough
			return spot // return first available spot (nearest-first)
		}
	}
	return nil // no spot found on this floor
}

// ─────────────────────────────────────────────
// TICKET — proof of parking, used at exit
// ─────────────────────────────────────────────

// Ticket is given to the driver when they park
type Ticket struct {
	id        string       // unique ticket number
	vehicle   *Vehicle     // which vehicle
	spot      *ParkingSpot // which spot it's parked in
	entryTime time.Time    // when it entered (for fee calculation)
}

// NewTicket creates a ticket for a vehicle parked at a spot
func NewTicket(v *Vehicle, s *ParkingSpot) *Ticket {
	return &Ticket{
		id:        fmt.Sprintf("TKT-%d", rand.Intn(100000)), // random ticket ID
		vehicle:   v,
		spot:      s,
		entryTime: time.Now(), // record entry time right now
	}
}

// ─────────────────────────────────────────────
// FEE STRATEGY — Strategy Pattern
// ─────────────────────────────────────────────

// FeeStrategy is an interface — any fee logic must implement this
// this is Strategy Pattern: swap fee algorithms without changing ParkingLot
type FeeStrategy interface {
	Calculate(ticket *Ticket) float64 // takes ticket, returns fee in rupees
}

// HourlyFeeStrategy charges based on hours parked + vehicle type
type HourlyFeeStrategy struct {
	ratePerHour map[VehicleType]float64 // different rates per vehicle type
}

// NewHourlyFeeStrategy creates the default hourly pricing
func NewHourlyFeeStrategy() *HourlyFeeStrategy {
	return &HourlyFeeStrategy{
		ratePerHour: map[VehicleType]float64{
			BIKE:  20.0,  // ₹20 per hour for bikes
			CAR:   50.0,  // ₹50 per hour for cars
			TRUCK: 100.0, // ₹100 per hour for trucks
		},
	}
}

// Calculate computes the fee for a given ticket
func (h *HourlyFeeStrategy) Calculate(ticket *Ticket) float64 {
	// time.Since returns duration since entryTime
	hours := time.Since(ticket.entryTime).Hours() // convert duration to hours (float64)

	if hours < 1 { // minimum 1 hour charge
		hours = 1
	}

	rate := h.ratePerHour[ticket.vehicle.Type] // look up rate for this vehicle type
	return hours * rate                        // total fee = hours × rate
}

// FlatFeeStrategy charges a fixed amount regardless of time (alternative strategy)
type FlatFeeStrategy struct {
	flatRate map[VehicleType]float64
}

func NewFlatFeeStrategy() *FlatFeeStrategy {
	return &FlatFeeStrategy{
		flatRate: map[VehicleType]float64{
			BIKE:  30.0,
			CAR:   80.0,
			TRUCK: 150.0,
		},
	}
}

func (f *FlatFeeStrategy) Calculate(ticket *Ticket) float64 {
	return f.flatRate[ticket.vehicle.Type] // fixed rate, ignore time
}

// ─────────────────────────────────────────────
// PARKING LOT — Singleton, top level manager
// ─────────────────────────────────────────────

// ParkingLot is the main system — manages floors and handles entry/exit
type ParkingLot struct {
	mu          sync.Mutex      // lock for lot-level operations
	name        string          // lot name
	floors      []*ParkingFloor // all floors
	feeStrategy FeeStrategy     // pluggable fee strategy
}

// package-level variable for Singleton pattern
var instance *ParkingLot // single instance, starts as nil
var once sync.Once       // ensures initialization happens exactly once

// GetParkingLot returns the single instance of ParkingLot (Singleton)
// sync.Once guarantees this is thread-safe — even with concurrent goroutines
func GetParkingLot(name string, floors []*ParkingFloor, strategy FeeStrategy) *ParkingLot {
	once.Do(func() { // Do() runs the function exactly once, ever
		instance = &ParkingLot{
			name:        name,
			floors:      floors,
			feeStrategy: strategy,
		}
	})
	return instance // always return the same instance
}

// Park finds a spot and parks the vehicle, returns a Ticket
func (pl *ParkingLot) Park(v *Vehicle) (*Ticket, error) {
	pl.mu.Lock() // lock lot while searching for spot
	defer pl.mu.Unlock()

	// search floors from bottom to top (nearest-first strategy)
	for _, floor := range pl.floors {
		spot := floor.FindAvailableSpot(v) // try to find spot on this floor
		if spot != nil {                   // spot found
			spot.Park(v)                 // park the vehicle in the spot
			ticket := NewTicket(v, spot) // generate ticket
			fmt.Printf("✅ Parked %s (%v) at spot %s on floor %d\n",
				v.LicensePlate, v.Type, spot.id, floor.id)
			return ticket, nil // return ticket, no error
		}
	}

	// no spot found on any floor
	return nil, fmt.Errorf("parking lot full — cannot park %s", v.LicensePlate)
}

// Vacate processes the vehicle exit — frees the spot and calculates fee
func (pl *ParkingLot) Vacate(ticket *Ticket) float64 {
	pl.mu.Lock()
	defer pl.mu.Unlock()

	ticket.spot.Vacate() // free the parking spot

	fee := pl.feeStrategy.Calculate(ticket) // calculate fee using strategy

	fmt.Printf("🚗 %s exited from spot %s | Fee: ₹%.2f\n",
		ticket.vehicle.LicensePlate, ticket.spot.id, fee)

	return fee
}

// SetFeeStrategy allows swapping fee strategy at runtime
// e.g. switch to flat rate on weekends
func (pl *ParkingLot) SetFeeStrategy(strategy FeeStrategy) {
	pl.mu.Lock()
	defer pl.mu.Unlock()
	pl.feeStrategy = strategy // just swap the interface — no other code changes
}

// AvailableSpots returns total number of free spots across all floors
func (pl *ParkingLot) AvailableSpots() int {
	count := 0
	for _, floor := range pl.floors {
		floor.mu.Lock() // lock each floor while counting
		for _, spot := range floor.spots {
			if !spot.isOccupied { // count only free spots
				count++
			}
		}
		floor.mu.Unlock() // unlock after counting this floor
	}
	return count
}

// ─────────────────────────────────────────────
// MAIN — demonstrate the system
// ─────────────────────────────────────────────

func main() {
	// create floors with different spot configurations
	// floor 1: 3 small, 3 medium, 2 large spots
	floor1 := NewParkingFloor(1, 3, 3, 2)
	floor2 := NewParkingFloor(2, 2, 4, 2)
	floor3 := NewParkingFloor(3, 1, 2, 4)

	// create fee strategy — hourly pricing
	feeStrategy := NewHourlyFeeStrategy()

	// get the singleton parking lot instance
	lot := GetParkingLot("Kredivo Mall Parking", []*ParkingFloor{floor1, floor2, floor3}, feeStrategy)

	fmt.Printf("🏢 %s opened | Available spots: %d\n\n", lot.name, lot.AvailableSpots())

	// create vehicles using factory
	bike := NewVehicle(BIKE, "KA-01-AB-1234")
	car1 := NewVehicle(CAR, "KA-02-CD-5678")
	car2 := NewVehicle(CAR, "KA-03-EF-9012")
	truck := NewVehicle(TRUCK, "KA-04-GH-3456")

	// park vehicles — lot assigns nearest available spot
	bikeTicket, err := lot.Park(bike)
	if err != nil {
		fmt.Println("Error:", err) // print error if lot is full
	}

	car1Ticket, _ := lot.Park(car1) // _ discards the error (assuming success here)
	_, _ = lot.Park(car2)           // park car2, ignore ticket for demo
	truckTicket, _ := lot.Park(truck)

	fmt.Printf("\n📊 Available spots after parking: %d\n\n", lot.AvailableSpots())

	// simulate some time passing for fee demo
	// in real life: time.Sleep(2 * time.Hour)

	// exit vehicles and pay fees
	lot.Vacate(bikeTicket)
	lot.Vacate(car1Ticket)
	lot.Vacate(truckTicket)

	fmt.Printf("\n📊 Available spots after exits: %d\n\n", lot.AvailableSpots())

	// demonstrate strategy swap — switch to flat rate
	fmt.Println("🔄 Switching to flat rate pricing (weekend mode)...")
	lot.SetFeeStrategy(NewFlatFeeStrategy()) // swap strategy, zero code change elsewhere

	newCar := NewVehicle(CAR, "KA-05-IJ-7890")
	newTicket, _ := lot.Park(newCar)
	lot.Vacate(newTicket) // now uses flat rate
}
