package worker

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/require"
)

type releaserFunc func(ctx context.Context, call int) (int, error)

type fakeReleaser struct {
	calls int
	fn    releaserFunc
}

func (f *fakeReleaser) ReleaseExpired(ctx context.Context, _ time.Time, _ int) (int, error) {
	f.calls++
	return f.fn(ctx, f.calls)
}

func TestBookingExpiry_Run(t *testing.T) {
	tests := []struct {
		name      string
		fn        releaserFunc
		runFor    time.Duration
		wantCalls int
	}{
		{"runs at start and on every tick", func(context.Context, int) (int, error) { return 0, nil }, 65 * time.Second, 3},
		{"full batches are drained without waiting for a tick", func(_ context.Context, call int) (int, error) {
			if call <= 2 {
				return 100, nil
			}
			return 5, nil
		}, time.Second, 3},
		{"an error is retried on the next tick", func(_ context.Context, call int) (int, error) {
			if call == 1 {
				return 0, errors.New("db down")
			}
			return 0, nil
		}, 31 * time.Second, 2},
		{"a stuck query times out and the worker carries on", func(ctx context.Context, call int) (int, error) {
			if call == 1 {
				<-ctx.Done()
				return 0, ctx.Err()
			}
			return 0, nil
		}, 31 * time.Second, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				repo := &fakeReleaser{fn: tt.fn}
				stopped := make(chan struct{})
				go func() {
					NewBookingExpiry(repo, 30*time.Second, 100).Run(ctx)
					close(stopped)
				}()

				time.Sleep(tt.runFor)
				synctest.Wait()
				require.Equal(t, tt.wantCalls, repo.calls)

				cancel()
				<-stopped
			})
		})
	}
}
