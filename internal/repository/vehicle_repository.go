package repository

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/model"
)

// VehicleRepository reads the vehicles table.
type VehicleRepository interface {
	FindByID(ctx context.Context, id int) (*model.Vehicle, error)
}
