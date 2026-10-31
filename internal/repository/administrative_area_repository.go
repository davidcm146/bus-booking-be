package repository

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/model"
)

type AdministrativeAreaSearchFilter struct {
	Search string
	Limit  int
	Offset int
}

type AdministrativeAreaRepository interface {
	SearchRoots(ctx context.Context, filter AdministrativeAreaSearchFilter) ([]model.AdministrativeArea, error)
}
