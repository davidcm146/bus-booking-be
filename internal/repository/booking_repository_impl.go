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

type bookingRepositoryImpl struct {
	db *gorm.DB
}

// NewBookingRepository returns a GORM-backed BookingRepository implementation.
func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepositoryImpl{db: db}
}

func (r *bookingRepositoryImpl) Create(ctx context.Context, b *model.Booking) error {
	if err := r.db.WithContext(ctx).Create(b).Error; err != nil {
		return dberror.Translate(err, i18n.KeyBookingFailedCreate)
	}
	return nil
}

func (r *bookingRepositoryImpl) FindByID(ctx context.Context, id int) (*model.Booking, error) {
	var b model.Booking
	if err := r.db.WithContext(ctx).Where("id = ? AND deleted = ?", id, false).First(&b).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound(i18n.KeyBookingNotFound)
		}
		return nil, dberror.Translate(err, i18n.KeyBookingFailedFind)
	}
	return &b, nil
}

func (r *bookingRepositoryImpl) FindByCode(ctx context.Context, code string) (*model.Booking, error) {
	var b model.Booking
	if err := r.db.WithContext(ctx).Where("booking_code = ? AND deleted = ?", code, false).First(&b).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound(i18n.KeyBookingNotFound)
		}
		return nil, dberror.Translate(err, i18n.KeyBookingFailedFind)
	}
	return &b, nil
}

func (r *bookingRepositoryImpl) FindByUserID(ctx context.Context, userID int) ([]model.Booking, error) {
	var bookings []model.Booking
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND deleted = ?", userID, false).
		Order("created_at DESC").
		Find(&bookings).Error; err != nil {
		return nil, dberror.Translate(err, i18n.KeyBookingFailedFetch)
	}
	return bookings, nil
}
