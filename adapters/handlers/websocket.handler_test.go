package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/diagnoxix/core/services/websocket"
	"github.com/labstack/echo/v4"
)

func TestGetWebSocketStatsHandler(t *testing.T) {
	handler := &HTTPHandler{}
	handler.service.WebSocketManager = websocket.NewWebSocketManager()
	e := echo.New()
	request := httptest.NewRequest(http.MethodGet, "/v1/ws/stats", nil)
	recorder := httptest.NewRecorder()

	if err := handler.GetWebSocketStatsHandler(e.NewContext(request, recorder)); err != nil {
		t.Fatalf("GetWebSocketStatsHandler() error = %v", err)
	}

	var body struct {
		Success bool `json:"success"`
		Data    struct {
			ConnectedClients int    `json:"connected_clients"`
			Status           string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !body.Success || body.Data.ConnectedClients != 0 || body.Data.Status != "active" {
		t.Fatalf("stats response = %#v", body)
	}
}

func TestSendTestNotificationHandlerInvalidRequest(t *testing.T) {
	handler := &HTTPHandler{}
	e := echo.New()
	request := httptest.NewRequest(http.MethodPost, "/v1/ws/test-notification", strings.NewReader("{"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	recorder := httptest.NewRecorder()

	if err := handler.SendTestNotificationHandler(e.NewContext(request, recorder)); err != nil {
		t.Fatalf("SendTestNotificationHandler() error = %v", err)
	}
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}
