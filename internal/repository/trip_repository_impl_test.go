package repository

import (
	"context"
	"testing"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// seededAreas returns two distinct provinces from the seeded administrative_areas,
// each with one of its wards.
func seededAreas(t *testing.T, db *gorm.DB) (provinceA, wardA, provinceB, wardB int) {
	t.Helper()
	var rows []struct{ ProvinceID, WardID int }
	require.NoError(t, db.Raw(`
		SELECT DISTINCT ON (p.id) p.id AS province_id, w.id AS ward_id
		FROM administrative_areas p
		JOIN administrative_areas w ON w.parent_id = p.id AND NOT w.deleted
		WHERE p.parent_id IS NULL AND NOT p.deleted
		ORDER BY p.id, w.id
		LIMIT 2`).Scan(&rows).Error)
	require.Len(t, rows, 2, "administrative_areas seed missing — run the areas seed first")
	return rows[0].ProvinceID, rows[0].WardID, rows[1].ProvinceID, rows[1].WardID
}

func newTrip(origin, destination int, departure time.Time) *model.Trip {
	arrival := departure.Add(7 * time.Hour)
	return &model.Trip{
		OperatorID:          1,
		RouteID:             1,
		VehicleID:           1,
		OriginID:            origin,
		DestinationID:       destination,
		DepartureTime:       departure,
		ArrivalTime:         &arrival,
		BasePrice:           300000,
		Status:              model.TripStatusScheduled,
		AvailableSeatsCount: 40,
		SearchableSnapshot: jsonb.New(model.TripSnapshot{
			Operator: model.SnapshotOperator{ID: 1, Code: "test-operator", Name: model.LocalizedText{"vi": "Nhà xe", "en": "Operator"}},
			Vehicle:  model.SnapshotVehicle{Type: "sleeper", TotalSeats: 40, Amenities: map[string]bool{"wifi": true}},
		}),
	}
}

func createTrips(t *testing.T, db *gorm.DB, trips ...*model.Trip) {
	t.Helper()
	for _, trip := range trips {
		require.NoError(t, db.Create(trip).Error)
	}
	t.Cleanup(func() {
		ids := make([]int, len(trips))
		for i, trip := range trips {
			ids[i] = trip.ID
		}
		require.NoError(t, db.Delete(&model.Trip{}, ids).Error)
	})
}

func TestTripRepository_Search(t *testing.T) {
	db := newTestDB(t)
	repo := NewTripRepository(db)
	ctx := context.Background()
	provinceA, wardA, provinceB, wardB := seededAreas(t, db)

	// Far-future day so seeded trips never fall into the window.
	day := time.Date(2099, 1, 15, 0, 0, 0, 0, time.FixedZone("ICT", 7*60*60))
	late := newTrip(wardA, wardB, day.Add(20*time.Hour))
	early := newTrip(wardA, wardB, day.Add(6*time.Hour))
	reverse := newTrip(wardB, wardA, day.Add(8*time.Hour))
	nextDay := newTrip(wardA, wardB, day.Add(30*time.Hour))
	cancelled := newTrip(wardA, wardB, day.Add(9*time.Hour))
	cancelled.Status = "cancelled"
	deleted := newTrip(wardA, wardB, day.Add(10*time.Hour))
	deleted.Deleted = true
	createTrips(t, db, late, early, reverse, nextDay, cancelled, deleted)

	nextDayStart := day.AddDate(0, 0, 1)
	tests := []struct {
		name    string
		filter  TripSearchFilter
		wantIDs []int
	}{
		{"province matches trips from its wards, ordered by departure", TripSearchFilter{OriginAreaID: provinceA, DestinationAreaID: provinceB, DepartureFrom: day, DepartureTo: nextDayStart, Limit: 10}, []int{early.ID, late.ID}},
		{"ward ids match directly", TripSearchFilter{OriginAreaID: wardA, DestinationAreaID: wardB, DepartureFrom: day, DepartureTo: nextDayStart, Limit: 10}, []int{early.ID, late.ID}},
		{"direction matters", TripSearchFilter{OriginAreaID: provinceB, DestinationAreaID: provinceA, DepartureFrom: day, DepartureTo: nextDayStart, Limit: 10}, []int{reverse.ID}},
		{"limit is applied", TripSearchFilter{OriginAreaID: provinceA, DestinationAreaID: provinceB, DepartureFrom: day, DepartureTo: nextDayStart, Limit: 1}, []int{early.ID}},
		{"arrival window filters on arrival time", TripSearchFilter{OriginAreaID: provinceA, DestinationAreaID: provinceB, DepartureFrom: day, ArrivalFrom: nextDayStart, ArrivalTo: nextDayStart.AddDate(0, 0, 1), Limit: 10}, []int{late.ID, nextDay.ID}},
		{"zero areas match any area", TripSearchFilter{DepartureFrom: day, DepartureTo: nextDayStart.AddDate(0, 0, 1), Limit: 10}, []int{early.ID, reverse.ID, late.ID, nextDay.ID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			trips, err := repo.Search(ctx, tt.filter)
			require.NoError(t, err)

			ids := make([]int, len(trips))
			for i, trip := range trips {
				ids[i] = trip.ID
			}
			require.Equal(t, tt.wantIDs, ids)
		})
	}

	t.Run("snapshot round-trips through jsonb", func(t *testing.T) {
		trips, err := repo.Search(ctx, TripSearchFilter{
			OriginAreaID: wardA, DestinationAreaID: wardB,
			DepartureFrom: day, DepartureTo: day.AddDate(0, 0, 1), Limit: 1,
		})
		require.NoError(t, err)
		require.Len(t, trips, 1)
		require.Equal(t, "test-operator", trips[0].SearchableSnapshot.Data.Operator.Code)
		require.Equal(t, "Nhà xe", trips[0].SearchableSnapshot.Data.Operator.Name["vi"])
		require.True(t, trips[0].SearchableSnapshot.Data.Vehicle.Amenities["wifi"])
	})
}

func TestTripRepository_FindByID(t *testing.T) {
	db := newTestDB(t)
	repo := NewTripRepository(db)
	ctx := context.Background()
	_, wardA, _, wardB := seededAreas(t, db)

	departure := time.Date(2099, 2, 1, 8, 0, 0, 0, time.UTC)
	trip := newTrip(wardA, wardB, departure)
	deleted := newTrip(wardA, wardB, departure)
	deleted.Deleted = true
	createTrips(t, db, trip, deleted)

	t.Run("found", func(t *testing.T) {
		found, err := repo.FindByID(ctx, trip.ID)
		require.NoError(t, err)
		require.Equal(t, trip.ID, found.ID)
		require.True(t, found.DepartureTime.Equal(departure))
	})

	t.Run("deleted trip is not found", func(t *testing.T) {
		_, err := repo.FindByID(ctx, deleted.ID)
		requireAppError(t, err, 404, i18n.KeyTripNotFound)
	})

	t.Run("missing trip is not found", func(t *testing.T) {
		_, err := repo.FindByID(ctx, 999999999)
		requireAppError(t, err, 404, i18n.KeyTripNotFound)
	})
}

// Guards against json tags drifting from the keys the seed SQL writes.
func TestTripRepository_ReadsSeedShapedSnapshot(t *testing.T) {
	db := newTestDB(t)
	repo := NewTripRepository(db)

	var id int
	require.NoError(t, db.Raw(`
		INSERT INTO trips (operator_id, route_id, vehicle_id, origin_id, destination_id,
		                   departure_time, base_price, status, searchable_snapshot)
		VALUES (1, 1, 1, 1, 2, '2099-03-01 08:00+07', 300000, 'scheduled', jsonb_build_object(
			'operator',    jsonb_build_object('id', 1, 'code', 'phuong-trang', 'logo_url', 'https://x/logo.png'),
			'origin',      jsonb_build_object('location_id', 76, 'city', jsonb_build_object('id', 28)),
			'destination', jsonb_build_object('location_id', 64),
			'route',       jsonb_build_object('id', 29, 'distance_km', 300, 'duration_minutes', 420, 'stops_count', 4),
			'vehicle',     jsonb_build_object('id', 17, 'type', 'sleeper', 'total_seats', 40)))
		RETURNING id`).Scan(&id).Error)
	t.Cleanup(func() { require.NoError(t, db.Delete(&model.Trip{}, id).Error) })

	trip, err := repo.FindByID(context.Background(), id)
	require.NoError(t, err)

	s := trip.SearchableSnapshot.Data
	require.Equal(t, "https://x/logo.png", *s.Operator.LogoURL)
	require.Equal(t, 76, s.Origin.LocationID)
	require.Equal(t, 28, s.Origin.City.ID)
	require.Equal(t, 64, s.Destination.LocationID)
	require.Equal(t, 300.0, s.Route.DistanceKm)
	require.Equal(t, 420, s.Route.DurationMinutes)
	require.Equal(t, 4, s.Route.StopsCount)
	require.Equal(t, 40, s.Vehicle.TotalSeats)
}

func TestTripRepository_FindFacets(t *testing.T) {
	db := newTestDB(t)
	ctx := context.Background()
	provinceA, wardA, provinceB, wardB := seededAreas(t, db)

	// Operator and vehicle are rows written by the SQL seeds.
	var seeded struct {
		ID, OperatorID int
		Type           string
	}
	require.NoError(t, db.Raw("SELECT id, operator_id, type FROM vehicles WHERE amenities @> '{\"wifi\": true}' ORDER BY id LIMIT 1").Scan(&seeded).Error)
	require.NotZero(t, seeded.ID, "vehicles seed missing")

	day := time.Date(2099, 2, 15, 0, 0, 0, 0, time.FixedZone("ICT", 7*60*60))
	match := newTrip(wardA, wardB, day.Add(6*time.Hour))
	cancelled := newTrip(wardA, wardB, day.Add(7*time.Hour))
	cancelled.Status = "cancelled"
	reverse := newTrip(wardB, wardA, day.Add(8*time.Hour))
	for _, trip := range []*model.Trip{match, cancelled, reverse} {
		trip.OperatorID, trip.VehicleID = seeded.OperatorID, seeded.ID
	}
	createTrips(t, db, match, cancelled, reverse)

	facets, err := NewTripRepository(db).FindFacets(ctx, TripSearchFilter{
		OriginAreaID: provinceA, DestinationAreaID: provinceB, DepartureFrom: day, DepartureTo: day.AddDate(0, 0, 1),
	})

	require.NoError(t, err)
	require.Len(t, facets, 1)
	require.Equal(t, seeded.OperatorID, facets[0].OperatorID)
	require.NotEmpty(t, facets[0].OperatorName.Data["vi"])
	require.Equal(t, seeded.Type, facets[0].VehicleType)
	require.True(t, facets[0].Amenities.Data["wifi"])
	require.Equal(t, match.BasePrice, facets[0].BasePrice)
	require.True(t, match.DepartureTime.Equal(facets[0].DepartureTime))
}

func TestTripRepository_NarrowingFilters(t *testing.T) {
	db := newTestDB(t)
	repo := NewTripRepository(db)
	ctx := context.Background()
	_, wardA, _, wardB := seededAreas(t, db)

	vehicle := func(vehicleType, amenities string) int {
		var id int
		require.NoError(t, db.Raw(`INSERT INTO vehicles (operator_id, plate_number, type, total_seats, status, amenities)
			VALUES (1, 'NF-' || gen_random_uuid()::varchar(8), ?, 40, 'active', ?::jsonb) RETURNING id`, vehicleType, amenities).Scan(&id).Error)
		t.Cleanup(func() { require.NoError(t, db.Exec("DELETE FROM vehicles WHERE id = ?", id).Error) })
		return id
	}
	sleeper := vehicle("sleeper", `{"wifi": true, "toilet": true}`)
	seat := vehicle("seat", `{"wifi": true, "toilet": false}`)
	listed := vehicle("limousine", `["wifi"]`)

	day := time.Date(2099, 3, 15, 0, 0, 0, 0, time.FixedZone("ICT", 7*60*60))
	trip := func(vehicleID, operatorID, hour, seats int, price int64) *model.Trip {
		tr := newTrip(wardA, wardB, day.Add(time.Duration(hour)*time.Hour))
		tr.VehicleID, tr.OperatorID, tr.AvailableSeatsCount, tr.BasePrice = vehicleID, operatorID, seats, price
		return tr
	}
	a := trip(sleeper, 1, 2, 40, 300000)
	b := trip(seat, 2, 12, 1, 200000)
	c := trip(listed, 1, 23, 10, 200000)
	createTrips(t, db, a, b, c)

	tests := []struct {
		name   string
		filter TripSearchFilter
		want   []int
	}{
		{"none", TripSearchFilter{}, []int{a.ID, b.ID, c.ID}},
		{"operator", TripSearchFilter{OperatorIDs: []int{1}}, []int{a.ID, c.ID}},
		{"vehicle types are alternatives", TripSearchFilter{VehicleTypes: []string{"seat", "sleeper"}}, []int{a.ID, b.ID}},
		{"amenity as object or list", TripSearchFilter{Amenities: []string{"wifi"}}, []int{a.ID, b.ID, c.ID}},
		{"every amenity is required", TripSearchFilter{Amenities: []string{"wifi", "toilet"}}, []int{a.ID}},
		{"local departure hours", TripSearchFilter{DepartureHours: []int{23, 2}}, []int{a.ID, c.ID}},
		{"price range", TripSearchFilter{MinPrice: 250000, MaxPrice: 300000}, []int{a.ID}},
		{"enough seats", TripSearchFilter{MinSeats: 2}, []int{a.ID, c.ID}},
		{"combined", TripSearchFilter{OperatorIDs: []int{1}, MaxPrice: 250000}, []int{c.ID}},
		{"latest first", TripSearchFilter{Sort: "departure_desc"}, []int{c.ID, b.ID, a.ID}},
		{"cheapest first, then earliest", TripSearchFilter{Sort: "price_asc"}, []int{b.ID, c.ID, a.ID}},
		{"dearest first, then earliest", TripSearchFilter{Sort: "price_desc"}, []int{a.ID, b.ID, c.ID}},
		{"unknown sort uses the default", TripSearchFilter{Sort: "id; DROP TABLE x"}, []int{a.ID, b.ID, c.ID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.filter.DepartureFrom, tt.filter.DepartureTo = day, day.AddDate(0, 0, 1)
			trips, err := repo.Search(ctx, tt.filter)
			require.NoError(t, err)
			ids := make([]int, len(trips))
			for i, tr := range trips {
				ids[i] = tr.ID
			}
			require.Equal(t, tt.want, ids)

			tt.filter.Limit, tt.filter.Offset = 1, 1
			total, err := repo.Count(ctx, tt.filter)
			require.NoError(t, err)
			require.Equal(t, int64(len(tt.want)), total, "paging does not change the total")
		})
	}
}
