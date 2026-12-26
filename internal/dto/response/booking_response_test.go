package response

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/stretchr/testify/require"
)

func TestToBookingResponse_IsCamelCase(t *testing.T) {
	logo := "pt.png"
	departure := time.Date(2026, 7, 10, 8, 0, 0, 0, time.FixedZone("ICT", 7*60*60))
	expires := departure.Add(-time.Hour)
	b := &model.Booking{
		ExpiredAt: &expires,
		ID:        1, BookingCode: "BB-ABC123", TripID: 101, TotalAmount: 250000, BookedSeatsCount: 1,
		Status: model.BookingStatusConfirmed, PaymentStatus: model.PaymentStatusPaid,
		ContactInfo: jsonb.New(model.BookingContactInfo{Name: "Alice", Phone: "0901234567", Email: "alice@example.com"}),
		TripSnapshot: jsonb.New(model.BookingTripSnapshot{
			TripSnapshot: model.TripSnapshot{
				Operator:    model.SnapshotOperator{ID: 1, Name: model.LocalizedText{"vi": "Phương Trang"}, LogoURL: &logo},
				Origin:      model.SnapshotEndpoint{LocationID: 10, Name: model.LocalizedText{"vi": "Cà Mau"}},
				Destination: model.SnapshotEndpoint{LocationID: 20, Name: model.LocalizedText{"vi": "Sài Gòn"}},
				Route: model.SnapshotRoute{ID: 3, StopsCount: 1, Stops: []model.RouteSnapshotStop{
					{Order: 1, LocationID: 10, Name: model.LocalizedText{"vi": "Cà Mau"}, Type: model.StopTypePickup, OffsetMinutes: 0},
				}},
				Vehicle: model.SnapshotVehicle{ID: 5, PlateNumber: "51B-12345", Type: "limousine", TotalSeats: 22, Amenities: map[string]bool{"wifi": true}},
			},
			TripID:        101,
			DepartureTime: departure,
		}),
		SeatsSnapshot: jsonb.New([]model.BookingSeat{{SeatNo: "A1", Floor: 1, Price: 250000}}),
	}

	out, err := json.Marshal(ToBookingResponse(b))
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(out, &got))
	trip := got["trip"].(map[string]any)
	require.Equal(t, float64(101), trip["tripId"])
	require.Equal(t, "2026-07-10T08:00:00+07:00", trip["departureTime"])
	require.Nil(t, trip["arrivalTime"])
	require.Equal(t, "pt.png", trip["operator"].(map[string]any)["logoUrl"])
	require.Equal(t, float64(10), trip["origin"].(map[string]any)["locationId"])
	require.JSONEq(t, `{"id": 5, "plateNumber": "51B-12345", "type": "limousine", "totalSeats": 22, "amenities": {"wifi": true}}`,
		mustJSON(t, trip["vehicle"]))
	stops := trip["route"].(map[string]any)["stops"].([]any)
	require.Len(t, stops, 1)
	require.Contains(t, stops[0], "offsetMinutes")
	require.Contains(t, stops[0], "locationId")
	require.JSONEq(t, `[{"seatNo": "A1", "floor": 1, "price": 250000}]`, mustJSON(t, got["seats"]))
	require.JSONEq(t, `{"name": "Alice", "phone": "0901234567", "email": "alice@example.com"}`, mustJSON(t, got["contactInfo"]))
	require.Equal(t, "BB-ABC123", got["bookingCode"])
	require.Equal(t, "2026-07-10T07:00:00+07:00", got["expiredAt"])
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	require.NoError(t, err)
	return string(b)
}

func TestToBookingResponse_RemainingSeconds(t *testing.T) {
	soon, past := time.Now().Add(90*time.Second), time.Now().Add(-time.Second)
	tests := []struct {
		name     string
		booking  model.Booking
		min, max int
	}{
		{"pending counts down", model.Booking{Status: model.BookingStatusPending, ExpiredAt: &soon}, 88, 90},
		{"never negative", model.Booking{Status: model.BookingStatusPending, ExpiredAt: &past}, 0, 0},
		{"cancelled has none", model.Booking{Status: model.BookingStatusCancelled, ExpiredAt: &soon}, 0, 0},
		{"confirmed has none", model.Booking{Status: model.BookingStatusConfirmed}, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToBookingResponse(&tt.booking).RemainingSeconds
			require.GreaterOrEqual(t, got, tt.min)
			require.LessOrEqual(t, got, tt.max)
		})
	}
}
