package middleware

import (
	"context"
	"slices"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/auth"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/shared/response"
	"github.com/davidcm146/bus-booking-be/internal/utils"
	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates the JWT token from the Authorization header
// and sets userID and role in the gin context for downstream handlers.
func AuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, apperror.Unauthorized(i18n.KeyAuthMissingHeader))
			c.Abort()
			return
		}

		token, ok := utils.ExtractBearerToken(authHeader)
		if !ok {
			response.Error(c, apperror.Unauthorized(i18n.KeyAuthInvalidFormat))
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(token, jwtSecret)
		if err != nil {
			response.Error(c, apperror.Unauthorized(i18n.KeyAuthInvalidToken))
			c.Abort()
			return
		}

		authCtx := &auth.Context{
			UserID: claims.UserID,
			Role:   claims.Role,
		}

		ctx := auth.WithContext(c.Request.Context(), authCtx)
		if c.Query("lang") == "" && claims.Language != "" {
			ctx = i18n.WithLocalizer(ctx, i18n.NewLocalizer(claims.Language))
		}
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// OptionalAuthMiddleware lets requests without a token through as guests.
// A token that is sent must be valid, so an expired session never books as a guest.
func OptionalAuthMiddleware(jwtSecret string) gin.HandlerFunc {
	required := AuthMiddleware(jwtSecret)
	return func(c *gin.Context) {
		if c.GetHeader("Authorization") == "" {
			c.Next()
			return
		}
		required(c)
	}
}

// RoleLookup returns the role a user has now, which may differ from the one in their token.
type RoleLookup func(ctx context.Context, userID int) (model.UserRole, error)

// RequireRole allows the request through only when the authenticated user
// currently has one of the given roles. It must run after AuthMiddleware.
func RequireRole(currentRole RoleLookup, roles ...model.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		authCtx, ok := auth.FromContext(c.Request.Context())
		if !ok {
			response.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}
		role, err := currentRole(c.Request.Context(), authCtx.UserID)
		if err != nil {
			if apperror.IsNotFound(err) {
				err = apperror.ErrUnauthorized
			}
			response.Error(c, err)
			c.Abort()
			return
		}
		if !slices.Contains(roles, role) {
			response.Error(c, apperror.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}
