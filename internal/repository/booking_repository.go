package repository

import (
	"context"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
)

// BookingRepository defines the database access methods for bookings.
type BookingRepository interface {
	Create(ctx context.Context, b *model.Booking) error
	FindByID(ctx context.Context, id int) (*model.Booking, error)
	FindByCode(ctx context.Context, code string) (*model.Booking, error)
	FindByUserID(ctx context.Context, userID, limit, offset int) ([]model.Booking, error)
	// LockByID reads a booking FOR UPDATE; call it inside a transaction.
	LockByID(ctx context.Context, id int) (*model.Booking, error)
	UpdateStatus(ctx context.Context, b *model.Booking) error
	// ReleaseExpired cancels up to limit unpaid bookings past their hold and frees their seats.
	ReleaseExpired(ctx context.Context, now time.Time, limit int) (int, error)
}
