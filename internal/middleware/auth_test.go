package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/model"
	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/auth"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/davidcm146/bus-booking-be/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

const mwSecret = "mw-test-secret"

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	i18n.Init()
	m.Run()
}

// guarded sets up a route protected by AuthMiddleware so we can assert
// whether c.Next() was reached (200) or aborted (4xx).
func guarded(secret string) *gin.Engine {
	r := gin.New()
	r.GET("/protected", AuthMiddleware(secret), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})
	return r
}

func TestAuthMiddleware(t *testing.T) {
	token, err := utils.GenerateToken(5, "passenger", "vi", mwSecret, time.Hour)
	require.NoError(t, err)

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
	}{
		{"valid token", "Bearer " + token, http.StatusOK},
		{"missing header", "", http.StatusUnauthorized},
		{"wrong scheme", "Basic " + token, http.StatusUnauthorized},
		{"invalid token", "Bearer garbage-token", http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := guarded(mwSecret)

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			require.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

func TestAuthMiddleware_WrongSecret(t *testing.T) {
	r := guarded(mwSecret)
	token, err := utils.GenerateToken(5, "passenger", "en", "different-secret", time.Hour)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestAuthMiddleware_SetsAuthContext(t *testing.T) {
	r := gin.New()
	r.GET("/check", AuthMiddleware(mwSecret), func(c *gin.Context) {
		authCtx, ok := auth.FromContext(c.Request.Context())
		require.True(t, ok)
		require.Equal(t, 5, authCtx.UserID)
		require.Equal(t, "passenger", authCtx.Role)
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	token, err := utils.GenerateToken(5, "passenger", "en", mwSecret, time.Hour)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodGet, "/check", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
}

func TestAuthMiddleware_StoredLanguage(t *testing.T) {
	newRouter := func() *gin.Engine {
		r := gin.New()
		r.Use(I18n())
		r.GET("/check", AuthMiddleware(mwSecret), func(c *gin.Context) {
			c.String(http.StatusOK, i18n.T(c.Request.Context(), string(i18n.KeyAuthMissingHeader), nil))
		})
		return r
	}

	t.Run("claim language wins over Accept-Language", func(t *testing.T) {
		token, err := utils.GenerateToken(5, "passenger", "vi", mwSecret, time.Hour)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodGet, "/check", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept-Language", "en")
		rec := httptest.NewRecorder()
		newRouter().ServeHTTP(rec, req)

		require.Equal(t, "Thiếu tiêu đề xác thực", rec.Body.String())
	})

	t.Run("lang query param wins over claim", func(t *testing.T) {
		token, err := utils.GenerateToken(5, "passenger", "vi", mwSecret, time.Hour)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodGet, "/check?lang=en", nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		newRouter().ServeHTTP(rec, req)

		require.Equal(t, "Missing authorization header", rec.Body.String())
	})
}

func TestOptionalAuthMiddleware(t *testing.T) {
	valid, err := utils.GenerateToken(5, "passenger", "en", mwSecret, time.Hour)
	require.NoError(t, err)
	expired, err := utils.GenerateToken(5, "passenger", "en", mwSecret, -time.Hour)
	require.NoError(t, err)

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
		wantUser   bool
	}{
		{"no token is a guest", "", http.StatusOK, false},
		{"valid token is the user", "Bearer " + valid, http.StatusOK, true},
		{"expired token is rejected, not a guest", "Bearer " + expired, http.StatusUnauthorized, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sawUser := false
			r := gin.New()
			r.GET("/", OptionalAuthMiddleware(mwSecret), func(c *gin.Context) {
				_, sawUser = auth.FromContext(c.Request.Context())
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			require.Equal(t, tt.wantStatus, rec.Code)
			require.Equal(t, tt.wantUser, sawUser)
		})
	}
}

func TestRequireRole(t *testing.T) {
	adminToken, err := utils.GenerateToken(1, "admin", "en", mwSecret, time.Hour)
	require.NoError(t, err)

	tests := []struct {
		name        string
		authHeader  string
		currentRole model.UserRole
		lookupErr   error
		wantStatus  int
	}{
		{"allowed role", "Bearer " + adminToken, model.RoleAdmin, nil, http.StatusOK},
		{"demoted admin with an old admin token is forbidden", "Bearer " + adminToken, model.RolePassenger, nil, http.StatusForbidden},
		{"deleted admin with an old admin token is unauthorized", "Bearer " + adminToken, "", apperror.ErrNotFound, http.StatusUnauthorized},
		{"failed lookup lets nobody in", "Bearer " + adminToken, "", apperror.ErrInternal, http.StatusInternalServerError},
		{"no token is unauthorized", "", model.RoleAdmin, nil, http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lookup := func(context.Context, int) (model.UserRole, error) { return tt.currentRole, tt.lookupErr }
			r := gin.New()
			r.GET("/admin", AuthMiddleware(mwSecret), RequireRole(lookup, model.RoleAdmin), func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{"ok": true})
			})

			req := httptest.NewRequest(http.MethodGet, "/admin", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)

			require.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

func TestRequireRole_WithoutAuthMiddleware(t *testing.T) {
	r := gin.New()
	r.GET("/admin", RequireRole(nil, model.RoleAdmin), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))

	require.Equal(t, http.StatusUnauthorized, rec.Code)
}
