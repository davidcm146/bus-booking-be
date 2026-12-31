package module

import (
	"context"

	"github.com/davidcm146/bus-booking-be/internal/handler"
	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/service"
	"gorm.io/gorm"
)

type UserModule struct {
	Handler     *handler.UserHandler
	CurrentRole func(ctx context.Context, userID int) (model.UserRole, error)
}

func NewUserModule(db *gorm.DB) *UserModule {
	userRepo := repository.NewUserRepository(db)
	svc := service.NewUserService(userRepo, repository.NewRoleRepository(db))
	return &UserModule{
		Handler: handler.NewUserHandler(svc),
		CurrentRole: func(ctx context.Context, userID int) (model.UserRole, error) {
			user, err := userRepo.FindByID(ctx, userID)
			if err != nil {
				return "", err
			}
			return user.RoleName(), nil
		},
	}
}
