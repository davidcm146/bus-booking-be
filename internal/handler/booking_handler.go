package handler

import (
	"errors"
	"io"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/service"
	"github.com/davidcm146/bus-booking-be/internal/shared/response"
	"github.com/davidcm146/bus-booking-be/internal/shared/validator"
	"github.com/gin-gonic/gin"
)

// BookingHandler handles HTTP requests for booking operations.
type BookingHandler struct {
	bookingService service.BookingService
}

// NewBookingHandler creates a new BookingHandler.
func NewBookingHandler(bookingService service.BookingService) *BookingHandler {
	return &BookingHandler{bookingService: bookingService}
}

// Create godoc
// @Summary      Create a new booking
// @Description  Creates a reservation for one or more seats on a scheduled trip.
// @Tags         bookings
// @Accept       json
// @Produce      json
// @Param        payload  body      request.CreateBookingRequest  true  "Booking data"
// @Success      200      {object}  response.BookingResponse
// @Failure      400
// @Failure      422
// @Router       /api/v1/bookings [post]
func (h *BookingHandler) Create(c *gin.Context) {
	var req request.CreateBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, validator.FormatError(c.Request.Context(), err))
		return
	}

	result, err := h.bookingService.CreateBooking(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, result)
}

// GetByIDOrCode godoc
// @Summary      Get your own booking by ID or reference code
// @Tags         bookings
// @Produce      json
// @Param        id   path      string  true  "Booking ID or booking reference code"
// @Success      200  {object}  response.BookingResponse
// @Failure      404
// @Router       /api/v1/bookings/{id} [get]
func (h *BookingHandler) GetByIDOrCode(c *gin.Context) {
	idOrCode := c.Param("id")
	result, err := h.bookingService.GetBookingByIDOrCode(c.Request.Context(), idOrCode)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, result)
}

// GetMy godoc
// @Summary      Get current authenticated user's bookings
// @Tags         bookings
// @Produce      json
// @Param        limit  query  int  false  "Page size (default 25, max 100)"
// @Param        page   query  int  false  "Page number, from 1"
// @Success      200  {array}  response.BookingResponse
// @Failure      401
// @Router       /api/v1/bookings/my [get]
func (h *BookingHandler) GetMy(c *gin.Context) {
	var req request.PageRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, validator.FormatError(c.Request.Context(), err))
		return
	}

	result, err := h.bookingService.GetMyBookings(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, result)
}

// Lookup godoc
// @Summary      Open a booking with its code and contact phone
// @Tags         bookings
// @Accept       json
// @Produce      json
// @Param        payload  body      request.LookupBookingRequest  true  "Booking code and phone"
// @Success      200      {object}  response.BookingResponse
// @Failure      404
// @Failure      422
// @Router       /api/v1/bookings/lookup [post]
func (h *BookingHandler) Lookup(c *gin.Context) {
	var req request.LookupBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, validator.FormatError(c.Request.Context(), err))
		return
	}

	result, err := h.bookingService.LookupBooking(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, result)
}

// Cancel godoc
// @Summary      Cancel an unpaid booking and free its seats
// @Description  Signed-in users cancel their own booking. Guests send the booking code in the path and the contact phone in the body.
// @Tags         bookings
// @Accept       json
// @Param        id       path  string                        true   "Booking ID or booking reference code"
// @Param        payload  body  request.CancelBookingRequest  false  "Contact phone (guests only)"
// @Success      204
// @Failure      404
// @Failure      409
// @Router       /api/v1/bookings/{id}/cancel [post]
func (h *BookingHandler) Cancel(c *gin.Context) {
	var req request.CancelBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.ValidationError(c, validator.FormatError(c.Request.Context(), err))
		return
	}

	if err := h.bookingService.CancelBooking(c.Request.Context(), c.Param("id"), req.Phone); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}

// MockPay godoc
// @Summary      Mark your own booking as paid (only with PAYMENT_MOCK=true)
// @Tags         bookings
// @Produce      json
// @Param        id   path      string  true  "Booking ID or booking reference code"
// @Success      200  {object}  response.BookingResponse
// @Failure      404
// @Failure      409
// @Router       /api/v1/bookings/{id}/mock-payment [post]
func (h *BookingHandler) MockPay(c *gin.Context) {
	result, err := h.bookingService.MockPay(c.Request.Context(), c.Param("id"))
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, result)
}
