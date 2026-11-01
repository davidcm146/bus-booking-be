package middleware

import (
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

// OptionalAuthMiddleware inspects Authorization header if present.
// If valid, it attaches auth.Context; otherwise it continues unauthenticated.
func OptionalAuthMiddleware(jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader != "" {
			if token, ok := utils.ExtractBearerToken(authHeader); ok {
				if claims, err := utils.ParseToken(token, jwtSecret); err == nil {
					authCtx := &auth.Context{
						UserID: claims.UserID,
						Role:   claims.Role,
					}
					ctx := auth.WithContext(c.Request.Context(), authCtx)
					if c.Query("lang") == "" && claims.Language != "" {
						ctx = i18n.WithLocalizer(ctx, i18n.NewLocalizer(claims.Language))
					}
					c.Request = c.Request.WithContext(ctx)
				}
			}
		}
		c.Next()
	}
}

// RequireRole allows the request through only when the authenticated user
// has one of the given roles. It must run after AuthMiddleware.
func RequireRole(roles ...model.UserRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		authCtx, ok := auth.FromContext(c.Request.Context())
		if !ok {
			response.Error(c, apperror.ErrUnauthorized)
			c.Abort()
			return
		}
		if !slices.Contains(roles, model.UserRole(authCtx.Role)) {
			response.Error(c, apperror.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}
