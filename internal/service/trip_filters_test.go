package service

import (
	"context"
	"testing"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestGetTripFilters(t *testing.T) {
	req := request.TripFiltersRequest{OriginID: 7, DestinationID: 1, DepartureDate: "2026-10-08"}
	day := time.Date(2026, 10, 8, 0, 0, 0, 0, businessLocation)

	t.Run("counts every choice, most common first", func(t *testing.T) {
		svc, repo := newTripSvc()
		facet := func(operatorID int, vehicleType string, price int64, hour int, amenities model.VehicleAmenities) repository.TripFacet {
			return repository.TripFacet{
				OperatorID: operatorID, OperatorName: jsonb.New(model.LocalizedText{"vi": "Nhà xe"}),
				VehicleType: vehicleType, Amenities: jsonb.New(amenities), BasePrice: price,
				// The database may return any zone; slots follow local time.
				DepartureTime: day.Add(time.Duration(hour) * time.Hour).UTC(),
			}
		}
		repo.On("FindFacets", mock.Anything, mock.MatchedBy(func(f repository.TripSearchFilter) bool {
			return f.OriginAreaID == 7 && f.DestinationAreaID == 1 &&
				f.DepartureFrom.Equal(day) && f.DepartureTo.Equal(day.AddDate(0, 0, 1))
		})).Return([]repository.TripFacet{
			facet(4, "seat", 280000, 13, model.VehicleAmenities{"water": true, "wifi": false}),
			facet(8, "sleeper", 340000, 23, model.VehicleAmenities{"water": true, "wifi": true}),
			facet(8, "sleeper", 320000, 2, model.VehicleAmenities{"water": true}),
		}, nil)

		resp, err := svc.GetTripFilters(context.Background(), req)

		require.NoError(t, err)
		name := model.LocalizedText{"vi": "Nhà xe"}
		require.Equal(t, &response.TripFiltersResponse{
			Price:        &response.PriceRange{Min: 280000, Max: 340000},
			Operators:    []response.OperatorOption{{ID: 8, Name: name, Count: 2}, {ID: 4, Name: name, Count: 1}},
			VehicleTypes: []response.FilterOption{{Value: "sleeper", Count: 2}, {Value: "seat", Count: 1}},
			DepartureSlots: []response.SlotOption{
				{Value: "midday", FromHour: 11, ToHour: 14, Count: 1},
				{Value: "night", FromHour: 23, ToHour: 6, Count: 2},
			},
			Amenities: []response.FilterOption{{Value: "water", Count: 3}, {Value: "wifi", Count: 1}},
		}, resp)
	})

	t.Run("today only counts trips that have not departed", func(t *testing.T) {
		svc, repo := newTripSvc()
		repo.On("FindFacets", mock.Anything, mock.MatchedBy(func(f repository.TripSearchFilter) bool {
			return f.DepartureFrom.Equal(fixedNow)
		})).Return([]repository.TripFacet{}, nil)

		_, err := svc.GetTripFilters(context.Background(), request.TripFiltersRequest{OriginID: 7, DestinationID: 1, DepartureDate: "2026-10-06"})

		require.NoError(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("a past day is empty without a query", func(t *testing.T) {
		svc, repo := newTripSvc()

		resp, err := svc.GetTripFilters(context.Background(), request.TripFiltersRequest{OriginID: 7, DestinationID: 1, DepartureDate: "2026-10-05"})

		require.NoError(t, err)
		require.Equal(t, &response.TripFiltersResponse{
			Operators: []response.OperatorOption{}, VehicleTypes: []response.FilterOption{},
			DepartureSlots: []response.SlotOption{}, Amenities: []response.FilterOption{},
		}, resp)
		repo.AssertNotCalled(t, "FindFacets", mock.Anything, mock.Anything)
	})

	t.Run("repository error propagates", func(t *testing.T) {
		svc, repo := newTripSvc()
		repo.On("FindFacets", mock.Anything, mock.Anything).Return(nil, apperror.Internal(i18n.KeyTripFailedFetch))

		_, err := svc.GetTripFilters(context.Background(), req)

		require.ErrorContains(t, err, i18n.KeyTripFailedFetch)
	})
}

func TestDepartureSlots_CoverEachHourOnce(t *testing.T) {
	for hour := range 24 {
		n := 0
		for _, slot := range departureSlots {
			if slot.contains(hour) {
				n++
			}
		}
		require.Equal(t, 1, n, "hour %d", hour)
	}
}
