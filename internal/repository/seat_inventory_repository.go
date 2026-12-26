package repository

import (
	"context"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
)

type SeatHold struct {
	TripID    int
	SeatNos   []string
	BookingID int
	UserID    *int
	Until     time.Time
}

// SeatInventoryRepository moves seats between available, held and booked.
type SeatInventoryRepository interface {
	FindByTrip(ctx context.Context, tripID int) ([]model.SeatInventory, error)
	FindByTripAndSeatNos(ctx context.Context, tripID int, seatNos []string) ([]model.SeatInventory, error)
	Hold(ctx context.Context, h SeatHold) error
	Confirm(ctx context.Context, bookingID int) (int, error)
	// Release puts the held seats of a booking back on sale.
	Release(ctx context.Context, bookingID int) (int, error)
}
