package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func (handler *HTTPHandler) MetaVerification(context echo.Context) error {
	return context.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

func (handler *HTTPHandler) ReceiveWhatsAppMessage(context echo.Context) error {
	return context.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

func (handler *HTTPHandler) SendWhatsAppMessage(context echo.Context) error {
	return context.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
	})
}

func (handler *HTTPHandler) IntegrationHealth(context echo.Context) error {
	return context.JSON(http.StatusOK, map[string]interface{}{
		"success": true,
	})
}
