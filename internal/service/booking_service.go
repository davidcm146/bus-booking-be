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
	GetBookingByID(ctx context.Context, id int) (*response.BookingResponse, error)
	GetBookingByCode(ctx context.Context, code string) (*response.BookingResponse, error)
	GetBookingByIDOrCode(ctx context.Context, identifier string) (*response.BookingResponse, error)
	GetMyBookings(ctx context.Context) ([]response.BookingResponse, error)
}
