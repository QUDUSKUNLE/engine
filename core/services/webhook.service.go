package services

import (
	"crypto/hmac"
	"net/http"

	"github.com/labstack/echo/v4"
)

func (s *ServicesHandler) MetaVerification(ctx echo.Context) error {
	mode := ctx.QueryParam("hub.mode")
	token := ctx.QueryParam("hub.verify_token")
	challenge := ctx.QueryParam("hub.challenge")

	if mode != "subscribe" ||
		!hmac.Equal(
			[]byte(token),
			[]byte(s.webhookService.VerifyToken()),
		) {
		return ctx.NoContent(http.StatusForbidden)
	}
	return ctx.String(http.StatusOK, challenge)
}
