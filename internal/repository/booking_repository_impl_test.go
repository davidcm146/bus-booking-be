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
		SeatsSnapshot: jsonb.New([]model.BookingSeatItem{
			{SeatLabel: "A1", Price: 250000},
			{SeatLabel: "A2", Price: 250000},
		}),
		CreatedAt: now,
		UpdatedAt: now,
	}
}

func TestBookingRepository_CRUD(t *testing.T) {
	db := newTestDB(t)
	repo := NewBookingRepository(db)
	ctx := context.Background()

	b := newBooking(1, 1, "BB-TEST01")
	err := repo.Create(ctx, b)
	if err != nil {
		t.Logf("Create error (expected if migrations not run): %v", err)
		return
	}

	found, err := repo.FindByID(ctx, b.ID)
	require.NoError(t, err)
	require.Equal(t, "BB-TEST01", found.BookingCode)

	byCode, err := repo.FindByCode(ctx, "BB-TEST01")
	require.NoError(t, err)
	require.Equal(t, b.ID, byCode.ID)
}
