package repository

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/davidcm146/bus-booking-be/internal/shared/database"
	"github.com/davidcm146/bus-booking-be/internal/shared/dberror"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type bookingRepositoryImpl struct {
	db *gorm.DB
}

// NewBookingRepository returns a GORM-backed BookingRepository implementation.
func NewBookingRepository(db *gorm.DB) BookingRepository {
	return &bookingRepositoryImpl{db: db}
}

func (r *bookingRepositoryImpl) Create(ctx context.Context, b *model.Booking) error {
	if err := database.DB(ctx, r.db).Create(b).Error; err != nil {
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

func (r *bookingRepositoryImpl) FindByUserID(ctx context.Context, userID, limit, offset int) ([]model.Booking, error) {
	var bookings []model.Booking
	if err := r.db.WithContext(ctx).
		Where("user_id = ? AND deleted = ?", userID, false).
		Order("created_at DESC, id DESC").Limit(limit).Offset(offset).
		Find(&bookings).Error; err != nil {
		return nil, dberror.Translate(err, i18n.KeyBookingFailedFetch)
	}
	return bookings, nil
}

func (r *bookingRepositoryImpl) LockByID(ctx context.Context, id int) (*model.Booking, error) {
	var b model.Booking
	err := database.DB(ctx, r.db).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND deleted = ?", id, false).First(&b).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.NotFound(i18n.KeyBookingNotFound)
	}
	if err != nil {
		return nil, dberror.Translate(err, i18n.KeyBookingFailedFind)
	}
	return &b, nil
}

func (r *bookingRepositoryImpl) UpdateStatus(ctx context.Context, b *model.Booking) error {
	err := database.DB(ctx, r.db).Model(b).
		Select("Status", "PaymentStatus", "ExpiredAt", "CancelledAt", "CancelReason", "UpdatedAt").
		Updates(b).Error
	return dberror.Translate(err, i18n.KeyBookingFailedUpdate)
}

// Locks bookings, then seats, then trips: the same order as confirm. A trip whose
// counter is already too low keeps it, and is reported in drifted.
const releaseExpiredSQL = `
WITH expired AS (
	SELECT id FROM bookings
	WHERE status = @pending AND expired_at <= @now AND NOT deleted
	ORDER BY expired_at LIMIT @limit
	FOR UPDATE SKIP LOCKED
), released AS (
	UPDATE seat_inventories s
	SET status = @available, held_until = NULL, held_by_user_id = NULL, booking_id = NULL
	FROM expired e WHERE s.booking_id = e.id AND s.status = @held
	RETURNING s.trip_id
), per_trip AS (
	SELECT trip_id, count(*) AS n FROM released GROUP BY trip_id
), counters AS (
	UPDATE trips t
	SET available_seats_count = t.available_seats_count + p.n, held_seats_count = t.held_seats_count - p.n
	FROM per_trip p WHERE t.id = p.trip_id AND t.held_seats_count >= p.n
	RETURNING t.id
), cancelled AS (
	UPDATE bookings b
	SET status = @cancelled, cancelled_at = @now, cancel_reason = @reason, updated_at = @now
	FROM expired e WHERE b.id = e.id
	RETURNING b.id
)
SELECT (SELECT count(*) FROM cancelled) AS released,
	(SELECT coalesce(string_agg(trip_id::text, ','), '') FROM per_trip WHERE trip_id NOT IN (SELECT id FROM counters)) AS drifted`

func (r *bookingRepositoryImpl) ReleaseExpired(ctx context.Context, now time.Time, limit int) (int, error) {
	var result struct {
		Released int
		Drifted  string
	}
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Only one API instance runs the job at a time.
		var leader bool
		if err := tx.Raw("SELECT pg_try_advisory_xact_lock(?)", constant.LockBookingExpiry).Scan(&leader).Error; err != nil || !leader {
			return err
		}
		return tx.Raw(releaseExpiredSQL, map[string]any{
			"now": now, "limit": limit, "reason": model.CancelReasonExpired,
			"pending": model.BookingStatusPending, "cancelled": model.BookingStatusCancelled,
			"available": model.SeatStatusAvailable, "held": model.SeatStatusHeld,
		}).Scan(&result).Error
	})
	if err != nil {
		return 0, dberror.Translate(err, i18n.KeyBookingFailedUpdate)
	}
	if result.Drifted != "" {
		slog.ErrorContext(ctx, "trip seat counters disagree with seat_inventories", "trip_ids", result.Drifted)
	}
	return result.Released, nil
}
