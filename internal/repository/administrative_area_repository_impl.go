package repository

import (
	"context"
	"strings"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/davidcm146/bus-booking-be/internal/shared/dberror"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/utils"
	"gorm.io/gorm"
)

const areaNameMatch = "lower(COALESCE(administrative_areas.name ->> 'vi', '')) LIKE ? OR lower(COALESCE(administrative_areas.name ->> 'en', '')) LIKE ?"

type administrativeAreaRepositoryImpl struct {
	db *gorm.DB
}

func NewAdministrativeAreaRepository(db *gorm.DB) AdministrativeAreaRepository {
	return &administrativeAreaRepositoryImpl{db: db}
}

func (r *administrativeAreaRepositoryImpl) SearchRoots(ctx context.Context, f AdministrativeAreaSearchFilter) ([]model.AdministrativeArea, error) {
	q := r.db.WithContext(ctx).
		Where("administrative_areas.deleted = ?", false).
		Where("administrative_areas.parent_id IS NULL")
	if f.Search != "" {
		pattern := "%" + utils.EscapeLike(strings.ToLower(f.Search)) + "%"
		q = q.Where(areaNameMatch, pattern, pattern)
	}

	if f.Limit <= 0 {
		f.Limit = constant.DefaultAreaPageSize
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	var areas []model.AdministrativeArea
	err := q.Order("administrative_areas.code, administrative_areas.id").Limit(f.Limit).Offset(f.Offset).Find(&areas).Error
	if err != nil {
		return nil, dberror.Translate(err, i18n.KeyAreaFailedFetch)
	}
	return areas, nil
}
