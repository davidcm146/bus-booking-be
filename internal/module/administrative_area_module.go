package module

import (
	"github.com/davidcm146/bus-booking-be/internal/handler"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/service"
	"gorm.io/gorm"
)

type AdministrativeAreaModule struct {
	Handler *handler.AdministrativeAreaHandler
}

func NewAdministrativeAreaModule(db *gorm.DB) *AdministrativeAreaModule {
	svc := service.NewAdministrativeAreaService(repository.NewAdministrativeAreaRepository(db))
	return &AdministrativeAreaModule{
		Handler: handler.NewAdministrativeAreaHandler(svc),
	}
}
