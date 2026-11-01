package request

// BookingSeatRequest holds seat reservation parameters.
type BookingSeatRequest struct {
	SeatLabel string `json:"seatLabel" binding:"required"`
	Deck      string `json:"deck"`
	Price     int64  `json:"price"`
	Name      string `json:"name"`
	Email     string `json:"email"`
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
	Seats         []BookingSeatRequest      `json:"seats" binding:"required,min=1"`
	ContactInfo   BookingContactInfoRequest `json:"contactInfo"`
	PaymentMethod string                    `json:"paymentMethod"`
}
