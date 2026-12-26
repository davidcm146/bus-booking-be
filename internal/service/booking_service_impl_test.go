package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/davidcm146/bus-booking-be/internal/mocks"
	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/service"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/auth"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type bookingMocks struct {
	booking *mocks.MockBookingRepository
	trip    *mocks.MockTripRepository
	seat    *mocks.MockSeatInventoryRepository
	route   *mocks.MockRouteRepository
	vehicle *mocks.MockVehicleRepository
}

func newBookingSvc() (service.BookingService, bookingMocks) {
	m := bookingMocks{
		booking: new(mocks.MockBookingRepository),
		trip:    new(mocks.MockTripRepository),
		seat:    new(mocks.MockSeatInventoryRepository),
		route:   new(mocks.MockRouteRepository),
		vehicle: new(mocks.MockVehicleRepository),
	}
	return service.NewBookingService(mocks.FakeTxManager{}, m.booking, m.trip, m.seat, m.route, m.vehicle), m
}

func TestBookingService_CreateBooking(t *testing.T) {
	trip := &model.Trip{ID: 10, OperatorID: 2, RouteID: 7, VehicleID: 5, BasePrice: 250000, Status: model.TripStatusScheduled, DepartureTime: time.Now().Add(24 * time.Hour)}
	floor1, floor2 := 1, 2
	inventory := []model.SeatInventory{{SeatNo: "A1", Floor: &floor1, Price: 250000}, {SeatNo: "B1", Floor: &floor2, Price: 300000}}
	route := &model.Route{ID: 7, RouteSnapshot: jsonb.New(model.RouteSnapshot{Stops: []model.RouteSnapshotStop{
		{Order: 1, LocationID: 10, Type: model.StopTypePickup},
		{Order: 2, LocationID: 20, Type: model.StopTypeDropoff},
	}})}
	vehicle := &model.Vehicle{ID: 5, PlateNumber: "51B-12345", Type: "limousine", TotalSeats: 22}
	req := request.CreateBookingRequest{
		TripID: 10,
		Seats:  []request.BookingSeatRequest{{SeatNo: "A1", Floor: 1}, {SeatNo: "B1", Floor: 2}},
		ContactInfo: request.BookingContactInfoRequest{
			Name:  "Alice",
			Phone: "0901234567",
			Email: "alice@example.com",
		},
	}
	ctx := auth.WithContext(context.Background(), &auth.Context{UserID: 42, Role: "passenger"})

	t.Run("snapshots the trip and holds the seats at inventory prices", func(t *testing.T) {
		svc, m := newBookingSvc()
		m.trip.On("FindByID", mock.Anything, 10).Return(trip, nil)
		m.route.On("FindByID", mock.Anything, 7).Return(route, nil)
		m.vehicle.On("FindByID", mock.Anything, 5).Return(vehicle, nil)
		m.seat.On("FindByTripAndSeatNos", mock.Anything, 10, []string{"A1", "B1"}).Return(inventory, nil)
		m.booking.On("Create", mock.Anything, mock.MatchedBy(func(b *model.Booking) bool {
			snap := b.TripSnapshot.Data
			return b.TripID == 10 && b.OperatorID == 2 &&
				b.Status == model.BookingStatusPending && b.PaymentStatus == model.PaymentStatusPending && b.ExpiredAt != nil &&
				b.TotalAmount == 550000 && b.BookedSeatsCount == 2 &&
				b.UserID != nil && *b.UserID == 42 &&
				snap.TripID == 10 && snap.Vehicle.PlateNumber == "51B-12345" && len(snap.Route.Stops) == 2
		})).Return(nil)
		m.seat.On("Hold", mock.Anything, mock.MatchedBy(func(h repository.SeatHold) bool {
			return h.TripID == 10 && len(h.SeatNos) == 2 && *h.UserID == 42
		})).Return(nil)
		m.trip.On("AdjustSeatCounts", mock.Anything, 10, repository.SeatCountDelta{Available: -2, Held: 2}).Return(nil)

		resp, err := svc.CreateBooking(ctx, req)

		require.NoError(t, err)
		require.Equal(t, int64(550000), resp.TotalAmount)
		require.Equal(t, []response.BookingSeatResponse{
			{SeatNo: "A1", Floor: 1, Price: 250000},
			{SeatNo: "B1", Floor: 2, Price: 300000},
		}, resp.Seats)
		require.Equal(t, "51B-12345", resp.Trip.Vehicle.PlateNumber)
		require.NotEmpty(t, resp.BookingCode)
		require.Equal(t, resp.CreatedAt.Add(constant.SeatHoldDuration), *resp.ExpiredAt)
		m.booking.AssertExpectations(t)
		m.seat.AssertExpectations(t)
		m.trip.AssertExpectations(t)
	})

	t.Run("a taken seat is a conflict and leaves the counters alone", func(t *testing.T) {
		svc, m := newBookingSvc()
		m.trip.On("FindByID", mock.Anything, 10).Return(trip, nil)
		m.route.On("FindByID", mock.Anything, 7).Return(route, nil)
		m.vehicle.On("FindByID", mock.Anything, 5).Return(vehicle, nil)
		m.seat.On("FindByTripAndSeatNos", mock.Anything, 10, mock.Anything).Return(inventory, nil)
		m.booking.On("Create", mock.Anything, mock.Anything).Return(nil)
		m.seat.On("Hold", mock.Anything, mock.Anything).Return(apperror.Conflict(i18n.KeySeatUnavailable))

		_, err := svc.CreateBooking(ctx, req)

		require.ErrorContains(t, err, i18n.KeySeatUnavailable)
		m.trip.AssertNotCalled(t, "AdjustSeatCounts", mock.Anything, mock.Anything, mock.Anything)
	})

	t.Run("the hold ends at departure when that is sooner", func(t *testing.T) {
		svc, m := newBookingSvc()
		soon := *trip
		soon.DepartureTime = time.Now().Add(3 * time.Minute)
		m.trip.On("FindByID", mock.Anything, 10).Return(&soon, nil)
		m.route.On("FindByID", mock.Anything, 7).Return(route, nil)
		m.vehicle.On("FindByID", mock.Anything, 5).Return(vehicle, nil)
		m.seat.On("FindByTripAndSeatNos", mock.Anything, 10, mock.Anything).Return(inventory, nil)
		m.booking.On("Create", mock.Anything, mock.Anything).Return(nil)
		m.seat.On("Hold", mock.Anything, mock.MatchedBy(func(h repository.SeatHold) bool {
			return h.Until.Equal(soon.DepartureTime)
		})).Return(nil)
		m.trip.On("AdjustSeatCounts", mock.Anything, 10, mock.Anything).Return(nil)

		resp, err := svc.CreateBooking(ctx, req)

		require.NoError(t, err)
		require.True(t, resp.ExpiredAt.Equal(soon.DepartureTime))
	})

	t.Run("a departed trip cannot be booked", func(t *testing.T) {
		svc, m := newBookingSvc()
		departed := *trip
		departed.DepartureTime = time.Now().Add(-time.Minute)
		m.trip.On("FindByID", mock.Anything, 10).Return(&departed, nil)

		_, err := svc.CreateBooking(ctx, req)

		require.ErrorContains(t, err, i18n.KeyTripNotBookable)
	})

	lookupFailures := []struct {
		name  string
		setup func(m bookingMocks)
	}{
		{"trip not found", func(m bookingMocks) {
			m.trip.On("FindByID", mock.Anything, 10).Return(nil, apperror.NotFound(i18n.KeyTripNotFound))
		}},
		{"route not found", func(m bookingMocks) {
			m.trip.On("FindByID", mock.Anything, 10).Return(trip, nil)
			m.route.On("FindByID", mock.Anything, 7).Return(nil, apperror.NotFound(i18n.KeyRouteNotFound))
		}},
		{"vehicle not found", func(m bookingMocks) {
			m.trip.On("FindByID", mock.Anything, 10).Return(trip, nil)
			m.route.On("FindByID", mock.Anything, 7).Return(route, nil)
			m.vehicle.On("FindByID", mock.Anything, 5).Return(nil, apperror.NotFound(i18n.KeyVehicleNotFound))
		}},
	}
	for _, tt := range lookupFailures {
		t.Run(tt.name+" creates nothing", func(t *testing.T) {
			svc, m := newBookingSvc()
			tt.setup(m)

			resp, err := svc.CreateBooking(ctx, req)

			require.Nil(t, resp)
			appErr, ok := err.(*apperror.AppError)
			require.True(t, ok)
			require.Equal(t, 404, appErr.HTTPStatus)
			m.booking.AssertNotCalled(t, "Create")
		})
	}
}

