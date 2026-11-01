package repository

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/model"
)

// BookingRepository defines the database access methods for bookings.
type BookingRepository interface {
	Create(ctx context.Context, b *model.Booking) error
	FindByID(ctx context.Context, id int) (*model.Booking, error)
	FindByCode(ctx context.Context, code string) (*model.Booking, error)
	FindByUserID(ctx context.Context, userID int) ([]model.Booking, error)
}
