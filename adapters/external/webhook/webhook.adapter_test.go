package webhook

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/diagnoxix/core/ports"
)

func TestSendMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Errorf("unexpected authorization header")
		}
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if payload["to"] != "2348012345678" {
			t.Errorf("unexpected recipient")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewWhatsappAdapter(&WhatsappConfig{
		APIKey:        "test-token",
		BaseURL:       server.URL,
		PhoneNumberID: "phone-id",
		GraphVersion:  "v22.0",
	})
	if err := adapter.SendMessage("2348012345678", "Hello"); err != nil {
		t.Fatalf("SendMessage() error = %v", err)
	}
}

func TestSendInteractiveReply(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		interactive, ok := payload["interactive"].(map[string]interface{})
		if !ok {
			t.Fatalf("interactive payload missing")
		}
		action, ok := interactive["action"].(map[string]interface{})
		if !ok || len(action["buttons"].([]interface{})) != 2 {
			t.Fatalf("unexpected interactive action")
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewWhatsappAdapter(&WhatsappConfig{
		APIKey:        "test-token",
		BaseURL:       server.URL,
		PhoneNumberID: "phone-id",
		GraphVersion:  "v22.0",
	})
	err := adapter.SendInteractiveReply("2348012345678", ports.WhatsAppInteractiveReply{
		Body: "Choose one",
		Buttons: []ports.WhatsAppInteractiveButton{
			{ID: "yes", Title: "Yes"},
			{ID: "no", Title: "No"},
		},
	})
	if err != nil {
		t.Fatalf("SendInteractiveReply() error = %v", err)
	}
}

func TestProviderErrorDoesNotExposeResponseBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"code":100,"message":"recipient 2348012345678 is sensitive"}}`))
	}))
	defer server.Close()

	adapter := NewWhatsappAdapter(&WhatsappConfig{
		APIKey:        "test-token",
		BaseURL:       server.URL,
		PhoneNumberID: "phone-id",
		GraphVersion:  "v22.0",
	})
	err := adapter.SendMessage("2348012345678", "Hello")
	if err == nil {
		t.Fatal("SendMessage() expected error")
	}
	if strings.Contains(err.Error(), "2348012345678") || strings.Contains(err.Error(), "sensitive") {
		t.Fatalf("error exposed provider response data: %v", err)
	}
}

func TestRequestTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	adapter := NewWhatsappAdapter(&WhatsappConfig{
		APIKey:        "test-token",
		BaseURL:       server.URL,
		PhoneNumberID: "phone-id",
		GraphVersion:  "v22.0",
	})
	adapter.client.Timeout = 10 * time.Millisecond
	err := adapter.SendMessage("2348012345678", "Hello")
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("SendMessage() error = %v, expected timeout", err)
	}
}
