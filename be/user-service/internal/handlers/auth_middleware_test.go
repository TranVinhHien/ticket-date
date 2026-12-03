package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/TranVinhHien/ticket-date/be/common/constants"
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func TestAuthMiddlewareSetsStandardHeaderKeys(t *testing.T) {
	gin.SetMode(gin.TestMode)
	config.App.Token.Secret = "test-secret"
	authSvc := services.NewAuthService(nil)

	uid := uuid.New()
	tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, services.JWTClaims{
		UserID: uid,
		Email:  "alice@example.com",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}).SignedString([]byte(config.App.Token.Secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	r := gin.New()
	r.GET("/me", AuthMiddleware(authSvc), func(c *gin.Context) {
		gotID, ok := requestUserID(c)
		if !ok {
			return
		}
		c.String(http.StatusOK, gotID.String())
	})

	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set(constants.HeaderAuthorization, "Bearer "+tok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", w.Code, w.Body.String())
	}
	if w.Body.String() != uid.String() {
		t.Fatalf("expected user id %s, got %s", uid.String(), w.Body.String())
	}
}
