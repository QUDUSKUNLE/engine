package handlers

import (
	"github.com/labstack/echo/v4"
)

func (handler *HTTPHandler) MetaVerification(context echo.Context) error {
	return handler.service.MetaVerification(context)
}

func (handler *HTTPHandler) ReceiveWhatsAppMessage(context echo.Context) error {
	return handler.service.ReceiveWhatsAppMessage(context)
}

func (handler *HTTPHandler) SendWhatsAppMessage(context echo.Context) error {
	return handler.service.SendWhatsAppMessage(context)
}

func (handler *HTTPHandler) IntegrationHealth(context echo.Context) error {
	return handler.service.WhatsAppIntegrationHealth(context)
}
