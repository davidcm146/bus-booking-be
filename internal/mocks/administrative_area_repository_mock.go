package mocks

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/stretchr/testify/mock"
)

// MockAdministrativeAreaRepository is a testify mock for repository.AdministrativeAreaRepository.
type MockAdministrativeAreaRepository struct {
	mock.Mock
}

func (m *MockAdministrativeAreaRepository) SearchRoots(ctx context.Context, filter repository.AdministrativeAreaSearchFilter) ([]model.AdministrativeArea, error) {
	ret := m.Called(ctx, filter)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).([]model.AdministrativeArea), ret.Error(1)
}
