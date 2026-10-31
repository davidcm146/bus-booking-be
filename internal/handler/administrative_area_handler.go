package handler

import (
	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/service"
	"github.com/davidcm146/bus-booking-be/internal/shared/response"
	"github.com/davidcm146/bus-booking-be/internal/shared/validator"
	"github.com/gin-gonic/gin"
)

// AdministrativeAreaHandler handles HTTP requests for administrative area queries.
type AdministrativeAreaHandler struct {
	areaService service.AdministrativeAreaService
}

// NewAdministrativeAreaHandler creates a new AdministrativeAreaHandler with the given service.
func NewAdministrativeAreaHandler(areaService service.AdministrativeAreaService) *AdministrativeAreaHandler {
	return &AdministrativeAreaHandler{areaService: areaService}
}

// Search godoc
// @Summary      Search administrative areas
// @Description  Top-level administrative areas (provinces/cities, no parent), optionally filtered by a case-insensitive match on the Vietnamese or English name, ordered by official code.
// @Tags         administrative-areas
// @Produce      json
// @Param        search  query  string  false  "Name keyword (vi or en)"
// @Param        limit   query  int     false  "Page size"
// @Param        page    query  int     false  "Page number (1-based)"
// @Success      200  {array}  response.AdministrativeAreaResponse
// @Failure      422
// @Router       /api/v1/administrative-areas [get]
func (h *AdministrativeAreaHandler) Search(c *gin.Context) {
	var req request.SearchAdministrativeAreasRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.ValidationError(c, validator.FormatError(c.Request.Context(), err))
		return
	}

	result, err := h.areaService.SearchAreas(c.Request.Context(), req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, result)
}
