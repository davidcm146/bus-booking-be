package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/stretchr/testify/require"
)

func newSnapshotInputs() (*Trip, RouteSnapshot, *Vehicle) {
	hotline := "19006067"
	departure := time.Date(2026, 7, 10, 1, 0, 0, 0, time.UTC) // 08:00 in Vietnam
	arrival := departure.Add(6 * time.Hour)

	trip := &Trip{
		ID:            101,
		DepartureTime: departure,
		ArrivalTime:   &arrival,
		SearchableSnapshot: jsonb.New(TripSnapshot{
			Operator:    SnapshotOperator{ID: 1, Name: LocalizedText{"vi": "Phương Trang"}, Hotline: &hotline},
			Origin:      SnapshotEndpoint{LocationID: 10, Name: LocalizedText{"vi": "Cà Mau"}},
			Destination: SnapshotEndpoint{LocationID: 20, Name: LocalizedText{"vi": "Sài Gòn"}},
		}),
	}
	route := RouteSnapshot{Stops: []RouteSnapshotStop{
		{Order: 4, LocationID: 20, Name: LocalizedText{"vi": "Sài Gòn"}, Type: StopTypeDropoff},
		{Order: 1, LocationID: 10, Name: LocalizedText{"vi": "Cà Mau"}, Type: StopTypePickup},
		{Order: 3, LocationID: 31, Name: LocalizedText{"vi": "Tiền Giang"}, Type: StopTypeRest},
		{Order: 2, LocationID: 30, Name: LocalizedText{"vi": "Sóc Trăng"}, Type: StopTypeRest},
	}}
	vehicle := &Vehicle{
		ID:          5,
		PlateNumber: "51B-12345",
		Type:        "limousine",
		TotalSeats:  22,
		Amenities:   jsonb.New(VehicleAmenities{"wifi": true, "water": true, "blanket": true, "tv": false}),
	}
	return trip, route, vehicle
}

func TestNewBookingTripSnapshot(t *testing.T) {
	trip, route, vehicle := newSnapshotInputs()

	s := NewBookingTripSnapshot(trip, route, vehicle)

	require.Equal(t, 101, s.TripID)
	require.Equal(t, trip.SearchableSnapshot.Data.Operator, s.Operator, "operator comes from the trip snapshot")
	require.Equal(t, 10, s.Origin.LocationID)
	require.Equal(t, 20, s.Destination.LocationID)

	orders := make([]int, len(s.Route.Stops))
	for i, st := range s.Route.Stops {
		orders[i] = st.Order
	}
	require.Equal(t, []int{1, 2, 3, 4}, orders, "stops are sorted by order")
	require.Equal(t, 4, s.Route.StopsCount)
	require.Equal(t, StopTypePickup, s.Route.Stops[0].Type)
	require.Equal(t, 4, route.Stops[0].Order, "route snapshot is not mutated")

	require.Equal(t, SnapshotVehicle{
		ID: 5, PlateNumber: "51B-12345", Type: "limousine", TotalSeats: 22,
		Amenities: map[string]bool{"wifi": true, "water": true, "blanket": true, "tv": false},
	}, s.Vehicle)

	require.Equal(t, "2026-07-10T08:00:00+07:00", s.DepartureTime.Format(time.RFC3339))
	require.Equal(t, "2026-07-10T14:00:00+07:00", s.ArrivalTime.Format(time.RFC3339))
}

func TestNewBookingTripSnapshot_OptionalFields(t *testing.T) {
	trip, route, vehicle := newSnapshotInputs()
	trip.ArrivalTime = nil
	route.Stops = nil

	s := NewBookingTripSnapshot(trip, route, vehicle)

	require.Nil(t, s.ArrivalTime)
	require.Empty(t, s.Route.Stops)
	require.Zero(t, s.Route.StopsCount)
}

func TestBookingTripSnapshot_StoredAsSnakeCase(t *testing.T) {
	trip, route, vehicle := newSnapshotInputs()
	route.Stops = route.Stops[1:2]
	vehicle.Amenities = jsonb.New(VehicleAmenities{"wifi": true})

	b, err := json.Marshal(NewBookingTripSnapshot(trip, route, vehicle))
	require.NoError(t, err)

	require.JSONEq(t, `{
		"trip_id": 101,
		"operator": {"id": 1, "code": "", "name": {"vi": "Phương Trang"}, "brand": null, "hotline": "19006067", "logo_url": null},
		"origin":      {"location_id": 10, "name": {"vi": "Cà Mau"}, "city": {"id": 0, "name": null}, "address": null, "lat": null, "lng": null},
		"destination": {"location_id": 20, "name": {"vi": "Sài Gòn"}, "city": {"id": 0, "name": null}, "address": null, "lat": null, "lng": null},
		"route": {
			"id": 0, "name": null, "distance_km": 0, "duration_minutes": 0, "stops_count": 1,
			"stops": [{"order": 1, "location_id": 10, "name": {"vi": "Cà Mau"}, "type": "pickup",
			           "address": null, "lat": null, "lng": null,
			           "offset_minutes": 0, "distance_from_origin_km": 0, "stop_duration_minutes": 0}]
		},
		"vehicle": {"id": 5, "plate_number": "51B-12345", "type": "limousine", "total_seats": 22, "amenities": {"wifi": true}},
		"departure_time": "2026-07-10T08:00:00+07:00",
		"arrival_time": "2026-07-10T14:00:00+07:00"
	}`, string(b))
}

func TestBookingTripSnapshot_ReadsTripSnapshotDocument(t *testing.T) {
	raw := `{"trip_id": 7, "operator": {"id": 1, "logo_url": "x.png"},
	         "route": {"stops_count": 1, "stops": [{"order": 1, "location_id": 3, "offset_minutes": 30}]},
	         "vehicle": {"plate_number": "51B-1", "amenities": {"wifi": true}},
	         "departure_time": "2026-07-10T08:00:00+07:00"}`

	var s BookingTripSnapshot
	require.NoError(t, json.Unmarshal([]byte(raw), &s))

	require.Equal(t, 7, s.TripID)
	require.Equal(t, "x.png", *s.Operator.LogoURL)
	require.Equal(t, 30, s.Route.Stops[0].OffsetMinutes)
	require.Equal(t, "51B-1", s.Vehicle.PlateNumber)
}

func TestTripSnapshot_OmitsBookingOnlyFields(t *testing.T) {
	b, err := json.Marshal(TripSnapshot{})
	require.NoError(t, err)

	var got map[string]map[string]any
	require.NoError(t, json.Unmarshal(b, &got))
	require.NotContains(t, got["route"], "stops")
	require.NotContains(t, got["vehicle"], "plate_number")
}

func TestBookingSeats_StoredAsSnakeCase(t *testing.T) {
	b, err := json.Marshal([]BookingSeat{{SeatNo: "A1", Floor: 1, Price: 250000}})
	require.NoError(t, err)
	require.JSONEq(t, `[{"seat_no": "A1", "floor": 1, "price": 250000}]`, string(b))
}

func TestVehicleAmenities_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    []string
		wantErr bool
	}{
		{"object", `{"wifi": true, "tv": false, "water": true}`, []string{"water", "wifi"}, false},
		{"list", `["wifi", "blanket"]`, []string{"blanket", "wifi"}, false},
		{"empty list default", `[]`, []string{}, false},
		{"null", `null`, []string{}, false},
		{"invalid", `"wifi"`, nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var a VehicleAmenities
			err := json.Unmarshal([]byte(tt.raw), &a)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.want, a.Enabled())
		})
	}
}
