package repository

import (
	"context"
	"errors"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/dberror"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"gorm.io/gorm"
)

type vehicleRepositoryImpl struct {
	db *gorm.DB
}

// NewVehicleRepository creates a new GORM-backed VehicleRepository.
func NewVehicleRepository(db *gorm.DB) VehicleRepository {
	return &vehicleRepositoryImpl{db: db}
}

func (r *vehicleRepositoryImpl) FindByID(ctx context.Context, id int) (*model.Vehicle, error) {
	var vehicle model.Vehicle
	if err := r.db.WithContext(ctx).Where("vehicles.deleted = ?", false).First(&vehicle, "vehicles.id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound(i18n.KeyVehicleNotFound)
		}
		return nil, dberror.Translate(err, i18n.KeyVehicleFailedFind)
	}
	return &vehicle, nil
}
