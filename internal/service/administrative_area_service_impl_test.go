package service

import (
	"context"
	"testing"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/mocks"
	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSearchAreas(t *testing.T) {
	code := "79"
	tests := []struct {
		name string
		req  request.SearchAdministrativeAreasRequest
		want repository.AdministrativeAreaSearchFilter
	}{
		{"defaults", request.SearchAdministrativeAreasRequest{}, repository.AdministrativeAreaSearchFilter{Limit: constant.DefaultAreaPageSize}},
		{"search is trimmed", request.SearchAdministrativeAreasRequest{Search: "  ho chi  "}, repository.AdministrativeAreaSearchFilter{Search: "ho chi", Limit: constant.DefaultAreaPageSize}},
		{"page and limit become offset", request.SearchAdministrativeAreasRequest{Page: 3, Limit: 10}, repository.AdministrativeAreaSearchFilter{Limit: 10, Offset: 20}},
		{"limit is capped", request.SearchAdministrativeAreasRequest{Limit: 1000}, repository.AdministrativeAreaSearchFilter{Limit: constant.MaxAreaPageSize}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(mocks.MockAdministrativeAreaRepository)
			svc := NewAdministrativeAreaService(repo)

			repo.On("SearchRoots", mock.Anything, tt.want).Return([]model.AdministrativeArea{{
				ID:   29,
				Name: jsonb.New(model.LocalizedText{"vi": "Hồ Chí Minh", "en": "Ho Chi Minh City"}),
				Code: &code,
			}}, nil)

			resp, err := svc.SearchAreas(context.Background(), tt.req)

			require.NoError(t, err)
			require.Len(t, resp, 1)
			require.Equal(t, 29, resp[0].ID)
			require.Equal(t, "Ho Chi Minh City", resp[0].Name["en"])
			require.Equal(t, &code, resp[0].Code)
			repo.AssertExpectations(t)
		})
	}

	t.Run("repository error is returned", func(t *testing.T) {
		repo := new(mocks.MockAdministrativeAreaRepository)
		svc := NewAdministrativeAreaService(repo)

		repo.On("SearchRoots", mock.Anything, mock.Anything).Return(nil, apperror.Internal(i18n.KeyAreaFailedFetch))

		resp, err := svc.SearchAreas(context.Background(), request.SearchAdministrativeAreasRequest{})

		require.Error(t, err)
		require.Nil(t, resp)
	})
}
