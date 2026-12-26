package app

import (
	"github.com/davidcm146/bus-booking-be/configs"
	"github.com/davidcm146/bus-booking-be/internal/module"
	"github.com/davidcm146/bus-booking-be/internal/router"
	"github.com/davidcm146/bus-booking-be/internal/worker"
	"gorm.io/gorm"
)

// Container holds all modules and provides handler references for routing.
type Container struct {
	user     *module.UserModule
	auth     *module.AuthModule
	trip     *module.TripModule
	area     *module.AdministrativeAreaModule
	booking  *module.BookingModule
	handlers *router.Handlers
}

// NewContainer builds the DI graph: each module wires
func NewContainer(db *gorm.DB, cfg *configs.Config) *Container {
	c := &Container{
		user:    module.NewUserModule(db),
		auth:    module.NewAuthModule(db, cfg.JWT, cfg.OAuth),
		trip:    module.NewTripModule(db),
		area:    module.NewAdministrativeAreaModule(db),
		booking: module.NewBookingModule(db),
	}

	c.handlers = &router.Handlers{
		User:    c.user.Handler,
		Auth:    c.auth.Handler,
		Trip:    c.trip.Handler,
		Area:    c.area.Handler,
		Booking: c.booking.Handler,

		CurrentRole: c.user.CurrentRole,
	}

	return c
}

// Workers returns the background jobs to run next to the HTTP server.
func (c *Container) Workers() []worker.Worker {
	return []worker.Worker{
		c.booking.Expiry,
	}
}

func (c *Container) Handlers() *router.Handlers {
	return c.handlers
}
