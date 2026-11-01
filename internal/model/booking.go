package model

import (
	"time"

	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
)

// BookingStatus represents the state of a ticket booking.
type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
)

// PaymentStatus represents the payment state of a booking.
type PaymentStatus string

const (
	PaymentStatusPending PaymentStatus = "pending"
	PaymentStatusPaid    PaymentStatus = "paid"
	PaymentStatusFailed  PaymentStatus = "failed"
)

// BookingContactInfo holds passenger primary contact details.
type BookingContactInfo struct {
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Email string `json:"email"`
}

// BookingSeatItem holds information about each booked seat.
type BookingSeatItem struct {
	SeatLabel string `json:"seatLabel"`
	Deck      string `json:"deck,omitempty"`
	Price     int64  `json:"price"`
	Name      string `json:"name,omitempty"`
	Email     string `json:"email,omitempty"`
}

// Booking maps to the `bookings` database table.
type Booking struct {
	ID               int `gorm:"primaryKey"`
	BookingCode      string
	UserID           *int
	TripID           int
	OperatorID       int
	Status           BookingStatus
	PaymentStatus    PaymentStatus
	TotalAmount      int64
	BookedSeatsCount int
	ContactInfo      jsonb.JSON[BookingContactInfo]
	TripSnapshot     jsonb.JSON[TripSnapshot]
	SeatsSnapshot    jsonb.JSON[[]BookingSeatItem]
	ExpiredAt        *time.Time
	CancelledAt      *time.Time
	CancelReason     *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Deleted          bool
	DeletedAt        *time.Time
}
