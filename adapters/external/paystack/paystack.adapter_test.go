package paystack

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestInitializeTransaction(t *testing.T) {
	testSecret := strings.Repeat("s", 12)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/transaction/initialize" {
			t.Errorf("path = %s, want /transaction/initialize", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+testSecret {
			t.Errorf("Authorization = %q, want %q", got, "Bearer "+testSecret)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", got)
		}

		var payload struct {
			Email     string                 `json:"email"`
			Amount    int64                  `json:"amount"`
			Reference string                 `json:"reference"`
			Metadata  map[string]interface{} `json:"metadata"`
			Currency  string                 `json:"currency"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if payload.Email != "patient@example.com" {
			t.Errorf("email = %q", payload.Email)
		}
		if payload.Amount != 25050 {
			t.Errorf("amount = %d, want 25050", payload.Amount)
		}
		if payload.Reference != "tx-ref-123" {
			t.Errorf("reference = %q", payload.Reference)
		}
		if payload.Currency != "NGN" {
			t.Errorf("currency = %q", payload.Currency)
		}
		if payload.Metadata["appointment_id"] != "appointment-123" {
			t.Errorf("metadata = %#v", payload.Metadata)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":true,"message":"Authorization URL created","data":{"authorization_url":"https://checkout.paystack.com/test","access_code":"access-code","reference":"tx-ref-123"}}`))
	}))
	defer server.Close()

	adapter := NewPaystackAdapter(&PaystackConfig{
		SecretKey: testSecret,
		BaseURL:   server.URL,
	})
	result, err := adapter.InitializeTransaction(
		"patient@example.com",
		"tx-ref-123",
		250.50,
		map[string]interface{}{"appointment_id": "appointment-123"},
	)
	if err != nil {
		t.Fatalf("InitializeTransaction() error = %v", err)
	}
	if !result.Status {
		t.Fatal("InitializeTransaction() status = false")
	}
	if result.Data.AuthorizationURL != "https://checkout.paystack.com/test" {
		t.Errorf("authorization_url = %q", result.Data.AuthorizationURL)
	}
	if result.Data.AccessCode != "access-code" {
		t.Errorf("access_code = %q", result.Data.AccessCode)
	}
}

func TestInitializeTransactionMalformedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":`))
	}))
	defer server.Close()

	adapter := NewPaystackAdapter(&PaystackConfig{SecretKey: strings.Repeat("s", 12), BaseURL: server.URL})
	result, err := adapter.InitializeTransaction("patient@example.com", "tx-ref-123", 100, nil)
	if err == nil {
		t.Fatal("InitializeTransaction() expected decoding error")
	}
	if result != nil {
		t.Fatalf("InitializeTransaction() result = %#v, want nil", result)
	}
}

func TestVerifyTransaction(t *testing.T) {
	testSecret := strings.Repeat("s", 12)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/transaction/verify/tx-ref-123" {
			t.Errorf("path = %s, want /transaction/verify/tx-ref-123", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+testSecret {
			t.Errorf("Authorization = %q, want %q", got, "Bearer "+testSecret)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":true,"message":"Verification successful","data":{"status":"success","reference":"tx-ref-123","amount":25050,"channel":"card","currency":"NGN","customer":{"id":1,"email":"patient@example.com"},"authorization":{"authorization_code":"AUTH_test","last4":"1234"}}}`))
	}))
	defer server.Close()

	adapter := NewPaystackAdapter(&PaystackConfig{
		SecretKey: testSecret,
		BaseURL:   server.URL,
	})
	result, err := adapter.VerifyTransaction("tx-ref-123")
	if err != nil {
		t.Fatalf("VerifyTransaction() error = %v", err)
	}
	if !result.Status {
		t.Fatal("VerifyTransaction() status = false")
	}
	if result.Data.Status != "success" || result.Data.Reference != "tx-ref-123" {
		t.Errorf("data = %#v", result.Data)
	}
	if result.Data.Amount != 25050 {
		t.Errorf("amount = %v, want 25050", result.Data.Amount)
	}
	if result.Data.Customer.Email != "patient@example.com" {
		t.Errorf("customer email = %q", result.Data.Customer.Email)
	}
}

func TestVerifyTransactionUnexpectedStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"status":false,"message":"provider unavailable"}`))
	}))
	defer server.Close()

	adapter := NewPaystackAdapter(&PaystackConfig{SecretKey: strings.Repeat("s", 12), BaseURL: server.URL})
	result, err := adapter.VerifyTransaction("tx-ref-123")
	if err == nil {
		t.Fatal("VerifyTransaction() expected error")
	}
	if result != nil {
		t.Fatalf("VerifyTransaction() result = %#v, want nil", result)
	}
	if !strings.Contains(err.Error(), "502") {
		t.Errorf("error = %q, want status code", err)
	}
}

func TestVerifyTransactionMalformedResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":`))
	}))
	defer server.Close()

	adapter := NewPaystackAdapter(&PaystackConfig{SecretKey: strings.Repeat("s", 12), BaseURL: server.URL})
	result, err := adapter.VerifyTransaction("tx-ref-123")
	if err == nil {
		t.Fatal("VerifyTransaction() expected decoding error")
	}
	if result != nil {
		t.Fatalf("VerifyTransaction() result = %#v, want nil", result)
	}
}
