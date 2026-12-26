package repository

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/model"
)

// RouteRepository reads the routes table.
type RouteRepository interface {
	FindByID(ctx context.Context, id int) (*model.Route, error)
}
