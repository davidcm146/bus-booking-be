package model

import "time"

type SeatStatus string

const (
	SeatStatusAvailable SeatStatus = "available"
	SeatStatusHeld      SeatStatus = "held"
	SeatStatusBooked    SeatStatus = "booked"
)

type SeatInventory struct {
	ID           int `gorm:"primaryKey"`
	TripID       int
	SeatNo       string
	Floor        *int
	RowNo        *int
	ColumnNo     *int
	Type         *string
	Price        int64
	Status       SeatStatus
	HeldUntil    *time.Time
	HeldByUserID *int
	BookingID    *int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
