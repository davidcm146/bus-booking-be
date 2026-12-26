package request

// BookingSeatRequest identifies one seat to book. The price is set by the
// server from the trip, never taken from the client.
type BookingSeatRequest struct {
	SeatNo string `json:"seatNo" binding:"required"`
	Floor  int    `json:"floor" binding:"required,gte=1"`
}

// BookingContactInfoRequest holds primary contact information for a booking.
type BookingContactInfoRequest struct {
	Name  string `json:"name" binding:"required,max=255"`
	Phone string `json:"phone" binding:"required,phone"`
	Email string `json:"email" binding:"omitempty,email,max=320"`
}

// CreateBookingRequest is the payload for creating a new booking.
type CreateBookingRequest struct {
	TripID        int                       `json:"tripId" binding:"required"`
	Seats         []BookingSeatRequest      `json:"seats" binding:"required,min=1,max=5,unique=SeatNo,dive"`
	ContactInfo   BookingContactInfoRequest `json:"contactInfo"`
	PaymentMethod string                    `json:"paymentMethod"`
}

// LookupBookingRequest lets a guest open a booking: the code alone is not enough.
type LookupBookingRequest struct {
	BookingCode string `json:"bookingCode" binding:"required"`
	Phone       string `json:"phone" binding:"required,phone"`
}

// CancelBookingRequest carries the contact phone when a guest cancels by booking code.
type CancelBookingRequest struct {
	Phone string `json:"phone" binding:"omitempty,phone"`
}
