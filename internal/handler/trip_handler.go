package handler

import (
	"strconv"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/service"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/shared/response"
	"github.com/davidcm146/bus-booking-be/internal/shared/validator"
	"github.com/gin-gonic/gin"
)

// TripHandler handles HTTP requests for trip queries.
type TripHandler struct {
	tripService service.TripService
}

// NewTripHandler creates a new TripHandler with the given service.
func NewTripHandler(tripService service.TripService) *TripHandler {
	return &TripHandler{tripService: tripService}
}

// Search godoc
// @Summary      Search trips
// @Description  Upcoming scheduled trips. Values of one filter are alternatives, except amenity: a trip must have all of them. See /trips/filters for the available values.
// @Tags         trips
// @Produce      json
// @Param        originId       query  int     false  "Origin administrative area ID"
// @Param        destinationId  query  int     false  "Destination administrative area ID"
// @Param        departureDate  query  string  false  "Departure date (YYYY-MM-DD)"
// @Param        arrivalDate    query  string  false  "Arrival date (YYYY-MM-DD)"
// @Param        operatorId     query  []int     false  "Operator IDs"             collectionFormat(multi)
// @Param        vehicleType    query  []string  false  "Vehicle types"            collectionFormat(multi)  Enums(seat, sleeper, limousine)
// @Param        amenity        query  []string  false  "Required amenities"       collectionFormat(multi)
// @Param        departureSlot  query  []string  false  "Local departure times"    collectionFormat(multi)  Enums(morning, midday, afternoon, evening, night)
// @Param        minPrice       query  int       false  "Minimum price (VND)"
// @Param        maxPrice       query  int       false  "Maximum price (VND)"
// @Param        passengers     query  int       false  "Seats needed"
// @Param        sort           query  string    false  "Order"  Enums(departure_asc, departure_desc, price_asc, price_desc)
// @Param        page           query  int       false  "Page, from 1"
// @Param        limit          query  int       false  "Page size"
// @Success      200  {array}  response.TripResponse
// @Failure      422
// @Router       /api/v1/trips [get]
func (h *TripHandler) Search(c *gin.Context) {
	var req request.SearchTripsRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, validator.FormatError(c.Request.Context(), err))
		return
	}

	result, err := h.tripService.SearchTrips(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Paginated(c, result.Items, response.PageMeta{Total: result.Total, Page: result.Page, Limit: result.Limit})
}

// Filters godoc
// @Summary      List the filters available for a route and day
// @Tags         trips
// @Produce      json
// @Param        originId       query  int     true  "Origin administrative area ID"
// @Param        destinationId  query  int     true  "Destination administrative area ID"
// @Param        departureDate  query  string  true  "Departure date (YYYY-MM-DD)"
// @Success      200  {object}  response.TripFiltersResponse
// @Failure      422
// @Router       /api/v1/trips/filters [get]
func (h *TripHandler) Filters(c *gin.Context) {
	var req request.TripFiltersRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, validator.FormatError(c.Request.Context(), err))
		return
	}

	result, err := h.tripService.GetTripFilters(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, result)
}

// GetByID godoc
// @Summary      Get trip by ID
// @Tags         trips
// @Produce      json
// @Param        id  path  int  true  "Trip ID"
// @Success      200  {object}  response.TripResponse
// @Failure      404
// @Failure      422
// @Router       /api/v1/trips/{id} [get]
func (h *TripHandler) GetByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.ValidationError(c, i18n.T(c.Request.Context(), string(i18n.KeyErrorInvalidIDFormat), nil))
		return
	}

	result, err := h.tripService.GetTripByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, result)
}

// GetSeats godoc
// @Summary      Get the seat map of a trip
// @Tags         trips
// @Produce      json
// @Param        id  path  int  true  "Trip ID"
// @Success      200  {array}  response.SeatResponse
// @Failure      404
// @Failure      422
// @Router       /api/v1/trips/{id}/seats [get]
func (h *TripHandler) GetSeats(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		response.ValidationError(c, i18n.T(c.Request.Context(), string(i18n.KeyErrorInvalidIDFormat), nil))
		return
	}

	result, err := h.tripService.GetTripSeats(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, result)
}
