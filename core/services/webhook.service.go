package services

import (
	"context"
	"crypto/hmac"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/diagnoxix/core/ports"
	"github.com/labstack/echo/v4"
)

func (s *ServicesHandler) MetaVerification(ctx echo.Context) error {
	mode := ctx.QueryParam("hub.mode")
	token := ctx.QueryParam("hub.verify_token")
	challenge := ctx.QueryParam("hub.challenge")
	verifyToken := s.webhookService.VerifyToken()

	if mode != "subscribe" ||
		verifyToken == "" ||
		!hmac.Equal(
			[]byte(token),
			[]byte(verifyToken),
		) {
		return ctx.NoContent(http.StatusForbidden)
	}
	return ctx.String(http.StatusOK, challenge)
}

func (s *ServicesHandler) ReceiveWhatsAppMessage(ctx echo.Context) error {
	payload, err := io.ReadAll(ctx.Request().Body)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "unable to read webhook payload"})
	}
	if !s.webhookService.VerifySignature(payload, ctx.Request().Header.Get("X-Hub-Signature-256")) {
		return ctx.JSON(http.StatusForbidden, map[string]interface{}{"success": false, "error": "invalid webhook signature"})
	}
	providerMessageID, err := s.webhookService.ReceiveMessage(payload)
	if err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "invalid webhook payload"})
	}
	if s.whatsappInboundRepo == nil {
		return ctx.JSON(http.StatusServiceUnavailable, map[string]interface{}{"success": false, "error": "webhook persistence unavailable"})
	}
	inboxID, duplicate, err := s.whatsappInboundRepo.PersistInbound(context.Background(), payload, providerMessageID)
	if err != nil {
		return ctx.JSON(http.StatusServiceUnavailable, map[string]interface{}{"success": false, "error": "unable to persist webhook event"})
	}
	if !duplicate {
		go func() {
			processCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			_ = s.whatsappInboundRepo.ProcessInbound(processCtx, inboxID)
		}()
	}
	return ctx.JSON(http.StatusOK, map[string]interface{}{"success": true})
}

func (s *ServicesHandler) SendWhatsAppMessage(ctx echo.Context) error {
	var request struct {
		PhoneNumber string `json:"phone_number"`
		To          string `json:"to"`
		Message     string `json:"message"`
		Text        string `json:"text"`
		Interactive *struct {
			Header  string                            `json:"header"`
			Body    string                            `json:"body"`
			Footer  string                            `json:"footer"`
			Buttons []ports.WhatsAppInteractiveButton `json:"buttons"`
		} `json:"interactive"`
	}
	if err := json.NewDecoder(ctx.Request().Body).Decode(&request); err != nil {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "invalid request payload"})
	}
	if request.PhoneNumber == "" {
		request.PhoneNumber = request.To
	}
	if request.Message == "" {
		request.Message = request.Text
	}
	if request.PhoneNumber == "" {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "phone_number (or to) is required"})
	}
	if request.Interactive == nil && request.Message == "" {
		return ctx.JSON(http.StatusBadRequest, map[string]interface{}{"success": false, "error": "phone_number (or to) and message (or text) are required"})
	}
	if request.Interactive != nil {
		if err := s.webhookService.SendInteractiveReply(request.PhoneNumber, ports.WhatsAppInteractiveReply{
			Header:  request.Interactive.Header,
			Body:    request.Interactive.Body,
			Footer:  request.Interactive.Footer,
			Buttons: request.Interactive.Buttons,
		}); err != nil {
			return ctx.JSON(http.StatusBadGateway, map[string]interface{}{"success": false, "error": err.Error()})
		}
		return ctx.JSON(http.StatusOK, map[string]interface{}{"success": true})
	}
	if err := s.webhookService.SendMessage(request.PhoneNumber, request.Message); err != nil {
		return ctx.JSON(http.StatusBadGateway, map[string]interface{}{"success": false, "error": err.Error()})
	}
	return ctx.JSON(http.StatusOK, map[string]interface{}{"success": true})
}

func (s *ServicesHandler) WhatsAppIntegrationHealth(ctx echo.Context) error {
	if err := s.webhookService.IntegrationHealth(); err != nil {
		return ctx.JSON(http.StatusServiceUnavailable, map[string]interface{}{"success": false, "error": err.Error()})
	}
	return ctx.JSON(http.StatusOK, map[string]interface{}{"success": true})
}
