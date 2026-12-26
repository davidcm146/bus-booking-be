package service

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
)

// BookingService provides operations for managing passenger bookings.
type BookingService interface {
	CreateBooking(ctx context.Context, req request.CreateBookingRequest) (*response.BookingResponse, error)
	// ConfirmBooking is called by the payment webhook after its signature is verified.
	ConfirmBooking(ctx context.Context, id int) error
	// MockPay confirms the caller's own booking without a payment. Only routed when PAYMENT_MOCK is on.
	MockPay(ctx context.Context, identifier string) (*response.BookingResponse, error)
	// CancelBooking frees the seats of an unpaid booking. Guests pass the booking code and contact phone.
	CancelBooking(ctx context.Context, identifier, phone string) error
	// GetBookingByIDOrCode returns the booking only to the user who made it.
	GetBookingByIDOrCode(ctx context.Context, identifier string) (*response.BookingResponse, error)
	// LookupBooking returns a booking to anyone who knows its code and contact phone.
	LookupBooking(ctx context.Context, req request.LookupBookingRequest) (*response.BookingResponse, error)
	GetMyBookings(ctx context.Context, req request.PageRequest) ([]response.BookingResponse, error)
}
