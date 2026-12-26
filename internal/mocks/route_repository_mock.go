package mocks

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/stretchr/testify/mock"
)

// MockRouteRepository is a testify mock for repository.RouteRepository.
type MockRouteRepository struct {
	mock.Mock
}

func (m *MockRouteRepository) FindByID(ctx context.Context, id int) (*model.Route, error) {
	ret := m.Called(ctx, id)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).(*model.Route), ret.Error(1)
}
