package request

// BookingSeatRequest identifies one seat to book. The price is set by the
// server from the trip, never taken from the client.
type BookingSeatRequest struct {
	SeatNo string `json:"seatNo" binding:"required"`
	Floor  int    `json:"floor" binding:"required,gte=1"`
}

// BookingContactInfoRequest holds primary contact information for a booking.
type BookingContactInfoRequest struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

// CreateBookingRequest is the payload for creating a new booking.
type CreateBookingRequest struct {
	TripID        int                       `json:"tripId" binding:"required"`
	Seats         []BookingSeatRequest      `json:"seats" binding:"required,min=1,unique=SeatNo,dive"`
	ContactInfo   BookingContactInfoRequest `json:"contactInfo"`
	PaymentMethod string                    `json:"paymentMethod"`
}
