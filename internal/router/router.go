package router

import (
	"time"

	"github.com/davidcm146/bus-booking-be/configs"
	"github.com/davidcm146/bus-booking-be/internal/handler"
	"github.com/davidcm146/bus-booking-be/internal/middleware"
	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Handlers groups all handler references the router needs.
type Handlers struct {
	User    *handler.UserHandler
	Auth    *handler.AuthHandler
	Trip    *handler.TripHandler
	Area    *handler.AdministrativeAreaHandler
	Booking *handler.BookingHandler
	// CurrentRole backs the admin-only routes.
	CurrentRole middleware.RoleLookup
}

// New creates and configures the Gin engine with all route groups.
func New(h *Handlers, jwtSecret string, app configs.AppConfig) *gin.Engine {
	r := gin.Default()

	// --- Global middleware ---
	r.Use(cors.New(cors.Config{
		AllowOrigins:     app.CORSOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	r.Use(middleware.I18n())

	// --- Health check ---
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// --- API v1 ---

	v1 := r.Group("/api/v1")
	{
		registerUserRoutes(v1, h.User, h.CurrentRole, jwtSecret)
		registerAuthRoutes(v1, h.Auth, jwtSecret)
		registerTripRoutes(v1, h.Trip)
		registerAdministrativeAreaRoutes(v1, h.Area)
		registerBookingRoutes(v1, h.Booking, jwtSecret, app.MockPayment)
	}

	return r
}

func registerAuthRoutes(rg *gin.RouterGroup, h *handler.AuthHandler, jwtSecret string) {
	auth := rg.Group("/auth")
	limit := middleware.RateLimit(constant.AuthRateEvery, constant.AuthRateBurst)
	{
		auth.POST("/signup", limit, h.Signup)
		auth.POST("/login", limit, h.Login)
		auth.GET("/me", middleware.AuthMiddleware(jwtSecret), h.Me)
		auth.PUT("/me", middleware.AuthMiddleware(jwtSecret), h.UpdateMe)
		auth.GET("/google", h.GoogleRedirect)
		auth.GET("/google/callback", h.GoogleCallback)
	}
}

// registerUserRoutes registers all /users endpoints (admin only).
func registerUserRoutes(rg *gin.RouterGroup, h *handler.UserHandler, currentRole middleware.RoleLookup, jwtSecret string) {
	users := rg.Group("/users", middleware.AuthMiddleware(jwtSecret), middleware.RequireRole(currentRole, model.RoleAdmin))
	{
		users.POST("", h.Create)
		users.GET("", h.GetAll)
		users.GET("/:id", h.GetByID)
		users.PUT("/:id", h.Update)
		users.DELETE("/:id", h.Delete)
	}
}

// registerTripRoutes registers all /trips endpoints (public).
func registerTripRoutes(rg *gin.RouterGroup, h *handler.TripHandler) {
	trips := rg.Group("/trips")
	{
		trips.GET("", h.Search)
		trips.GET("/filters", h.Filters)
		trips.GET("/:id", h.GetByID)
		trips.GET("/:id/seats", h.GetSeats)
	}
}

// registerAdministrativeAreaRoutes registers all /administrative-areas endpoints (public).
func registerAdministrativeAreaRoutes(rg *gin.RouterGroup, h *handler.AdministrativeAreaHandler) {
	areas := rg.Group("/administrative-areas")
	{
		areas.GET("", h.Search)
	}
}

// registerBookingRoutes registers all /bookings endpoints.
func registerBookingRoutes(rg *gin.RouterGroup, h *handler.BookingHandler, jwtSecret string, mockPayment bool) {
	bookings := rg.Group("/bookings")
	guestLimit := middleware.RateLimit(constant.BookingRateEvery, constant.BookingRateBurst)
	{
		bookings.POST("", middleware.RateLimit(constant.BookingRateEvery, constant.BookingRateBurst),
			middleware.OptionalAuthMiddleware(jwtSecret), h.Create)
		bookings.GET("/my", middleware.AuthMiddleware(jwtSecret), h.GetMy)
		bookings.GET("/:id", middleware.AuthMiddleware(jwtSecret), h.GetByIDOrCode)
		bookings.POST("/lookup", guestLimit, h.Lookup)
		bookings.POST("/:id/cancel", guestLimit, middleware.OptionalAuthMiddleware(jwtSecret), h.Cancel)
		if mockPayment {
			bookings.POST("/:id/mock-payment", middleware.AuthMiddleware(jwtSecret), h.MockPay)
		}
	}
}
