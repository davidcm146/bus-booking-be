package response

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/davidcm146/bus-booking-be/internal/shared/apperror"
	"github.com/davidcm146/bus-booking-be/internal/shared/i18n"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestError_LogsCauseOfServerErrorsOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	i18n.Init()
	cause := errors.New("connection refused")

	tests := []struct {
		name    string
		err     error
		status  int
		wantLog bool
	}{
		{"internal app error", apperror.Internal(i18n.KeyTripFailedFetch).WithCause(cause), http.StatusInternalServerError, true},
		{"unknown error", cause, http.StatusInternalServerError, true},
		{"client error", apperror.NotFound(i18n.KeyTripNotFound).WithCause(cause), http.StatusNotFound, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
			t.Cleanup(func() { slog.SetDefault(previous) })

			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodGet, "/trips", nil)
			Error(c, tt.err)

			require.Equal(t, tt.status, rec.Code)
			require.NotContains(t, rec.Body.String(), cause.Error(), "the cause never reaches the client")
			require.Equal(t, tt.wantLog, bytes.Contains(logs.Bytes(), []byte(cause.Error())))
		})
	}
}

func TestMeta_OnlyOnPaginatedResponses(t *testing.T) {
	gin.SetMode(gin.TestMode)
	body := func(send func(c *gin.Context)) string {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		send(c)
		return rec.Body.String()
	}

	require.JSONEq(t, `{"success": true, "data": [1]}`,
		body(func(c *gin.Context) { Success(c, []int{1}) }))
	require.JSONEq(t, `{"success": true, "data": [], "meta": {"total": 0, "page": 1, "limit": 25}}`,
		body(func(c *gin.Context) { Paginated(c, []int{}, PageMeta{Page: 1, Limit: 25}) }))
}
