package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/diagnoxix/core/services"
	"github.com/labstack/echo/v4"
)

func TestCacheHandlersWithoutCache(t *testing.T) {
	handler := &HTTPHandler{}
	handler.service.AI = services.NewAIService("")

	tests := []struct {
		name   string
		method string
		target string
		call   func(echo.Context) error
		status int
	}{
		{
			name: "get stats", method: http.MethodGet, target: "/v1/cache/stats",
			call: handler.GetCacheStatsHandler, status: http.StatusInternalServerError,
		},
		{
			name: "clear", method: http.MethodPost, target: "/v1/cache/clear",
			call: handler.ClearCacheHandler, status: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			request := httptest.NewRequest(tt.method, tt.target, nil)
			recorder := httptest.NewRecorder()
			if err := tt.call(e.NewContext(request, recorder)); err != nil {
				t.Fatalf("handler error = %v", err)
			}
			if recorder.Code != tt.status {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.status)
			}
		})
	}
}

func TestInvalidateCacheKeyHandlerInvalidRequest(t *testing.T) {
	handler := &HTTPHandler{}
	e := echo.New()
	request := httptest.NewRequest(http.MethodPost, "/v1/cache/invalidate", strings.NewReader("{"))
	request.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	recorder := httptest.NewRecorder()

	if err := handler.InvalidateCacheKeyHandler(e.NewContext(request, recorder)); err != nil {
		t.Fatalf("InvalidateCacheKeyHandler() error = %v", err)
	}
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestGetCacheHealthHandlerDegraded(t *testing.T) {
	handler := &HTTPHandler{}
	handler.service.AI = services.NewAIService("")
	e := echo.New()
	request := httptest.NewRequest(http.MethodGet, "/v1/cache/health", nil)
	recorder := httptest.NewRecorder()

	if err := handler.GetCacheHealthHandler(e.NewContext(request, recorder)); err != nil {
		t.Fatalf("GetCacheHealthHandler() error = %v", err)
	}

	var body map[string]interface{}
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if body["status"] != "degraded" || body["cache_available"] != false {
		t.Fatalf("health response = %#v", body)
	}
}
