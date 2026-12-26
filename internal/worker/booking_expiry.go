package worker

import (
	"context"
	"log/slog"
	"time"
)

const releaseTimeout = 10 * time.Second

type expiredReleaser interface {
	ReleaseExpired(ctx context.Context, now time.Time, limit int) (int, error)
}

// BookingExpiry returns the seats of unpaid bookings to sale once their hold ends.
type BookingExpiry struct {
	repo     expiredReleaser
	interval time.Duration
	batch    int
}

func NewBookingExpiry(repo expiredReleaser, interval time.Duration, batch int) *BookingExpiry {
	return &BookingExpiry{repo: repo, interval: interval, batch: batch}
}

// Run blocks until ctx is cancelled. A failed tick is logged and retried on the next one.
func (w *BookingExpiry) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		w.drain(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *BookingExpiry) drain(ctx context.Context) {
	for ctx.Err() == nil {
		n, err := w.release(ctx)
		if err != nil {
			if ctx.Err() == nil {
				slog.ErrorContext(ctx, "release expired bookings", "error", err)
			}
			return
		}
		if n > 0 {
			slog.InfoContext(ctx, "released expired bookings", "count", n)
		}
		if n < w.batch {
			return
		}
	}
}

// release bounds one batch, so a stuck query cannot stall the worker forever.
func (w *BookingExpiry) release(ctx context.Context) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, releaseTimeout)
	defer cancel()
	return w.repo.ReleaseExpired(ctx, time.Now(), w.batch)
}
