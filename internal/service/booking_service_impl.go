package service

import (
	"context"
	"strconv"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/auth"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/davidcm146/bus-booking-be/internal/shared/database"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/davidcm146/bus-booking-be/internal/utils"
)

type bookingServiceImpl struct {
	tx          database.TxManager
	bookingRepo repository.BookingRepository
	tripRepo    repository.TripRepository
	seatRepo    repository.SeatInventoryRepository
	routeRepo   repository.RouteRepository
	vehicleRepo repository.VehicleRepository
	now         func() time.Time
}

// NewBookingService constructs a new BookingService with dependencies.
func NewBookingService(tx database.TxManager, bookingRepo repository.BookingRepository, tripRepo repository.TripRepository,
	seatRepo repository.SeatInventoryRepository, routeRepo repository.RouteRepository, vehicleRepo repository.VehicleRepository) BookingService {
	return &bookingServiceImpl{
		tx:          tx,
		bookingRepo: bookingRepo,
		tripRepo:    tripRepo,
		seatRepo:    seatRepo,
		routeRepo:   routeRepo,
		vehicleRepo: vehicleRepo,
		now:         time.Now,
	}
}

func (s *bookingServiceImpl) CreateBooking(ctx context.Context, req request.CreateBookingRequest) (*response.BookingResponse, error) {
	now := s.now()
	trip, err := s.tripRepo.FindByID(ctx, req.TripID)
	if err != nil {
		return nil, err
	}
	if trip.Status != model.TripStatusScheduled || !trip.DepartureTime.After(now) {
		return nil, apperror.Conflict(i18n.KeyTripNotBookable)
	}
	route, err := s.routeRepo.FindByID(ctx, trip.RouteID)
	if err != nil {
		return nil, err
	}
	vehicle, err := s.vehicleRepo.FindByID(ctx, trip.VehicleID)
	if err != nil {
		return nil, err
	}

	seatNos := make([]string, len(req.Seats))
	for i, seat := range req.Seats {
		seatNos[i] = seat.SeatNo
	}
	inventory, err := s.seatRepo.FindByTripAndSeatNos(ctx, trip.ID, seatNos)
	if err != nil {
		return nil, err
	}
	if len(inventory) != len(seatNos) {
		return nil, apperror.NotFound(i18n.KeySeatNotFound)
	}

	var totalAmount int64
	seats := make([]model.BookingSeat, len(inventory))
	for i, seat := range inventory {
		seats[i] = model.BookingSeat{SeatNo: seat.SeatNo, Price: seat.Price}
		if seat.Floor != nil {
			seats[i].Floor = *seat.Floor
		}
		totalAmount += seat.Price
	}

	var userID *int
	if authCtx, ok := auth.FromContext(ctx); ok && authCtx.UserID > 0 {
		userID = &authCtx.UserID
	}

	heldUntil := now.Add(constant.SeatHoldDuration)
	booking := &model.Booking{
		BookingCode:      utils.GenerateBookingCode(),
		UserID:           userID,
		TripID:           trip.ID,
		OperatorID:       trip.OperatorID,
		Status:           model.BookingStatusPending,
		PaymentStatus:    model.PaymentStatusPending,
		TotalAmount:      totalAmount,
		BookedSeatsCount: len(seats),
		ContactInfo: jsonb.New(model.BookingContactInfo{
			Name:  req.ContactInfo.Name,
			Phone: req.ContactInfo.Phone,
			Email: req.ContactInfo.Email,
		}),
		TripSnapshot:  jsonb.New(model.NewBookingTripSnapshot(trip, route.RouteSnapshot.Data, vehicle)),
		SeatsSnapshot: jsonb.New(seats),
		ExpiredAt:     &heldUntil,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.bookingRepo.Create(ctx, booking); err != nil {
			return err
		}
		if err := s.seatRepo.Hold(ctx, repository.SeatHold{
			TripID: trip.ID, SeatNos: seatNos, BookingID: booking.ID, UserID: userID, Until: heldUntil,
		}); err != nil {
			return err
		}
		n := len(seatNos)
		return s.tripRepo.AdjustSeatCounts(ctx, trip.ID, repository.SeatCountDelta{Available: -n, Held: n})
	})
	if err != nil {
		return nil, err
	}

	resp := response.ToBookingResponse(booking)
	return &resp, nil
}

func (s *bookingServiceImpl) ConfirmBooking(ctx context.Context, id int) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		b, err := s.bookingRepo.LockByID(ctx, id)
		if err != nil {
			return err
		}
		if b.Status == model.BookingStatusConfirmed {
			return nil // payment gateways resend webhooks
		}
		now := s.now()
		if b.Status != model.BookingStatusPending || b.ExpiredAt == nil || !b.ExpiredAt.After(now) {
			return apperror.Conflict(i18n.KeyBookingNotPending)
		}
		n, err := s.seatRepo.Confirm(ctx, b.ID)
		if err != nil {
			return err
		}
		b.Status, b.PaymentStatus, b.ExpiredAt, b.UpdatedAt = model.BookingStatusConfirmed, model.PaymentStatusPaid, nil, now
		if err := s.bookingRepo.UpdateStatus(ctx, b); err != nil {
			return err
		}
		return s.tripRepo.AdjustSeatCounts(ctx, b.TripID, repository.SeatCountDelta{Held: -n, Booked: n})
	})
}

func (s *bookingServiceImpl) GetBookingByID(ctx context.Context, id int) (*response.BookingResponse, error) {
	booking, err := s.bookingRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := response.ToBookingResponse(booking)
	return &resp, nil
}

func (s *bookingServiceImpl) GetBookingByCode(ctx context.Context, code string) (*response.BookingResponse, error) {
	booking, err := s.bookingRepo.FindByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	resp := response.ToBookingResponse(booking)
	return &resp, nil
}

func (s *bookingServiceImpl) GetBookingByIDOrCode(ctx context.Context, identifier string) (*response.BookingResponse, error) {
	if id, err := strconv.Atoi(identifier); err == nil {
		return s.GetBookingByID(ctx, id)
	}
	return s.GetBookingByCode(ctx, identifier)
}

func (s *bookingServiceImpl) GetMyBookings(ctx context.Context) ([]response.BookingResponse, error) {
	authCtx, ok := auth.FromContext(ctx)
	if !ok || authCtx.UserID <= 0 {
		return []response.BookingResponse{}, nil
	}

	bookings, err := s.bookingRepo.FindByUserID(ctx, authCtx.UserID)
	if err != nil {
		return nil, err
	}

	return response.ToBookingResponses(bookings), nil
}
