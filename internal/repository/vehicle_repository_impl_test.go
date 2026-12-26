package repository

import (
	"context"
	"testing"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
	"github.com/stretchr/testify/require"
)

func TestVehicleRepository_FindByID(t *testing.T) {
	db := newTestDB(t)
	repo := NewVehicleRepository(db)
	ctx := context.Background()

	withAmenities := &model.Vehicle{OperatorID: 1, PlateNumber: "TEST-VEH-001", Type: "limousine", TotalSeats: 22, Status: "active",
		Amenities: jsonb.New(model.VehicleAmenities{"wifi": true, "tv": false})}
	deleted := &model.Vehicle{OperatorID: 1, PlateNumber: "TEST-VEH-002", Type: "seat", TotalSeats: 45, Status: "active", Deleted: true,
		Amenities: jsonb.New(model.VehicleAmenities{})}
	for _, v := range []*model.Vehicle{withAmenities, deleted} {
		require.NoError(t, db.Create(v).Error)
	}
	// Inserted without amenities, so the column keeps its default '[]'.
	var defaultID int
	require.NoError(t, db.Raw(`INSERT INTO vehicles (operator_id, plate_number, type, total_seats, status)
		VALUES (1, 'TEST-VEH-003', 'sleeper', 40, 'active') RETURNING id`).Scan(&defaultID).Error)
	t.Cleanup(func() {
		require.NoError(t, db.Delete(&model.Vehicle{}, []int{withAmenities.ID, deleted.ID, defaultID}).Error)
	})

	t.Run("found with amenities object", func(t *testing.T) {
		found, err := repo.FindByID(ctx, withAmenities.ID)
		require.NoError(t, err)
		require.Equal(t, "TEST-VEH-001", found.PlateNumber)
		require.Equal(t, []string{"wifi"}, found.Amenities.Data.Enabled())
	})

	t.Run("default empty list amenities", func(t *testing.T) {
		found, err := repo.FindByID(ctx, defaultID)
		require.NoError(t, err)
		require.Empty(t, found.Amenities.Data.Enabled())
	})

	t.Run("deleted vehicle is not found", func(t *testing.T) {
		_, err := repo.FindByID(ctx, deleted.ID)
		requireAppError(t, err, 404, i18n.KeyVehicleNotFound)
	})
}
