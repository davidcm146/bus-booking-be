package repository_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/service"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/database"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

type flow struct {
	db     *gorm.DB
	svc    service.BookingService
	repo   repository.BookingRepository
	tripID int
}

// newFlow creates its own trip with seats A1..A10 and removes everything afterwards.
func newFlow(t *testing.T) *flow {
	t.Helper()
	dsn := os.Getenv("PG")
	if dsn == "" {
		dsn = "postgres://postgres:10042003@localhost:5432/bus_booking?sslmode=disable"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Discard})
	require.NoError(t, err)

	var routeID, vehicleID, tripID int
	require.NoError(t, db.Raw(`INSERT INTO routes (operator_id, origin_id, destination_id, name, status)
		VALUES (1, 1, 2, '{"vi":"Test"}', 'active') RETURNING id`).Scan(&routeID).Error)
	require.NoError(t, db.Raw(`INSERT INTO vehicles (operator_id, plate_number, type, total_seats, status)
		VALUES (1, ?, 'seat', 10, 'active') RETURNING id`, fmt.Sprintf("T-%d", time.Now().UnixNano())).Scan(&vehicleID).Error)
	require.NoError(t, db.Raw(`INSERT INTO trips (operator_id, route_id, vehicle_id, origin_id, destination_id, departure_time, base_price, status, available_seats_count)
		VALUES (1, ?, ?, 1, 2, now() + interval '1 day', 100000, 'scheduled', 10) RETURNING id`, routeID, vehicleID).Scan(&tripID).Error)
	require.NoError(t, db.Exec(`INSERT INTO seat_inventories (trip_id, seat_no, floor, price, status)
		SELECT ?, 'A' || g, 1, 100000, 'available' FROM generate_series(1, 10) g`, tripID).Error)
	t.Cleanup(func() {
		db.Exec("DELETE FROM seat_inventories WHERE trip_id = ?", tripID)
		db.Exec("DELETE FROM bookings WHERE trip_id = ?", tripID)
		db.Exec("DELETE FROM trips WHERE id = ?", tripID)
		db.Exec("DELETE FROM vehicles WHERE id = ?", vehicleID)
		db.Exec("DELETE FROM routes WHERE id = ?", routeID)
	})

	repo := repository.NewBookingRepository(db)
	return &flow{db: db, repo: repo, tripID: tripID, svc: service.NewBookingService(database.NewTxManager(db), repo,
		repository.NewTripRepository(db), repository.NewSeatInventoryRepository(db),
		repository.NewRouteRepository(db), repository.NewVehicleRepository(db))}
}

func (f *flow) book(seatNos ...string) (int, error) {
	req := request.CreateBookingRequest{TripID: f.tripID,
		ContactInfo: request.BookingContactInfoRequest{Name: "Test", Phone: "0901234567"}}
	for _, no := range seatNos {
		req.Seats = append(req.Seats, request.BookingSeatRequest{SeatNo: no, Floor: 1})
	}
	resp, err := f.svc.CreateBooking(context.Background(), req)
	if err != nil {
		return 0, err
	}
	return resp.ID, nil
}

// requireCounts checks the trip counters and that seat_inventories agrees with them.
func (f *flow) requireCounts(t *testing.T, available, held, booked int) {
	t.Helper()
	var counters, seats [3]int
	require.NoError(t, f.db.Raw("SELECT available_seats_count, held_seats_count, booked_seats_count FROM trips WHERE id = ?", f.tripID).
		Row().Scan(&counters[0], &counters[1], &counters[2]))
	require.NoError(t, f.db.Raw(`SELECT count(*) FILTER (WHERE status = 'available'), count(*) FILTER (WHERE status = 'held'),
		count(*) FILTER (WHERE status = 'booked') FROM seat_inventories WHERE trip_id = ?`, f.tripID).
		Row().Scan(&seats[0], &seats[1], &seats[2]))
	require.Equal(t, [3]int{available, held, booked}, counters, "trip counters")
	require.Equal(t, counters, seats, "seat_inventories")
}

