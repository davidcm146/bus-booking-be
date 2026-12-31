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

type routeRepositoryImpl struct {
	db *gorm.DB
}

// NewRouteRepository creates a new GORM-backed RouteRepository.
func NewRouteRepository(db *gorm.DB) RouteRepository {
	return &routeRepositoryImpl{db: db}
}

func (r *routeRepositoryImpl) FindByID(ctx context.Context, id int) (*model.Route, error) {
	var route model.Route
	if err := r.db.WithContext(ctx).Where("routes.deleted = ?", false).First(&route, "routes.id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound(i18n.KeyRouteNotFound)
		}
		return nil, dberror.Translate(err, i18n.KeyRouteFailedFind)
	}
	return &route, nil
}
