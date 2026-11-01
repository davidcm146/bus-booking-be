package response

import (
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
)

// BookingResponse represents the outbound representation of a booking.
type BookingResponse struct {
	ID               int                      `json:"id"`
	BookingCode      string                   `json:"bookingCode"`
	UserID           *int                     `json:"userId,omitempty"`
	TripID           int                      `json:"tripId"`
	Trip             model.TripSnapshot       `json:"trip"`
	Seats            []model.BookingSeatItem  `json:"seats"`
	ContactInfo      model.BookingContactInfo `json:"contactInfo"`
	TotalAmount      int64                    `json:"totalAmount"`
	BookedSeatsCount int                      `json:"bookedSeatsCount"`
	Status           string                   `json:"status"`
	PaymentStatus    string                   `json:"paymentStatus"`
	CreatedAt        time.Time                `json:"createdAt"`
}

// ToBookingResponse maps a domain Booking model to an outbound response DTO.
func ToBookingResponse(b *model.Booking) BookingResponse {
	return BookingResponse{
		ID:               b.ID,
		BookingCode:      b.BookingCode,
		UserID:           b.UserID,
		TripID:           b.TripID,
		Trip:             b.TripSnapshot.Data,
		Seats:            b.SeatsSnapshot.Data,
		ContactInfo:      b.ContactInfo.Data,
		TotalAmount:      b.TotalAmount,
		BookedSeatsCount: b.BookedSeatsCount,
		Status:           string(b.Status),
		PaymentStatus:    string(b.PaymentStatus),
		CreatedAt:        b.CreatedAt,
	}
}

// ToBookingResponses maps a slice of Booking domain models to response DTOs.
func ToBookingResponses(bookings []model.Booking) []BookingResponse {
	res := make([]BookingResponse, len(bookings))
	for i := range bookings {
		res[i] = ToBookingResponse(&bookings[i])
	}
	return res
}
