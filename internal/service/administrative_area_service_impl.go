package service

import (
	"context"
	"strings"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/davidcm146/bus-booking-be/internal/utils"
)

type administrativeAreaServiceImpl struct {
	areaRepo repository.AdministrativeAreaRepository
}

func NewAdministrativeAreaService(areaRepo repository.AdministrativeAreaRepository) AdministrativeAreaService {
	return &administrativeAreaServiceImpl{areaRepo: areaRepo}
}

func (s *administrativeAreaServiceImpl) SearchAreas(ctx context.Context, req request.SearchAdministrativeAreasRequest) ([]response.AdministrativeAreaResponse, error) {
	limit, offset := utils.Paginate(req.Page, req.Limit, constant.DefaultAreaPageSize, constant.MaxAreaPageSize)
	areas, err := s.areaRepo.SearchRoots(ctx, repository.AdministrativeAreaSearchFilter{
		Search: strings.TrimSpace(req.Search),
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	return response.ToAdministrativeAreaResponses(areas), nil
}
