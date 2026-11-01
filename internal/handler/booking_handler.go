package handler

import (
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
// @Summary      Get booking by ID or reference code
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
// @Success      200  {array}  response.BookingResponse
// @Failure      401
// @Router       /api/v1/bookings/my [get]
func (h *BookingHandler) GetMy(c *gin.Context) {
	result, err := h.bookingService.GetMyBookings(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, result)
}
