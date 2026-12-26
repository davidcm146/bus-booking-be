package model

import (
	"cmp"
	"slices"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/davidcm146/bus-booking-be/internal/utils"
)

// BookingStatus represents the state of a ticket booking.
type BookingStatus string

const (
	BookingStatusPending   BookingStatus = "pending"
	BookingStatusConfirmed BookingStatus = "confirmed"
	BookingStatusCancelled BookingStatus = "cancelled"
)

const (
	// CancelReasonExpired marks bookings cancelled because payment never arrived.
	CancelReasonExpired = "expired"
	// CancelReasonCustomer marks unpaid bookings the customer cancelled.
	CancelReasonCustomer = "customer"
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
type BookingSeat struct {
	SeatNo string `json:"seat_no"`
	Floor  int    `json:"floor"`
	Price  int64  `json:"price"`
}

// BookingTripSnapshot is the bookings.trip_snapshot JSONB document: the trip's
// searchable snapshot plus what the passenger needs on the ticket (stops, plate, times).
// The json tags describe the stored document's keys (snake_case), not the API output.
type BookingTripSnapshot struct {
	TripSnapshot
	TripID        int        `json:"trip_id"`
	DepartureTime time.Time  `json:"departure_time"`
	ArrivalTime   *time.Time `json:"arrival_time"`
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
	TripSnapshot     jsonb.JSON[BookingTripSnapshot]
	SeatsSnapshot    jsonb.JSON[[]BookingSeat]
	ExpiredAt        *time.Time
	CancelledAt      *time.Time
	CancelReason     *string
	CreatedAt        time.Time
	UpdatedAt        time.Time
	Deleted          bool
	DeletedAt        *time.Time
}

// NewBookingTripSnapshot freezes what the passenger booked: the trip's searchable
// snapshot extended with the route stops and the vehicle's plate/amenities.
// Times are stored in Asia/Ho_Chi_Minh.
func NewBookingTripSnapshot(t *Trip, routeSnap RouteSnapshot, v *Vehicle) BookingTripSnapshot {
	s := t.SearchableSnapshot.Data

	stops := slices.Clone(routeSnap.Stops)
	slices.SortFunc(stops, func(a, b RouteSnapshotStop) int { return cmp.Compare(a.Order, b.Order) })
	s.Route.Stops = stops
	s.Route.StopsCount = len(stops)

	s.Vehicle.ID = v.ID
	s.Vehicle.Type = v.Type
	s.Vehicle.TotalSeats = v.TotalSeats
	s.Vehicle.PlateNumber = v.PlateNumber
	s.Vehicle.Amenities = v.Amenities.Data

	var arrival *time.Time
	if t.ArrivalTime != nil {
		local := t.ArrivalTime.In(utils.BusinessLocation)
		arrival = &local
	}

	return BookingTripSnapshot{
		TripSnapshot:  s,
		TripID:        t.ID,
		DepartureTime: t.DepartureTime.In(utils.BusinessLocation),
		ArrivalTime:   arrival,
	}
}