func TestBookingFlow_ConcurrentBookingsNeverOversell(t *testing.T) {
	f := newFlow(t)
	var wg sync.WaitGroup
	var won, conflicts atomic.Int32
	for i := range 40 {
		seats := []string{"A1", "A2"}
		if i%2 == 1 {
			seats = []string{"A2", "A1"}
		}
		wg.Go(func() {
			_, err := f.book(seats...)
			if err == nil {
				won.Add(1)
				return
			}
			if appErr, ok := err.(*apperror.AppError); ok && appErr.HTTPStatus == 409 {
				conflicts.Add(1)
			}
		})
	}
	wg.Wait()

	require.Equal(t, int32(1), won.Load())
	require.Equal(t, int32(39), conflicts.Load(), "every loser gets a clean 409")
	f.requireCounts(t, 8, 2, 0)

	var bookings int64
	require.NoError(t, f.db.Table("bookings").Where("trip_id = ?", f.tripID).Count(&bookings).Error)
	require.Equal(t, int64(1), bookings, "losers leave no booking behind")
}

func TestBookingFlow_Lifecycle(t *testing.T) {
	ctx := context.Background()

	t.Run("confirm is idempotent", func(t *testing.T) {
		f := newFlow(t)
		id, err := f.book("A1", "A2")
		require.NoError(t, err)
		require.NoError(t, f.svc.ConfirmBooking(ctx, id))
		require.NoError(t, f.svc.ConfirmBooking(ctx, id))
		f.requireCounts(t, 8, 0, 2)
	})

	t.Run("expired hold goes back on sale and cannot be paid", func(t *testing.T) {
		f := newFlow(t)
		id, err := f.book("A1")
		require.NoError(t, err)
		require.NoError(t, f.db.Exec("UPDATE bookings SET expired_at = now() - interval '1 minute' WHERE id = ?", id).Error)

		n, err := f.repo.ReleaseExpired(ctx, time.Now(), 100)
		require.NoError(t, err)
		require.GreaterOrEqual(t, n, 1)
		f.requireCounts(t, 10, 0, 0)
		require.Error(t, f.svc.ConfirmBooking(ctx, id))

		_, err = f.book("A1")
		require.NoError(t, err)
	})

	t.Run("a drifted trip counter is logged and the seat still freed", func(t *testing.T) {
		f := newFlow(t)
		id, err := f.book("A1")
		require.NoError(t, err)
		require.NoError(t, f.db.Exec("UPDATE bookings SET expired_at = now() - interval '1 minute' WHERE id = ?", id).Error)
		require.NoError(t, f.db.Exec("UPDATE trips SET held_seats_count = 0 WHERE id = ?", f.tripID).Error)

		var logs bytes.Buffer
		previous := slog.Default()
		slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
		t.Cleanup(func() { slog.SetDefault(previous) })

		_, err = f.repo.ReleaseExpired(ctx, time.Now(), 100)
		require.NoError(t, err)
		require.Contains(t, logs.String(), fmt.Sprintf("trip_ids=%d", f.tripID))
		_, err = f.repo.FindByID(ctx, id)
		require.NoError(t, err)
		var status string
		require.NoError(t, f.db.Raw("SELECT status FROM seat_inventories WHERE trip_id = ? AND seat_no = 'A1'", f.tripID).Scan(&status).Error)
		require.Equal(t, "available", status)
	})

	t.Run("cancelling frees the seats at once", func(t *testing.T) {
		f := newFlow(t)
		id, err := f.book("A1", "A2")
		require.NoError(t, err)
		b, err := f.repo.FindByID(ctx, id)
		require.NoError(t, err)

		require.NoError(t, f.svc.CancelBooking(ctx, b.BookingCode, "0901234567"))
		require.NoError(t, f.svc.CancelBooking(ctx, b.BookingCode, "0901234567"), "a repeat is harmless")
		f.requireCounts(t, 10, 0, 0)
		require.Error(t, f.svc.ConfirmBooking(ctx, id))

		_, err = f.book("A1", "A2")
		require.NoError(t, err)
	})

	t.Run("a paid booking cannot be cancelled here", func(t *testing.T) {
		f := newFlow(t)
		id, err := f.book("A1")
		require.NoError(t, err)
		b, err := f.repo.FindByID(ctx, id)
		require.NoError(t, err)
		require.NoError(t, f.svc.ConfirmBooking(ctx, id))

		require.ErrorContains(t, f.svc.CancelBooking(ctx, b.BookingCode, "0901234567"), i18n.KeyBookingNotPending)
		f.requireCounts(t, 9, 0, 1)
	})

	t.Run("the seat map shows held and free seats", func(t *testing.T) {
		f := newFlow(t)
		_, err := f.book("A1")
		require.NoError(t, err)

		seats, err := service.NewTripService(repository.NewTripRepository(f.db), repository.NewSeatInventoryRepository(f.db)).GetTripSeats(ctx, f.tripID)
		require.NoError(t, err)
		require.Len(t, seats, 10)
		for _, s := range seats {
			want := model.SeatStatusAvailable
			if s.SeatNo == "A1" {
				want = model.SeatStatusHeld
			}
			require.Equal(t, want, s.Status, s.SeatNo)
		}
	})

	t.Run("unknown seat is rejected", func(t *testing.T) {
		f := newFlow(t)
		_, err := f.book("Z9")
		require.Error(t, err)
		f.requireCounts(t, 10, 0, 0)
	})
}

