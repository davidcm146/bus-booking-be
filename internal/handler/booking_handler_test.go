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
	rg.POST("/:id/cancel", h.Cancel)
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
			{SeatNo: "A1", Floor: 1},
			{SeatNo: "A2", Floor: 1},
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

func TestBookingHandler_Create_InvalidPayload(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"no seats", `{"tripId": 10, "seats": []}`},
		{"duplicate seat", `{"tripId": 10, "seats": [{"seatNo": "A1", "floor": 1}, {"seatNo": "A1", "floor": 1}]}`},
		{"missing floor", `{"tripId": 10, "seats": [{"seatNo": "A1"}]}`},
		{"missing seat number", `{"tripId": 10, "seats": [{"floor": 1}]}`},
		{"no contact info", `{"tripId": 10, "seats": [{"seatNo": "A1", "floor": 1}]}`},
		{"no contact phone", `{"tripId": 10, "seats": [{"seatNo": "A1", "floor": 1}], "contactInfo": {"name": "A"}}`},
		{"six seats", `{"tripId": 10, "contactInfo": {"name": "A", "phone": "0901234567"}, "seats": [
			{"seatNo": "A1", "floor": 1}, {"seatNo": "A2", "floor": 1}, {"seatNo": "A3", "floor": 1},
			{"seatNo": "A4", "floor": 1}, {"seatNo": "A5", "floor": 1}, {"seatNo": "A6", "floor": 1}]}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mocks.MockBookingService)
			r := newBookingRouter(handler.NewBookingHandler(svc))

			req := httptest.NewRequest(http.MethodPost, "/api/v1/bookings", bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
			svc.AssertNotCalled(t, "CreateBooking")
		})
	}
}

func TestBookingHandler_Cancel(t *testing.T) {
	tests := []struct {
		name, body, wantPhone string
	}{
		{"signed-in user sends no body", "", ""},
		{"guest sends the contact phone", `{"phone": "0901234567"}`, "0901234567"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mocks.MockBookingService)
			svc.On("CancelBooking", mock.Anything, "BB-ABC234", tt.wantPhone).Return(nil)

			rec := httptest.NewRecorder()
			newBookingRouter(handler.NewBookingHandler(svc)).ServeHTTP(rec,
				httptest.NewRequest(http.MethodPost, "/api/v1/bookings/BB-ABC234/cancel", bytes.NewBufferString(tt.body)))

			require.Equal(t, http.StatusNoContent, rec.Code)
			svc.AssertExpectations(t)
		})
	}
}
