package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/mocks"
	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/service"
	"github.com/davidcm146/bus-booking-be/internal/shared/auth"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestBookingService_CreateBooking(t *testing.T) {
	bookingRepo := new(mocks.MockBookingRepository)
	tripRepo := new(mocks.MockTripRepository)
	svc := service.NewBookingService(bookingRepo, tripRepo)

	trip := &model.Trip{
		ID:         10,
		OperatorID: 2,
		BasePrice:  250000,
	}

	tripRepo.On("FindByID", mock.Anything, 10).Return(trip, nil)
	bookingRepo.On("Create", mock.Anything, mock.MatchedBy(func(b *model.Booking) bool {
		return b.TripID == 10 &&
			b.TotalAmount == 500000 &&
			b.BookedSeatsCount == 2 &&
			b.UserID != nil && *b.UserID == 42
	})).Return(nil)

	ctx := auth.WithContext(context.Background(), &auth.Context{UserID: 42, Role: "passenger"})
	req := request.CreateBookingRequest{
		TripID: 10,
		Seats: []request.BookingSeatRequest{
			{SeatLabel: "A1", Price: 250000, Name: "Alice"},
			{SeatLabel: "A2", Price: 250000, Name: "Bob"},
		},
		ContactInfo: request.BookingContactInfoRequest{
			Name:  "Alice",
			Phone: "0901234567",
			Email: "alice@example.com",
		},
	}

	resp, err := svc.CreateBooking(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)
	require.Equal(t, int64(500000), resp.TotalAmount)
	require.Equal(t, 2, resp.BookedSeatsCount)
	require.NotEmpty(t, resp.BookingCode)
	bookingRepo.AssertExpectations(t)
	tripRepo.AssertExpectations(t)
}

func TestBookingService_GetMyBookings(t *testing.T) {
	bookingRepo := new(mocks.MockBookingRepository)
	tripRepo := new(mocks.MockTripRepository)
	svc := service.NewBookingService(bookingRepo, tripRepo)

	bookings := []model.Booking{
		{ID: 1, BookingCode: "BB-111111", TotalAmount: 250000, CreatedAt: time.Now()},
		{ID: 2, BookingCode: "BB-222222", TotalAmount: 500000, CreatedAt: time.Now()},
	}

	bookingRepo.On("FindByUserID", mock.Anything, 42).Return(bookings, nil)

	ctx := auth.WithContext(context.Background(), &auth.Context{UserID: 42, Role: "passenger"})
	resps, err := svc.GetMyBookings(ctx)
	require.NoError(t, err)
	require.Len(t, resps, 2)
	require.Equal(t, "BB-111111", resps[0].BookingCode)
	bookingRepo.AssertExpectations(t)
}
