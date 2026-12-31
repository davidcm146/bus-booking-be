package repository

import (
	"context"
	"testing"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/stretchr/testify/require"
)

func newBooking(tripID, operatorID int, code string) *model.Booking {
	now := time.Now()
	return &model.Booking{
		BookingCode:      code,
		TripID:           tripID,
		OperatorID:       operatorID,
		Status:           model.BookingStatusConfirmed,
		PaymentStatus:    model.PaymentStatusPaid,
		TotalAmount:      500000,
		BookedSeatsCount: 2,
		ContactInfo: jsonb.New(model.BookingContactInfo{
			Name:  "Test Passenger",
			Phone: "0901234567",
			Email: "test@example.com",
		}),
		SeatsSnapshot: jsonb.New([]model.BookingSeat{
			{SeatNo: "A1", Price: 250000},
			{SeatNo: "A2", Price: 250000},
		}),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestBookingRepository_CRUD(t *testing.T) {
	tx := newTestDB(t).Begin()
	require.NoError(t, tx.Error)
	t.Cleanup(func() { tx.Rollback() })
	repo := NewBookingRepository(tx)
	ctx := context.Background()

	b := newBooking(1, 1, "BB-CRUD-TEST")
	require.NoError(t, repo.Create(ctx, b))

	found, err := repo.FindByID(ctx, b.ID)
	require.NoError(t, err)
	require.Equal(t, "BB-CRUD-TEST", found.BookingCode)

	byCode, err := repo.FindByCode(ctx, "BB-CRUD-TEST")
	require.NoError(t, err)
	require.Equal(t, b.ID, byCode.ID)
}
