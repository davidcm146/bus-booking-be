package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/davidcm146/bus-booking-be/internal/handler"
	"github.com/davidcm146/bus-booking-be/internal/mocks"
	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newBookingRouter(h *handler.BookingHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	rg := r.Group("/api/v1/bookings")
	rg.POST("", h.Create)
	rg.GET("/my", h.GetMy)
	rg.GET("/:id", h.GetByIDOrCode)
	return r
}

func TestBookingHandler_Create(t *testing.T) {
	svc := new(mocks.MockBookingService)
	h := handler.NewBookingHandler(svc)
	r := newBookingRouter(h)

	expected := &response.BookingResponse{
		ID:               1,
		BookingCode:      "BB-ABC123",
		TotalAmount:      500000,
		BookedSeatsCount: 2,
		Status:           "confirmed",
		PaymentStatus:    "paid",
		CreatedAt:        time.Now(),
	}

	svc.On("CreateBooking", mock.Anything, mock.MatchedBy(func(req request.CreateBookingRequest) bool {
		return req.TripID == 10 && len(req.Seats) == 2
	})).Return(expected, nil)

	payload := request.CreateBookingRequest{
		TripID: 10,
		Seats: []request.BookingSeatRequest{
			{SeatLabel: "A1", Price: 250000},
			{SeatLabel: "A2", Price: 250000},
		},
		ContactInfo: request.BookingContactInfoRequest{
			Name:  "John Doe",
			Phone: "0901234567",
			Email: "john@example.com",
		},
	}
	body, _ := json.Marshal(payload)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/bookings", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	svc.AssertExpectations(t)
}

func TestBookingHandler_GetByIDOrCode(t *testing.T) {
	svc := new(mocks.MockBookingService)
	h := handler.NewBookingHandler(svc)
	r := newBookingRouter(h)

	expected := &response.BookingResponse{
		ID:          1,
		BookingCode: "BB-XYZ890",
		Status:      string(model.BookingStatusConfirmed),
	}

	svc.On("GetBookingByIDOrCode", mock.Anything, "BB-XYZ890").Return(expected, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/bookings/BB-XYZ890", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	svc.AssertExpectations(t)
}
