package service

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
)

// AdministrativeAreaService defines the business-logic contract for administrative area queries.
type AdministrativeAreaService interface {
	SearchAreas(ctx context.Context, req request.SearchAdministrativeAreasRequest) ([]response.AdministrativeAreaResponse, error)
}
