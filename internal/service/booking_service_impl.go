package service

import (
	"context"
	"strconv"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/shared/auth"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/davidcm146/bus-booking-be/internal/utils"
)

type bookingServiceImpl struct {
	bookingRepo repository.BookingRepository
	tripRepo    repository.TripRepository
	now         func() time.Time
}

// NewBookingService constructs a new BookingService with dependencies.
func NewBookingService(bookingRepo repository.BookingRepository, tripRepo repository.TripRepository) BookingService {
	return &bookingServiceImpl{
		bookingRepo: bookingRepo,
		tripRepo:    tripRepo,
		now:         time.Now,
	}
}

func (s *bookingServiceImpl) CreateBooking(ctx context.Context, req request.CreateBookingRequest) (*response.BookingResponse, error) {
	trip, err := s.tripRepo.FindByID(ctx, req.TripID)
	if err != nil {
		return nil, err
	}

	var totalAmount int64
	seats := make([]model.BookingSeatItem, 0, len(req.Seats))
	for _, seat := range req.Seats {
		price := seat.Price
		if price <= 0 {
			price = trip.BasePrice
		}
		totalAmount += price
		seats = append(seats, model.BookingSeatItem{
			SeatLabel: seat.SeatLabel,
			Deck:      seat.Deck,
			Price:     price,
			Name:      seat.Name,
			Email:     seat.Email,
		})
	}

	var userID *int
	if authCtx, ok := auth.FromContext(ctx); ok && authCtx.UserID > 0 {
		uid := authCtx.UserID
		userID = &uid
	}

	bookingCode := utils.GenerateBookingCode()
	currentTime := s.now()

	booking := &model.Booking{
		BookingCode:      bookingCode,
		UserID:           userID,
		TripID:           trip.ID,
		OperatorID:       trip.OperatorID,
		Status:           model.BookingStatusConfirmed,
		PaymentStatus:    model.PaymentStatusPaid,
		TotalAmount:      totalAmount,
		BookedSeatsCount: len(seats),
		ContactInfo: jsonb.New(model.BookingContactInfo{
			Name:  req.ContactInfo.Name,
			Phone: req.ContactInfo.Phone,
			Email: req.ContactInfo.Email,
		}),
		TripSnapshot:  trip.SearchableSnapshot,
		SeatsSnapshot: jsonb.New(seats),
		CreatedAt:     currentTime,
		UpdatedAt:     currentTime,
	}

	if err := s.bookingRepo.Create(ctx, booking); err != nil {
		return nil, err
	}

	resp := response.ToBookingResponse(booking)
	return &resp, nil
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
