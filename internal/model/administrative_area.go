package model

import (
	"time"

	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
)

type AdministrativeArea struct {
	ID        int `gorm:"primaryKey"`
	ParentID  *int
	Name      jsonb.JSON[LocalizedText]
	Code      *string
	Latitude  *float64
	Longitude *float64
	CreatedAt time.Time
	UpdatedAt time.Time
	Deleted   bool
	DeletedAt *time.Time
}
