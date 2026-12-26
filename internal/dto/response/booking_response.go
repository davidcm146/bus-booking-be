package response

import (
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
)

// BookingResponse represents the outbound representation of a booking.
type BookingResponse struct {
	ID               int                        `json:"id"`
	BookingCode      string                     `json:"bookingCode"`
	UserID           *int                       `json:"userId,omitempty"`
	TripID           int                        `json:"tripId"`
	Trip             BookingTripResponse        `json:"trip"`
	Seats            []BookingSeatResponse      `json:"seats"`
	ContactInfo      BookingContactInfoResponse `json:"contactInfo"`
	TotalAmount      int64                      `json:"totalAmount"`
	BookedSeatsCount int                        `json:"bookedSeatsCount"`
	Status           string                     `json:"status"`
	PaymentStatus    string                     `json:"paymentStatus"`
	ExpiredAt        *time.Time                 `json:"expiredAt"`
	// RemainingSeconds is the time left to pay, so clients need not trust their own clock.
	RemainingSeconds int       `json:"remainingSeconds"`
	CreatedAt        time.Time `json:"createdAt"`
}

type BookingTripResponse struct {
	TripID        int                  `json:"tripId"`
	Operator      TripOperatorResponse `json:"operator"`
	Origin        TripEndpointResponse `json:"origin"`
	Destination   TripEndpointResponse `json:"destination"`
	Route         TripRouteResponse    `json:"route"`
	Vehicle       TripVehicleResponse  `json:"vehicle"`
	DepartureTime time.Time            `json:"departureTime"`
	ArrivalTime   *time.Time           `json:"arrivalTime"`
}

type BookingSeatResponse struct {
	SeatNo string `json:"seatNo"`
	Floor  int    `json:"floor"`
	Price  int64  `json:"price"`
}

type BookingContactInfoResponse struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

// ToBookingResponse maps a domain Booking model to an outbound response DTO.
func ToBookingResponse(b *model.Booking) BookingResponse {
	contact := b.ContactInfo.Data
	return BookingResponse{
		ID:               b.ID,
		BookingCode:      b.BookingCode,
		UserID:           b.UserID,
		TripID:           b.TripID,
		Trip:             toBookingTripResponse(b.TripSnapshot.Data),
		Seats:            toBookingSeatResponses(b.SeatsSnapshot.Data),
		ContactInfo:      BookingContactInfoResponse{Name: contact.Name, Phone: contact.Phone, Email: contact.Email},
		TotalAmount:      b.TotalAmount,
		BookedSeatsCount: b.BookedSeatsCount,
		Status:           string(b.Status),
		PaymentStatus:    string(b.PaymentStatus),
		ExpiredAt:        b.ExpiredAt,
		RemainingSeconds: remainingSeconds(b),
		CreatedAt:        b.CreatedAt,
	}
}

func remainingSeconds(b *model.Booking) int {
	if b.Status != model.BookingStatusPending || b.ExpiredAt == nil {
		return 0
	}
	return max(0, int(time.Until(*b.ExpiredAt).Seconds()))
}

// ToBookingResponses maps a slice of Booking domain models to response DTOs.
func ToBookingResponses(bookings []model.Booking) []BookingResponse {
	res := make([]BookingResponse, len(bookings))
	for i := range bookings {
		res[i] = ToBookingResponse(&bookings[i])
	}
	return res
}

func toBookingTripResponse(s model.BookingTripSnapshot) BookingTripResponse {
	return BookingTripResponse{
		TripID:        s.TripID,
		Operator:      toTripOperatorResponse(s.Operator),
		Origin:        toTripEndpointResponse(s.Origin),
		Destination:   toTripEndpointResponse(s.Destination),
		Route:         toTripRouteResponse(s.Route),
		Vehicle:       toTripVehicleResponse(s.Vehicle),
		DepartureTime: s.DepartureTime,
		ArrivalTime:   s.ArrivalTime,
	}
}

func toBookingSeatResponses(seats []model.BookingSeat) []BookingSeatResponse {
	res := make([]BookingSeatResponse, len(seats))
	for i, s := range seats {
		res[i] = BookingSeatResponse{SeatNo: s.SeatNo, Floor: s.Floor, Price: s.Price}
	}
	return res
}
