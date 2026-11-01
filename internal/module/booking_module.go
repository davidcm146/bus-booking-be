package module

import (
	"github.com/davidcm146/bus-booking-be/internal/handler"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/service"
	"gorm.io/gorm"
)

// BookingModule encapsulates dependencies for the booking domain.
type BookingModule struct {
	Handler *handler.BookingHandler
	Service service.BookingService
}

// NewBookingModule creates and wires a new BookingModule.
func NewBookingModule(db *gorm.DB) *BookingModule {
	bookingRepo := repository.NewBookingRepository(db)
	tripRepo := repository.NewTripRepository(db)
	svc := service.NewBookingService(bookingRepo, tripRepo)
	return &BookingModule{
		Handler: handler.NewBookingHandler(svc),
		Service: svc,
	}
}
