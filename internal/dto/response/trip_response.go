package response

import (
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
)

// TripResponse is the outbound DTO for a trip search result or trip detail.
type TripResponse struct {
	ID             int                  `json:"id"`
	DepartureTime  time.Time            `json:"departureTime"`
	ArrivalTime    *time.Time           `json:"arrivalTime"`
	BasePrice      int64                `json:"basePrice"`
	Status         model.TripStatus     `json:"status"`
	AvailableSeats int                  `json:"availableSeats"`
	Operator       TripOperatorResponse `json:"operator"`
	Origin         TripEndpointResponse `json:"origin"`
	Destination    TripEndpointResponse `json:"destination"`
	Route          TripRouteResponse    `json:"route"`
	Vehicle        TripVehicleResponse  `json:"vehicle"`
}

type TripOperatorResponse struct {
	ID      int                 `json:"id"`
	Code    string              `json:"code"`
	Name    model.LocalizedText `json:"name"`
	Brand   *string             `json:"brand"`
	Hotline *string             `json:"hotline"`
	LogoURL *string             `json:"logoUrl"`
}

type TripCityResponse struct {
	ID   int                 `json:"id"`
	Name model.LocalizedText `json:"name"`
}

type TripEndpointResponse struct {
	LocationID int                 `json:"locationId"`
	Name       model.LocalizedText `json:"name"`
	City       TripCityResponse    `json:"city"`
	Address    *string             `json:"address"`
	Lat        *float64            `json:"lat"`
	Lng        *float64            `json:"lng"`
}

type TripRouteResponse struct {
	ID              int                 `json:"id"`
	Name            model.LocalizedText `json:"name"`
	DistanceKm      float64             `json:"distanceKm"`
	DurationMinutes int                 `json:"durationMinutes"`
	StopsCount      int                 `json:"stopsCount"`
	Stops           []TripStopResponse  `json:"stops,omitempty"`
}

type TripStopResponse struct {
	Order                int                 `json:"order"`
	LocationID           int                 `json:"locationId"`
	Name                 model.LocalizedText `json:"name"`
	Type                 model.StopType      `json:"type"`
	Address              *string             `json:"address"`
	Lat                  *float64            `json:"lat"`
	Lng                  *float64            `json:"lng"`
	OffsetMinutes        int                 `json:"offsetMinutes"`
	DistanceFromOriginKm float64             `json:"distanceFromOriginKm"`
	StopDurationMinutes  int                 `json:"stopDurationMinutes"`
}

type TripVehicleResponse struct {
	ID          int             `json:"id"`
	Type        string          `json:"type"`
	TotalSeats  int             `json:"totalSeats"`
	Amenities   map[string]bool `json:"amenities"`
	PlateNumber string          `json:"plateNumber,omitempty"`
}

// ToTripResponse maps a domain model to a response DTO.
func ToTripResponse(t *model.Trip) TripResponse {
	s := t.SearchableSnapshot.Data
	return TripResponse{
		ID:             t.ID,
		DepartureTime:  t.DepartureTime,
		ArrivalTime:    t.ArrivalTime,
		BasePrice:      t.BasePrice,
		Status:         t.Status,
		AvailableSeats: t.AvailableSeatsCount,
		Operator:       toTripOperatorResponse(s.Operator),
		Origin:         toTripEndpointResponse(s.Origin),
		Destination:    toTripEndpointResponse(s.Destination),
		Route:          toTripRouteResponse(s.Route),
		Vehicle:        toTripVehicleResponse(s.Vehicle),
	}
}

// ToTripResponses maps a slice of domain models to response DTOs.
func ToTripResponses(trips []model.Trip) []TripResponse {
	responses := make([]TripResponse, len(trips))
	for i := range trips {
		responses[i] = ToTripResponse(&trips[i])
	}
	return responses
}

func toTripEndpointResponse(e model.SnapshotEndpoint) TripEndpointResponse {
	return TripEndpointResponse{
		LocationID: e.LocationID,
		Name:       e.Name,
		City:       TripCityResponse{ID: e.City.ID, Name: e.City.Name},
		Address:    e.Address,
		Lat:        e.Lat,
		Lng:        e.Lng,
	}
}

func toTripOperatorResponse(o model.SnapshotOperator) TripOperatorResponse {
	return TripOperatorResponse{
		ID:      o.ID,
		Code:    o.Code,
		Name:    o.Name,
		Brand:   o.Brand,
		Hotline: o.Hotline,
		LogoURL: o.LogoURL,
	}
}

func toTripRouteResponse(r model.SnapshotRoute) TripRouteResponse {
	var stops []TripStopResponse
	for _, st := range r.Stops {
		stops = append(stops, TripStopResponse{
			Order:                st.Order,
			LocationID:           st.LocationID,
			Name:                 st.Name,
			Type:                 st.Type,
			Address:              st.Address,
			Lat:                  st.Lat,
			Lng:                  st.Lng,
			OffsetMinutes:        st.OffsetMinutes,
			DistanceFromOriginKm: st.DistanceFromOriginKm,
			StopDurationMinutes:  st.StopDurationMinutes,
		})
	}
	return TripRouteResponse{
		ID:              r.ID,
		Name:            r.Name,
		DistanceKm:      r.DistanceKm,
		DurationMinutes: r.DurationMinutes,
		StopsCount:      r.StopsCount,
		Stops:           stops,
	}
}

func toTripVehicleResponse(v model.SnapshotVehicle) TripVehicleResponse {
	return TripVehicleResponse{
		ID:          v.ID,
		Type:        v.Type,
		TotalSeats:  v.TotalSeats,
		Amenities:   v.Amenities,
		PlateNumber: v.PlateNumber,
	}
}
