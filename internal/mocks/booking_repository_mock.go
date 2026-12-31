package mocks

import (
	"context"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/stretchr/testify/mock"
)

// MockBookingRepository is a testify mock for repository.BookingRepository.
type MockBookingRepository struct {
	mock.Mock
}

func (m *MockBookingRepository) Create(ctx context.Context, b *model.Booking) error {
	return m.Called(ctx, b).Error(0)
}

func (m *MockBookingRepository) FindByID(ctx context.Context, id int) (*model.Booking, error) {
	ret := m.Called(ctx, id)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).(*model.Booking), ret.Error(1)
}

func (m *MockBookingRepository) FindByCode(ctx context.Context, code string) (*model.Booking, error) {
	ret := m.Called(ctx, code)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).(*model.Booking), ret.Error(1)
}

func (m *MockBookingRepository) FindByUserID(ctx context.Context, userID, limit, offset int) ([]model.Booking, error) {
	ret := m.Called(ctx, userID, limit, offset)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).([]model.Booking), ret.Error(1)
}

func (m *MockBookingRepository) LockByID(ctx context.Context, id int) (*model.Booking, error) {
	ret := m.Called(ctx, id)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).(*model.Booking), ret.Error(1)
}

func (m *MockBookingRepository) UpdateStatus(ctx context.Context, b *model.Booking) error {
	return m.Called(ctx, b).Error(0)
}

func (m *MockBookingRepository) ReleaseExpired(ctx context.Context, now time.Time, limit int) (int, error) {
	ret := m.Called(ctx, now, limit)
	return ret.Int(0), ret.Error(1)
}