func TestBookingService_GetMyBookings(t *testing.T) {
	svc, m := newBookingSvc()
	bookingRepo := m.booking

	bookings := []model.Booking{
		{ID: 1, BookingCode: "BB-111111", TotalAmount: 250000, CreatedAt: time.Now()},
		{ID: 2, BookingCode: "BB-222222", TotalAmount: 500000, CreatedAt: time.Now()},
	}

	bookingRepo.On("FindByUserID", mock.Anything, 42, 10, 10).Return(bookings, nil)

	ctx := auth.WithContext(context.Background(), &auth.Context{UserID: 42, Role: "passenger"})
	resps, err := svc.GetMyBookings(ctx, request.PageRequest{Limit: 10, Page: 2})
	require.NoError(t, err)
	require.Len(t, resps, 2)
	require.Equal(t, "BB-111111", resps[0].BookingCode)
	bookingRepo.AssertExpectations(t)
}

func TestBookingService_OnlyOwnerOrCodeAndPhoneOpensABooking(t *testing.T) {
	owner := 42
	booking := &model.Booking{ID: 7, BookingCode: "BB-ABC234", UserID: &owner,
		ContactInfo: jsonb.New(model.BookingContactInfo{Phone: "0901234567"})}
	as := func(id int) context.Context {
		return auth.WithContext(context.Background(), &auth.Context{UserID: id, Role: "passenger"})
	}
	guest := context.Background()

	tests := []struct {
		name       string
		ctx        context.Context
		identifier string
		phone      string
		wantFound  bool
	}{
		{"owner by id", as(42), "7", "", true},
		{"owner by code", as(42), "BB-ABC234", "", true},
		{"another user by id", as(43), "7", "", false},
		{"another user by code", as(43), "BB-ABC234", "", false},
		{"guest by code and phone in another format", guest, "BB-ABC234", "+84901234567", true},
		{"guest by code and wrong phone", guest, "BB-ABC234", "0900000000", false},
		{"guest by code alone", guest, "BB-ABC234", "", false},
		{"guest by id and the right phone", guest, "7", "0901234567", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, m := newBookingSvc()
			m.booking.On("FindByID", mock.Anything, 7).Return(booking, nil)
			m.booking.On("FindByCode", mock.Anything, "BB-ABC234").Return(booking, nil)

			_, err := svc.LookupBooking(tt.ctx, request.LookupBookingRequest{BookingCode: tt.identifier, Phone: tt.phone})

			if tt.wantFound {
				require.NoError(t, err)
				return
			}
			require.True(t, apperror.IsNotFound(err))
			require.True(t, apperror.IsNotFound(svc.CancelBooking(tt.ctx, tt.identifier, tt.phone)))
			m.booking.AssertNotCalled(t, "LockByID", mock.Anything, mock.Anything)
		})
	}
}
