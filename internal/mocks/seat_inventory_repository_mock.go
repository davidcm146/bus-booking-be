package mocks

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/stretchr/testify/mock"
)

type MockSeatInventoryRepository struct {
	mock.Mock
}

func (m *MockSeatInventoryRepository) FindByTripAndSeatNos(ctx context.Context, tripID int, seatNos []string) ([]model.SeatInventory, error) {
	ret := m.Called(ctx, tripID, seatNos)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).([]model.SeatInventory), ret.Error(1)
}

func (m *MockSeatInventoryRepository) FindByTrip(ctx context.Context, tripID int) ([]model.SeatInventory, error) {
	ret := m.Called(ctx, tripID)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).([]model.SeatInventory), ret.Error(1)
}

func (m *MockSeatInventoryRepository) Release(ctx context.Context, bookingID int) (int, error) {
	ret := m.Called(ctx, bookingID)
	return ret.Int(0), ret.Error(1)
}

func (m *MockSeatInventoryRepository) Hold(ctx context.Context, h repository.SeatHold) error {
	return m.Called(ctx, h).Error(0)
}

func (m *MockSeatInventoryRepository) Confirm(ctx context.Context, bookingID int) (int, error) {
	ret := m.Called(ctx, bookingID)
	return ret.Int(0), ret.Error(1)
}

// FakeTxManager runs fn directly, without a database.
type FakeTxManager struct{}

func (FakeTxManager) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
