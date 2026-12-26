package repository

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/database"
	"github.com/davidcm146/bus-booking-be/internal/shared/dberror"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type seatInventoryRepositoryImpl struct {
	db *gorm.DB
}

func NewSeatInventoryRepository(db *gorm.DB) SeatInventoryRepository {
	return &seatInventoryRepositoryImpl{db: db}
}

func (r *seatInventoryRepositoryImpl) FindByTrip(ctx context.Context, tripID int) ([]model.SeatInventory, error) {
	var seats []model.SeatInventory
	if err := database.DB(ctx, r.db).Where("trip_id = ?", tripID).Order("floor, row_no, column_no, id").Find(&seats).Error; err != nil {
		return nil, dberror.Translate(err, i18n.KeySeatFailedFetch)
	}
	return seats, nil
}

func (r *seatInventoryRepositoryImpl) FindByTripAndSeatNos(ctx context.Context, tripID int, seatNos []string) ([]model.SeatInventory, error) {
	var seats []model.SeatInventory
	err := database.DB(ctx, r.db).
		Where("trip_id = ? AND seat_no IN ?", tripID, seatNos).
		Order("seat_no").Find(&seats).Error
	if err != nil {
		return nil, dberror.Translate(err, i18n.KeySeatFailedFetch)
	}
	return seats, nil
}

// Hold takes every requested seat or none. SKIP LOCKED makes the loser of a race
// fail immediately instead of waiting, so concurrent holds cannot deadlock.
func (r *seatInventoryRepositoryImpl) Hold(ctx context.Context, h SeatHold) error {
	db := database.DB(ctx, r.db)
	free := db.Session(&gorm.Session{NewDB: true}).Model(&model.SeatInventory{}).Select("id").
		Where("trip_id = ? AND seat_no IN ? AND status = ?", h.TripID, h.SeatNos, model.SeatStatusAvailable).
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"})

	res := db.Model(&model.SeatInventory{}).Where("id IN (?)", free).Updates(map[string]any{
		"status":          model.SeatStatusHeld,
		"held_until":      h.Until,
		"held_by_user_id": h.UserID,
		"booking_id":      h.BookingID,
	})
	if res.Error != nil {
		return dberror.Translate(res.Error, i18n.KeySeatFailedUpdate)
	}
	if int(res.RowsAffected) != len(h.SeatNos) {
		return apperror.Conflict(i18n.KeySeatUnavailable)
	}
	return nil
}

func (r *seatInventoryRepositoryImpl) Confirm(ctx context.Context, bookingID int) (int, error) {
	res := database.DB(ctx, r.db).Model(&model.SeatInventory{}).
		Where("booking_id = ? AND status = ?", bookingID, model.SeatStatusHeld).
		Updates(map[string]any{"status": model.SeatStatusBooked, "held_until": nil})
	if res.Error != nil {
		return 0, dberror.Translate(res.Error, i18n.KeySeatFailedUpdate)
	}
	return int(res.RowsAffected), nil
}

func (r *seatInventoryRepositoryImpl) Release(ctx context.Context, bookingID int) (int, error) {
	res := database.DB(ctx, r.db).Model(&model.SeatInventory{}).
		Where("booking_id = ? AND status = ?", bookingID, model.SeatStatusHeld).
		Updates(map[string]any{"status": model.SeatStatusAvailable, "held_until": nil, "held_by_user_id": nil, "booking_id": nil})
	if res.Error != nil {
		return 0, dberror.Translate(res.Error, i18n.KeySeatFailedUpdate)
	}
	return int(res.RowsAffected), nil
}
