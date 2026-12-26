package model

import (
	"time"

	"github.com/davidcm146/bus-booking-be/internal/shared/jsonb"
)

// StopType enumerates the kinds of stop on a route.
type StopType string

const (
	StopTypePickup  StopType = "pickup"
	StopTypeRest    StopType = "rest"
	StopTypeDropoff StopType = "dropoff"
)

// Route maps to the `routes` table.
type Route struct {
	ID                       int `gorm:"primaryKey"`
	OperatorID               int
	OriginID                 int
	DestinationID            int
	Name                     jsonb.JSON[LocalizedText]
	DistanceKm               *float64
	EstimatedDurationMinutes *int
	Status                   string
	RouteSnapshot            jsonb.JSON[RouteSnapshot]
	CreatedAt                time.Time
	UpdatedAt                time.Time
	Deleted                  bool
	DeletedAt                *time.Time
}

// RouteSnapshot is the routes.route_snapshot JSONB document.
// The json tags describe the stored document's keys, not the API output.
type RouteSnapshot struct {
	Operator    SnapshotOperator    `json:"operator"`
	Origin      SnapshotEndpoint    `json:"origin"`
	Destination SnapshotEndpoint    `json:"destination"`
	Stops       []RouteSnapshotStop `json:"stops"`
}

type RouteSnapshotStop struct {
	Order                int           `json:"order"`
	LocationID           int           `json:"location_id"`
	Name                 LocalizedText `json:"name"`
	Type                 StopType      `json:"type"`
	Address              *string       `json:"address"`
	Lat                  *float64      `json:"lat"`
	Lng                  *float64      `json:"lng"`
	OffsetMinutes        int           `json:"offset_minutes"`
	DistanceFromOriginKm float64       `json:"distance_from_origin_km"`
	StopDurationMinutes  int           `json:"stop_duration_minutes"`
}
