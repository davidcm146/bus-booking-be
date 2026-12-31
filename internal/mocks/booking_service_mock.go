package mocks

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/stretchr/testify/mock"
)

// MockBookingService is a testify mock for service.BookingService.
type MockBookingService struct {
	mock.Mock
}

func (m *MockBookingService) CreateBooking(ctx context.Context, req request.CreateBookingRequest) (*response.BookingResponse, error) {
	ret := m.Called(ctx, req)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).(*response.BookingResponse), ret.Error(1)
}

func (m *MockBookingService) GetBookingByIDOrCode(ctx context.Context, identifier string) (*response.BookingResponse, error) {
	ret := m.Called(ctx, identifier)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).(*response.BookingResponse), ret.Error(1)
}

func (m *MockBookingService) GetMyBookings(ctx context.Context, req request.PageRequest) ([]response.BookingResponse, error) {
	ret := m.Called(ctx, req)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).([]response.BookingResponse), ret.Error(1)
}

func (m *MockBookingService) ConfirmBooking(ctx context.Context, id int) error {
	return m.Called(ctx, id).Error(0)
}

func (m *MockBookingService) MockPay(ctx context.Context, identifier string) (*response.BookingResponse, error) {
	ret := m.Called(ctx, identifier)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).(*response.BookingResponse), ret.Error(1)
}

func (m *MockBookingService) CancelBooking(ctx context.Context, identifier, phone string) error {
	return m.Called(ctx, identifier, phone).Error(0)
}

func (m *MockBookingService) LookupBooking(ctx context.Context, req request.LookupBookingRequest) (*response.BookingResponse, error) {
	ret := m.Called(ctx, req)
	if ret.Get(0) == nil {
		return nil, ret.Error(1)
	}
	return ret.Get(0).(*response.BookingResponse), ret.Error(1)
}