func TestBookingFlow_PaymentRacingExpiryStaysConsistent(t *testing.T) {
	f := newFlow(t)
	ctx := context.Background()
	var ids []int
	for i := range 10 {
		id, err := f.book(fmt.Sprintf("A%d", i+1))
		require.NoError(t, err)
		ids = append(ids, id)
	}

	// Holds end while payments arrive, so either side can win each booking.
	require.NoError(t, f.db.Exec("UPDATE bookings SET expired_at = ? WHERE trip_id = ?", time.Now().Add(30*time.Millisecond), f.tripID).Error)
	var wg sync.WaitGroup
	var paid atomic.Int32
	for i, id := range ids {
		wg.Go(func() {
			time.Sleep(time.Duration(i) * 6 * time.Millisecond)
			if f.svc.ConfirmBooking(ctx, id) == nil {
				paid.Add(1)
			}
		})
	}
	for range 3 {
		wg.Go(func() {
			for range 20 {
				_, _ = f.repo.ReleaseExpired(ctx, time.Now(), 100)
				time.Sleep(4 * time.Millisecond)
			}
		})
	}
	wg.Wait()
	_, err := f.repo.ReleaseExpired(ctx, time.Now(), 100)
	require.NoError(t, err)

	booked := int(paid.Load())
	f.requireCounts(t, 10-booked, 0, booked)
}

func TestBookingFlow_CancelRacingPaymentStaysConsistent(t *testing.T) {
	f := newFlow(t)
	ctx := context.Background()
	var wg sync.WaitGroup
	var paid, cancelled atomic.Int32
	for i := range 10 {
		id, err := f.book(fmt.Sprintf("A%d", i+1))
		require.NoError(t, err)
		b, err := f.repo.FindByID(ctx, id)
		require.NoError(t, err)
		wg.Go(func() {
			if f.svc.ConfirmBooking(ctx, id) == nil {
				paid.Add(1)
			}
		})
		wg.Go(func() {
			if f.svc.CancelBooking(ctx, b.BookingCode, "0901234567") == nil {
				cancelled.Add(1)
			}
		})
	}
	wg.Wait()

	require.Equal(t, int32(10), paid.Load()+cancelled.Load(), "each booking is either paid or cancelled")
	f.requireCounts(t, int(cancelled.Load()), 0, int(paid.Load()))
}
