package repository

import (
	"context"
	"testing"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/stretchr/testify/require"
)

func TestRouteRepository_FindByID(t *testing.T) {
	db := newTestDB(t)
	repo := NewRouteRepository(db)
	ctx := context.Background()

	route := &model.Route{
		OperatorID: 1, OriginID: 1, DestinationID: 2, Status: "active",
		Name: jsonb.New(model.LocalizedText{"vi": "Cà Mau - Sài Gòn", "en": "Ca Mau - Ho Chi Minh City"}),
		RouteSnapshot: jsonb.New(model.RouteSnapshot{Stops: []model.RouteSnapshotStop{
			{Order: 1, LocationID: 10, Name: model.LocalizedText{"vi": "Bến xe Cà Mau"}, Type: model.StopTypePickup},
			{Order: 2, LocationID: 20, Name: model.LocalizedText{"vi": "Bến xe Miền Tây"}, Type: model.StopTypeDropoff, OffsetMinutes: 510},
		}}),
	}
	deleted := &model.Route{OperatorID: 1, OriginID: 1, DestinationID: 2, Status: "active",
		Name: jsonb.New(model.LocalizedText{"vi": "Đã xoá"}), Deleted: true}
	for _, r := range []*model.Route{route, deleted} {
		require.NoError(t, db.Create(r).Error)
	}
	t.Cleanup(func() { require.NoError(t, db.Delete(&model.Route{}, []int{route.ID, deleted.ID}).Error) })

	t.Run("found with snapshot", func(t *testing.T) {
		found, err := repo.FindByID(ctx, route.ID)
		require.NoError(t, err)
		require.Equal(t, "Cà Mau - Sài Gòn", found.Name.Data["vi"])
		require.Len(t, found.RouteSnapshot.Data.Stops, 2)
		require.Equal(t, model.StopTypeDropoff, found.RouteSnapshot.Data.Stops[1].Type)
		require.Equal(t, 510, found.RouteSnapshot.Data.Stops[1].OffsetMinutes)
	})

	t.Run("deleted route is not found", func(t *testing.T) {
		_, err := repo.FindByID(ctx, deleted.ID)
		requireAppError(t, err, 404, i18n.KeyRouteNotFound)
	})
}

// Guards against json tags drifting from the keys the seed SQL writes.
func TestRouteRepository_ReadsSeedShapedSnapshot(t *testing.T) {
	db := newTestDB(t)
	repo := NewRouteRepository(db)

	var id int
	require.NoError(t, db.Raw(`
		INSERT INTO routes (operator_id, origin_id, destination_id, name, status, route_snapshot)
		VALUES (1, 1, 2, '{"vi": "Test"}', 'active', jsonb_build_object(
			'origin', jsonb_build_object('location_id', 76),
			'stops',  jsonb_build_array(jsonb_build_object(
				'order', 2, 'location_id', 70, 'type', 'rest', 'offset_minutes', 86,
				'distance_from_origin_km', 64.5, 'stop_duration_minutes', 10))))
		RETURNING id`).Scan(&id).Error)
	t.Cleanup(func() { require.NoError(t, db.Delete(&model.Route{}, id).Error) })

	route, err := repo.FindByID(context.Background(), id)
	require.NoError(t, err)

	s := route.RouteSnapshot.Data
	require.Equal(t, 76, s.Origin.LocationID)
	require.Equal(t, model.RouteSnapshotStop{
		Order: 2, LocationID: 70, Type: model.StopTypeRest,
		OffsetMinutes: 86, DistanceFromOriginKm: 64.5, StopDurationMinutes: 10,
	}, s.Stops[0])
}
