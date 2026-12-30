package services

import (
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/diagnoxix/adapters/db"
	"github.com/diagnoxix/core/domain"
	"github.com/diagnoxix/core/utils"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func TestMain(m *testing.M) {
	utils.Logger = zap.NewNop()
	utils.Sugar = utils.Logger.Sugar()
	os.Exit(m.Run())
}

func newServiceTestContext(method, target, body string) (echo.Context, *httptest.ResponseRecorder) {
	e := echo.New()
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	recorder := httptest.NewRecorder()
	return e.NewContext(request, recorder), recorder
}

func setServiceTestUser(c echo.Context, userType string) *domain.CurrentUserDTO {
	user := &domain.CurrentUserDTO{
		UserID:   uuid.New(),
		UserType: db.UserEnum(userType),
	}
	c.Set("user", jwt.NewWithClaims(jwt.SigningMethodHS256, &domain.JwtCustomClaimsDTO{
		UserID:   user.UserID,
		UserType: user.UserType,
	}))
	return user
}
