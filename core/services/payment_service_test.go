package services

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/diagnoxix/adapters/db"
)

func TestPaymentErrorFormattingAndUnwrap(t *testing.T) {
	cause := errors.New("provider unavailable")
	withTransaction := &PaymentError{
		Code: ErrCodeProviderError, Message: "charge failed", Err: cause, TransactionID: "tx-42",
	}
	if got, want := withTransaction.Error(), "PROVIDER_ERROR: charge failed (Transaction: tx-42) - provider unavailable"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
	if !errors.Is(withTransaction, cause) {
		t.Fatal("PaymentError should unwrap to its cause")
	}

	withoutTransaction := &PaymentError{Code: ErrCodeValidation, Message: "invalid request", Err: cause}
	if got, want := withoutTransaction.Error(), "VALIDATION_ERROR: invalid request - provider unavailable"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}

func TestPaymentRetryabilityClassification(t *testing.T) {
	service := &ServicesHandler{}
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "explicit retryable payment error", err: &PaymentError{Code: ErrCodeValidation, Retryable: true}, want: true},
		{name: "verification code", err: &PaymentError{Code: ErrCodePaymentVerification}, want: true},
		{name: "timeout code", err: &PaymentError{Code: ErrCodeTimeout}, want: true},
		{name: "validation error", err: &PaymentError{Code: ErrCodeValidation}, want: false},
		{name: "wrapped connection failure", err: errors.New("database connection reset"), want: true},
		{name: "temporary error", err: errors.New("temporary backend failure"), want: true},
		{name: "ordinary error", err: errors.New("invalid input"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := service.isRetryableError(tt.err); got != tt.want {
				t.Fatalf("isRetryableError(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}

	if !service.IsPaymentVerificationError(&PaymentError{Code: ErrCodePaymentVerification}) {
		t.Fatal("verification PaymentError should be classified as verification")
	}
	if service.IsPaymentVerificationError(&PaymentError{Code: ErrCodeSystemError, Err: errors.New("timeout")}) {
		t.Fatal("PaymentError code should take precedence over its cause")
	}
	if !service.IsPaymentVerificationError(errors.New("temporary connection issue")) {
		t.Fatal("transient non-PaymentError should be classified as verification")
	}
	if service.IsPaymentVerificationError(nil) {
		t.Fatal("nil error should not be classified as verification")
	}
}

func TestValidatePaymentStatusTransitions(t *testing.T) {
	service := &ServicesHandler{}
	valid := [][2]db.PaymentStatus{
		{db.PaymentStatusPending, db.PaymentStatusSuccess},
		{db.PaymentStatusPending, db.PaymentStatusFailed},
		{db.PaymentStatusSuccess, db.PaymentStatusRefunded},
		{db.PaymentStatusFailed, db.PaymentStatusPending},
		{db.PaymentStatusCancelled, db.PaymentStatusPending},
	}
	for _, transition := range valid {
		t.Run(string(transition[0])+" to "+string(transition[1]), func(t *testing.T) {
			if err := service.validatePaymentStatus(transition[0], transition[1]); err != nil {
				t.Fatalf("valid transition returned error: %v", err)
			}
		})
	}

	invalid := [][2]db.PaymentStatus{
		{db.PaymentStatusPending, db.PaymentStatusRefunded},
		{db.PaymentStatusSuccess, db.PaymentStatusPending},
		{db.PaymentStatusRefunded, db.PaymentStatusPending},
		{db.PaymentStatusCancelled, db.PaymentStatusSuccess},
	}
	for _, transition := range invalid {
		t.Run("reject "+string(transition[0])+" to "+string(transition[1]), func(t *testing.T) {
			err := service.validatePaymentStatus(transition[0], transition[1])
			var paymentErr *PaymentError
			if !errors.As(err, &paymentErr) || paymentErr.Code != ErrCodeInvalidStatus {
				t.Fatalf("invalid transition error = %#v", err)
			}
			if paymentErr.Metadata["current_status"] != transition[0] || paymentErr.Metadata["new_status"] != transition[1] {
				t.Fatalf("transition metadata = %#v", paymentErr.Metadata)
			}
		})
	}
}

func TestValidateAmount(t *testing.T) {
	service := &ServicesHandler{}
	for _, tc := range []struct {
		currency string
		amount   float64
	}{
		{currency: "NGN", amount: 100},
		{currency: "NGN", amount: 10_000_000},
		{currency: "USD", amount: 0.5},
		{currency: "EUR", amount: 100_000},
	} {
		if err := service.ValidateAmount(tc.amount, tc.currency); err != nil {
			t.Errorf("ValidateAmount(%v, %q) = %v", tc.amount, tc.currency, err)
		}
	}

	for _, tc := range []struct {
		name     string
		currency string
		amount   float64
		code     string
	}{
		{name: "unsupported currency", currency: "GBP", amount: 20, code: ErrCodeValidation},
		{name: "below minimum", currency: "NGN", amount: 99.99, code: ErrCodeInvalidAmount},
		{name: "above maximum", currency: "USD", amount: 100_000.01, code: ErrCodeInvalidAmount},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := service.ValidateAmount(tc.amount, tc.currency)
			var paymentErr *PaymentError
			if !errors.As(err, &paymentErr) || paymentErr.Code != tc.code {
				t.Fatalf("ValidateAmount() error = %#v, want code %s", err, tc.code)
			}
		})
	}
}

func TestValidateAndParseMetadata(t *testing.T) {
	service := &ServicesHandler{}
	if got, err := service.validateAndParseMetadata(nil); err != nil || got != nil {
		t.Fatalf("nil metadata = %s, %v; want nil, nil", got, err)
	}

	validInput := map[string]interface{}{
		"provider_reference": "provider-123",
		"transaction_time":   "2026-12-30T12:00:00Z",
		"payment_method":     "card",
		"currency":           "NGN",
		"extra":              "retained",
	}
	encoded, err := service.validateAndParseMetadata(validInput)
	if err != nil {
		t.Fatalf("valid metadata returned error: %v", err)
	}
	var parsed map[string]interface{}
	if err := json.Unmarshal(encoded, &parsed); err != nil {
		t.Fatalf("decode validated metadata: %v", err)
	}
	for key, want := range map[string]string{
		"provider_reference": "provider-123",
		"transaction_time":   "2026-12-30T12:00:00Z",
		"payment_method":     "card",
		"currency":           "NGN",
		"extra":              "retained",
		"metadata_version":   "1.0",
	} {
		if parsed[key] != want {
			t.Errorf("metadata[%q] = %#v, want %q", key, parsed[key], want)
		}
	}
	if timestamp, ok := parsed["validation_timestamp"].(string); !ok {
		t.Fatalf("validation_timestamp = %#v, want string", parsed["validation_timestamp"])
	} else if _, err := time.Parse(time.RFC3339, timestamp); err != nil {
		t.Errorf("validation_timestamp %q is not RFC3339: %v", timestamp, err)
	}

	t.Run("missing required fields", func(t *testing.T) {
		_, err := service.validateAndParseMetadata(map[string]interface{}{"provider_reference": "partial"})
		var paymentErr *PaymentError
		if !errors.As(err, &paymentErr) || paymentErr.Code != ErrCodeValidation || paymentErr.Message != "missing required metadata fields" {
			t.Fatalf("missing-field error = %#v", err)
		}
		missing, ok := paymentErr.Metadata["missing_fields"].([]string)
		if !ok || len(missing) != 3 {
			t.Fatalf("missing fields metadata = %#v", paymentErr.Metadata["missing_fields"])
		}
	})

	t.Run("non-object metadata", func(t *testing.T) {
		_, err := service.validateAndParseMetadata([]string{"not", "an object"})
		var paymentErr *PaymentError
		if !errors.As(err, &paymentErr) || paymentErr.Code != ErrCodeValidation || paymentErr.Message != "invalid metadata format" {
			t.Fatalf("non-object error = %#v", err)
		}
	})

	t.Run("unmarshalable metadata", func(t *testing.T) {
		_, err := service.validateAndParseMetadata(map[string]interface{}{"bad": make(chan int)})
		var paymentErr *PaymentError
		if !errors.As(err, &paymentErr) || paymentErr.Code != ErrCodeValidation || paymentErr.Message != "failed to marshal payment metadata" {
			t.Fatalf("unmarshalable metadata error = %#v", err)
		}
	})
}

func TestWithRetry(t *testing.T) {
	service := &ServicesHandler{}

	t.Run("succeeds after transient failures", func(t *testing.T) {
		attempts := 0
		err := service.withRetry(context.Background(), "test-operation", func() error {
			attempts++
			if attempts < 3 {
				return errors.New("temporary connection issue")
			}
			return nil
		})
		if err != nil || attempts != 3 {
			t.Fatalf("withRetry() = %v after %d attempts, want nil after 3", err, attempts)
		}
	})

	t.Run("does not retry permanent failures", func(t *testing.T) {
		attempts := 0
		cause := errors.New("invalid payment data")
		err := service.withRetry(context.Background(), "test-operation", func() error {
			attempts++
			return cause
		})
		var paymentErr *PaymentError
		if !errors.As(err, &paymentErr) || paymentErr.Code != ErrCodeSystemError || !errors.Is(err, cause) {
			t.Fatalf("permanent failure result = %#v", err)
		}
		if attempts != 1 {
			t.Fatalf("permanent failure attempts = %d, want 1", attempts)
		}
	})

	t.Run("exhausts retries and disables retry", func(t *testing.T) {
		attempts := 0
		paymentErr := &PaymentError{Code: ErrCodeTimeout, Message: "provider timed out", Retryable: true}
		err := service.withRetry(context.Background(), "test-operation", func() error {
			attempts++
			return paymentErr
		})
		if err != paymentErr || attempts != DefaultRetryConfig().MaxAttempts || paymentErr.Retryable {
			t.Fatalf("withRetry() = %#v, attempts %d, retryable %v", err, attempts, paymentErr.Retryable)
		}
	})

	t.Run("cancellation during backoff", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		attempts := 0
		err := service.withRetry(ctx, "test-operation", func() error {
			attempts++
			return errors.New("temporary connection issue")
		})
		var paymentErr *PaymentError
		if !errors.As(err, &paymentErr) || paymentErr.Code != ErrCodeTimeout || !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled retry error = %#v", err)
		}
		if attempts != 1 || paymentErr.Retryable || !strings.Contains(paymentErr.Error(), "operation cancelled") {
			t.Fatalf("cancellation attempts/error = %d, %#v", attempts, paymentErr)
		}
	})
}
