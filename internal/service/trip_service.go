package service

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
)

// TripService defines the business-logic contract for Trip queries.
type TripService interface {
	SearchTrips(ctx context.Context, req request.SearchTripsRequest) (*response.Page[response.TripResponse], error)
	GetTripFilters(ctx context.Context, req request.TripFiltersRequest) (*response.TripFiltersResponse, error)
	GetTripByID(ctx context.Context, id int) (*response.TripResponse, error)
	GetTripSeats(ctx context.Context, id int) ([]response.SeatResponse, error)
}
