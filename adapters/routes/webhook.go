package routes

import (
	"net/http"

	"github.com/diagnoxix/adapters/handlers"
	"github.com/labstack/echo/v4"
)

func WebhookRoutes(group *echo.Group, handler *handlers.HTTPHandler) {
	webhookGroup := []routeConfig{
		{
			method:  http.MethodGet,
			path:    "/whatsapp/webhook",
			handler: handler.MetaVerification,
			// factory:     func() interface{} { return &domain.RegisterationDTO{} },
			description: "Meta Webhook Verification",
		},
		{
			method:  http.MethodPost,
			path:    "/whatsapp/webhook",
			handler: handler.ReceiveWhatsAppMessage,
			// factory:     func() interface{} { return &domain.RegisterationDTO{} },
			description: "Receive WhatsApp Messages",
		},
		{
			method:  http.MethodPost,
			path:    "/whatsapp/send",
			handler: handler.SendWhatsAppMessage,
			// factory:     func() interface{} { return &domain.RegisterationDTO{} },
			description: "Send WhatsApp Messages",
		},
		{
			method:  http.MethodGet,
			path:    "/whatsapp/status",
			handler: handler.IntegrationHealth,
			// factory:     func() interface{} { return &domain.RegisterationDTO{} },
			description: "Integration Health",
		},
	}

	registerRoutes(group, webhookGroup)
}
