package repository

import (
	"context"
	"errors"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/davidcm146/bus-booking-be/internal/shared/database"
	"github.com/davidcm146/bus-booking-be/internal/shared/dberror"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"gorm.io/gorm"
)

// areaWithChildren selects an administrative area and its direct children.
const areaWithChildren = "SELECT id FROM administrative_areas WHERE (id = ? OR parent_id = ?) AND NOT deleted"

type tripRepositoryImpl struct {
	db *gorm.DB
}

// NewTripRepository creates a new GORM-backed TripRepository.
func NewTripRepository(db *gorm.DB) TripRepository {
	return &tripRepositoryImpl{db: db}
}

func (r *tripRepositoryImpl) active(ctx context.Context) *gorm.DB {
	return r.db.WithContext(ctx).Where("trips.deleted = ?", false)
}

// matching applies the conditions shared by Search, Count and FindFacets.
func (r *tripRepositoryImpl) matching(ctx context.Context, f TripSearchFilter) *gorm.DB {
	q := r.active(ctx).Where("trips.status = ?", model.TripStatusScheduled)
	if f.OriginAreaID > 0 {
		q = q.Where("trips.origin_id IN ("+areaWithChildren+")", f.OriginAreaID, f.OriginAreaID)
	}
	if f.DestinationAreaID > 0 {
		q = q.Where("trips.destination_id IN ("+areaWithChildren+")", f.DestinationAreaID, f.DestinationAreaID)
	}
	if !f.DepartureFrom.IsZero() {
		q = q.Where("trips.departure_time >= ?", f.DepartureFrom)
	}
	if !f.DepartureTo.IsZero() {
		q = q.Where("trips.departure_time < ?", f.DepartureTo)
	}
	if !f.ArrivalFrom.IsZero() {
		q = q.Where("trips.arrival_time >= ?", f.ArrivalFrom)
	}
	if !f.ArrivalTo.IsZero() {
		q = q.Where("trips.arrival_time < ?", f.ArrivalTo)
	}

	if len(f.OperatorIDs) > 0 {
		q = q.Where("trips.operator_id IN ?", f.OperatorIDs)
	}
	if len(f.DepartureHours) > 0 {
		q = q.Where("extract(hour FROM trips.departure_time AT TIME ZONE ?) IN ?", constant.BusinessTimeZoneName, f.DepartureHours)
	}
	if f.MinPrice > 0 {
		q = q.Where("trips.base_price >= ?", f.MinPrice)
	}
	if f.MaxPrice > 0 {
		q = q.Where("trips.base_price <= ?", f.MaxPrice)
	}
	if f.MinSeats > 0 {
		q = q.Where("trips.available_seats_count >= ?", f.MinSeats)
	}
	if len(f.VehicleTypes) > 0 || len(f.Amenities) > 0 {
		q = q.Where("trips.vehicle_id IN (?)", r.matchingVehicles(ctx, f))
	}
	return q
}

func (r *tripRepositoryImpl) matchingVehicles(ctx context.Context, f TripSearchFilter) *gorm.DB {
	q := r.db.WithContext(ctx).Model(&model.Vehicle{}).Select("id")
	if len(f.VehicleTypes) > 0 {
		q = q.Where("type IN ?", f.VehicleTypes)
	}
	for _, name := range f.Amenities {
		q = q.Where("(amenities @> jsonb_build_object(?::text, true) OR amenities @> jsonb_build_array(?::text))", name, name)
	}
	return q
}

func (r *tripRepositoryImpl) Count(ctx context.Context, f TripSearchFilter) (int64, error) {
	var total int64
	if err := r.matching(ctx, f).Model(&model.Trip{}).Count(&total).Error; err != nil {
		return 0, dberror.Translate(err, i18n.KeyTripFailedFetch)
	}
	return total, nil
}

// tripOrders whitelists the sort values; each ends in id so pages never overlap.
var tripOrders = map[string]string{
	"departure_asc":  "trips.departure_time, trips.id",
	"departure_desc": "trips.departure_time DESC, trips.id",
	"price_asc":      "trips.base_price, trips.departure_time, trips.id",
	"price_desc":     "trips.base_price DESC, trips.departure_time, trips.id",
}

func (r *tripRepositoryImpl) FindFacets(ctx context.Context, f TripSearchFilter) ([]TripFacet, error) {
	var facets []TripFacet
	err := r.matching(ctx, f).Model(&model.Trip{}).
		Select("trips.operator_id, o.name AS operator_name, v.type AS vehicle_type, v.amenities, trips.base_price, trips.departure_time").
		Joins("JOIN operators o ON o.id = trips.operator_id").
		Joins("JOIN vehicles v ON v.id = trips.vehicle_id").
		Scan(&facets).Error
	if err != nil {
		return nil, dberror.Translate(err, i18n.KeyTripFailedFetch)
	}
	return facets, nil
}

func (r *tripRepositoryImpl) Search(ctx context.Context, f TripSearchFilter) ([]model.Trip, error) {
	if f.Limit <= 0 {
		f.Limit = constant.DefaultTripPageSize
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	order, ok := tripOrders[f.Sort]
	if !ok {
		order = tripOrders["departure_asc"]
	}

	var trips []model.Trip
	err := r.matching(ctx, f).Order(order).Limit(f.Limit).Offset(f.Offset).Find(&trips).Error
	if err != nil {
		return nil, dberror.Translate(err, i18n.KeyTripFailedFetch)
	}
	return trips, nil
}

func (r *tripRepositoryImpl) FindByID(ctx context.Context, id int) (*model.Trip, error) {
	var trip model.Trip
	if err := r.active(ctx).First(&trip, "trips.id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound(i18n.KeyTripNotFound)
		}
		return nil, dberror.Translate(err, i18n.KeyTripFailedFind)
	}
	return &trip, nil
}

// AdjustSeatCounts updates the counters copied from seat_inventories.
func (r *tripRepositoryImpl) AdjustSeatCounts(ctx context.Context, tripID int, d SeatCountDelta) error {
	res := database.DB(ctx, r.db).Model(&model.Trip{}).
		Where("id = ? AND available_seats_count + ? >= 0 AND held_seats_count + ? >= 0 AND booked_seats_count + ? >= 0",
			tripID, d.Available, d.Held, d.Booked).
		Updates(map[string]any{
			"available_seats_count": gorm.Expr("available_seats_count + ?", d.Available),
			"held_seats_count":      gorm.Expr("held_seats_count + ?", d.Held),
			"booked_seats_count":    gorm.Expr("booked_seats_count + ?", d.Booked),
		})
	if res.Error != nil {
		return dberror.Translate(res.Error, i18n.KeySeatFailedUpdate)
	}
	if res.RowsAffected == 0 {
		return apperror.Conflict(i18n.KeySeatUnavailable)
	}
	return nil
}
