package mocks

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/stretchr/testify/mock"
)

// MockAdministrativeAreaService is a testify mock for service.AdministrativeAreaService.
type MockAdministrativeAreaService struct {
	mock.Mock
}

func (m *MockAdministrativeAreaService) SearchAreas(ctx context.Context, req request.SearchAdministrativeAreasRequest) ([]response.AdministrativeAreaResponse, error) {
	ret := m.Called(ctx, req)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).([]response.AdministrativeAreaResponse), ret.Error(1)
}
