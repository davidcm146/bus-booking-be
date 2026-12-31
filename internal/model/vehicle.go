package model

import (
	"encoding/json"
	"slices"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
)

// Vehicle maps to the `vehicles` table.
type Vehicle struct {
	ID          int `gorm:"primaryKey"`
	OperatorID  int
	PlateNumber string
	Type        string
	TotalSeats  int
	Status      string
	Amenities   jsonb.JSON[VehicleAmenities]
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Deleted     bool
	DeletedAt   *time.Time
}

// VehicleAmenities is the vehicles.amenities document, e.g. {"wifi": true, "tv": false}.
// It also accepts the column's default shape, a list such as ["wifi", "water"].
type VehicleAmenities map[string]bool

func (a *VehicleAmenities) UnmarshalJSON(b []byte) error {
	var m map[string]bool
	if err := json.Unmarshal(b, &m); err == nil {
		*a = m
		return nil
	}

	var list []string
	if err := json.Unmarshal(b, &list); err != nil {
		return err
	}
	m = make(map[string]bool, len(list))
	for _, name := range list {
		m[name] = true
	}
	*a = m
	return nil
}

// Enabled returns the names of available amenities, sorted.
func (a VehicleAmenities) Enabled() []string {
	names := make([]string, 0, len(a))
	for name, ok := range a {
		if ok {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return names
}
