package module

import (
	"github.com/davidcm146/bus-booking-be/internal/handler"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/service"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/davidcm146/bus-booking-be/internal/shared/database"
	"github.com/davidcm146/bus-booking-be/internal/worker"
	"gorm.io/gorm"
)

// BookingModule encapsulates dependencies for the booking domain.
type BookingModule struct {
	Handler *handler.BookingHandler
	Service service.BookingService
	Expiry  *worker.BookingExpiry
}

// NewBookingModule creates and wires a new BookingModule.
func NewBookingModule(db *gorm.DB) *BookingModule {
	bookingRepo := repository.NewBookingRepository(db)
	tripRepo := repository.NewTripRepository(db)
	svc := service.NewBookingService(database.NewTxManager(db), bookingRepo, tripRepo,
		repository.NewSeatInventoryRepository(db), repository.NewRouteRepository(db), repository.NewVehicleRepository(db))
	return &BookingModule{
		Handler: handler.NewBookingHandler(svc),
		Service: svc,
		Expiry:  worker.NewBookingExpiry(bookingRepo, constant.BookingExpiryInterval, constant.BookingExpiryBatch),
	}
}
