package repository

import (
	"context"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
)

type TripSearchFilter struct {
	OriginAreaID      int
	DestinationAreaID int
	DepartureFrom     time.Time
	DepartureTo       time.Time
	ArrivalFrom       time.Time
	ArrivalTo         time.Time
	OperatorIDs       []int
	VehicleTypes      []string
	Amenities         []string
	DepartureHours    []int
	MinPrice          int64
	MaxPrice          int64
	MinSeats          int
	Sort              string
	Limit             int
	Offset            int
}

// SeatCountDelta is added to a trip's seat counters; its fields sum to zero.
type SeatCountDelta struct {
	Available, Held, Booked int
}

// TripFacet holds the filterable attributes of one matching trip.
type TripFacet struct {
	OperatorID    int
	OperatorName  jsonb.JSON[model.LocalizedText]
	VehicleType   string
	Amenities     jsonb.JSON[model.VehicleAmenities]
	BasePrice     int64
	DepartureTime time.Time
}

type TripRepository interface {
	Count(ctx context.Context, filter TripSearchFilter) (int64, error)
	// FindFacets returns every match, unpaged: always filter by route and day.
	FindFacets(ctx context.Context, filter TripSearchFilter) ([]TripFacet, error)
	Search(ctx context.Context, filter TripSearchFilter) ([]model.Trip, error)
	FindByID(ctx context.Context, id int) (*model.Trip, error)
	AdjustSeatCounts(ctx context.Context, tripID int, d SeatCountDelta) error
}
