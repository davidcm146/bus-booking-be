package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/davidcm146/bus-booking-be/internal/mocks"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newAdministrativeAreaRouter(h *AdministrativeAreaHandler) *gin.Engine {
	r := gin.New()
	r.Group("/api/v1").Group("/administrative-areas").GET("", h.Search)
	return r
}

func TestAdministrativeAreaHandler_Search(t *testing.T) {
	valid := []struct {
		name  string
		query string
		want  request.SearchAdministrativeAreasRequest
	}{
		{"all params", "?search=ha%20noi&limit=10&page=2", request.SearchAdministrativeAreasRequest{Search: "ha noi", Limit: 10, Page: 2}},
		{"no params", "", request.SearchAdministrativeAreasRequest{}},
	}
	for _, tt := range valid {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mocks.MockAdministrativeAreaService)
			r := newAdministrativeAreaRouter(NewAdministrativeAreaHandler(svc))

			svc.On("SearchAreas", mock.Anything, tt.want).Return([]response.AdministrativeAreaResponse{{ID: 1}}, nil)

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/administrative-areas"+tt.query, nil))

			require.Equal(t, http.StatusOK, rec.Code)
			svc.AssertExpectations(t)
		})
	}

	invalid := []struct {
		name  string
		query string
	}{
		{"search too long", "?search=" + strings.Repeat("a", 101)},
		{"negative limit", "?limit=-5"},
		{"negative page", "?page=-1"},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			svc := new(mocks.MockAdministrativeAreaService)
			r := newAdministrativeAreaRouter(NewAdministrativeAreaHandler(svc))

			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/administrative-areas"+tt.query, nil))

			require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
			svc.AssertNotCalled(t, "SearchAreas")
		})
	}

	t.Run("service error", func(t *testing.T) {
		svc := new(mocks.MockAdministrativeAreaService)
		r := newAdministrativeAreaRouter(NewAdministrativeAreaHandler(svc))

		svc.On("SearchAreas", mock.Anything, mock.Anything).Return(nil, apperror.Internal(i18n.KeyAreaFailedFetch))

		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/v1/administrative-areas", nil))

		require.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}
