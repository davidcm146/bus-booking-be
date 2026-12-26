package model

import (
	"time"

	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
)

// TripStatus enumerates the lifecycle states of a trip.
type TripStatus string

const (
	TripStatusScheduled TripStatus = "scheduled"
)

type Trip struct {
	ID                  int `gorm:"primaryKey"`
	OperatorID          int
	RouteID             int
	VehicleID           int
	OriginID            int
	DestinationID       int
	DepartureTime       time.Time
	ArrivalTime         *time.Time
	BasePrice           int64
	Status              TripStatus
	AvailableSeatsCount int
	BookedSeatsCount    int
	HeldSeatsCount      int
	SearchableSnapshot  jsonb.JSON[TripSnapshot]
	CreatedAt           time.Time
	UpdatedAt           time.Time
	Deleted             bool
	DeletedAt           *time.Time
}

type TripSnapshot struct {
	Operator    SnapshotOperator `json:"operator"`
	Origin      SnapshotEndpoint `json:"origin"`
	Destination SnapshotEndpoint `json:"destination"`
	Route       SnapshotRoute    `json:"route"`
	Vehicle     SnapshotVehicle  `json:"vehicle"`
}

type SnapshotOperator struct {
	ID      int           `json:"id"`
	Code    string        `json:"code"`
	Name    LocalizedText `json:"name"`
	Brand   *string       `json:"brand"`
	Hotline *string       `json:"hotline"`
	LogoURL *string       `json:"logo_url"`
}

type SnapshotCity struct {
	ID   int           `json:"id"`
	Name LocalizedText `json:"name"`
}

type SnapshotEndpoint struct {
	LocationID int           `json:"location_id"`
	Name       LocalizedText `json:"name"`
	City       SnapshotCity  `json:"city"`
	Address    *string       `json:"address"`
	Lat        *float64      `json:"lat"`
	Lng        *float64      `json:"lng"`
}

type SnapshotRoute struct {
	ID              int                 `json:"id"`
	Name            LocalizedText       `json:"name"`
	DistanceKm      float64             `json:"distance_km"`
	DurationMinutes int                 `json:"duration_minutes"`
	StopsCount      int                 `json:"stops_count"`
	Stops           []RouteSnapshotStop `json:"stops,omitempty"`
}

type SnapshotVehicle struct {
	ID          int             `json:"id"`
	Type        string          `json:"type"`
	TotalSeats  int             `json:"total_seats"`
	Amenities   map[string]bool `json:"amenities"`
	PlateNumber string          `json:"plate_number,omitempty"`
}
