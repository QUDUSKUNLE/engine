package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/diagnoxix/core/utils"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"
)

func init() {
	utils.Logger = zap.NewNop()
	utils.Sugar = utils.Logger.Sugar()
}

func TestGetAICapabilitiesHandler(t *testing.T) {
	e := echo.New()
	request := httptest.NewRequest(http.MethodGet, "/v1/ai/capabilities", nil)
	recorder := httptest.NewRecorder()
	context := e.NewContext(request, recorder)
	context.Set("logger", zap.NewNop())

	handler := &HTTPHandler{}
	if err := handler.GetAICapabilitiesHandler(context); err != nil {
		t.Fatalf("GetAICapabilitiesHandler() error = %v", err)
	}
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var response struct {
		Success bool `json:"success"`
		Data    struct {
			Features   []map[string]interface{} `json:"features"`
			Disclaimer string                   `json:"disclaimer"`
			Version    string                   `json:"version"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !response.Success {
		t.Fatal("response success = false, want true")
	}
	if len(response.Data.Features) != 7 {
		t.Fatalf("feature count = %d, want 7", len(response.Data.Features))
	}
	if response.Data.Version != "2.0" {
		t.Fatalf("version = %q, want 2.0", response.Data.Version)
	}
	if !strings.Contains(response.Data.Disclaimer, "informational purposes") {
		t.Fatalf("unexpected disclaimer: %q", response.Data.Disclaimer)
	}
}
