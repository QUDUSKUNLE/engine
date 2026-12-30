package domain

import (
	"encoding/json"
	"testing"
	"time"
)

func TestPaystackVerificationResponseJSON(t *testing.T) {
	const payload = `{
		"status":true,
		"message":"Verification successful",
		"data":{
			"status":"success",
			"reference":"payment-reference",
			"amount":12500,
			"currency":"NGN",
			"channel":"card",
			"paid_at":"2026-01-02T15:04:05Z",
			"created_at":"2026-01-02T14:59:05Z",
			"customer":{
				"id":42,
				"first_name":"Ada",
				"last_name":"Lovelace",
				"email":"ada@example.com",
				"phone":"+14155552671",
				"metadata":{"source":"web"}
			},
			"metadata":{"appointment_id":"appointment-1"}
		}
	}`

	var response PaystackVerificationResponse
	if err := json.Unmarshal([]byte(payload), &response); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if !response.Status || response.Message != "Verification successful" {
		t.Fatalf("response header = %#v", response)
	}
	if response.Data.Status != "success" ||
		response.Data.Reference != "payment-reference" ||
		response.Data.Amount != 12500 ||
		response.Data.Currency != "NGN" ||
		response.Data.Channel != "card" {
		t.Fatalf("payment details = %#v", response.Data)
	}
	if !response.Data.PaidAt.Equal(time.Date(2026, time.January, 2, 15, 4, 5, 0, time.UTC)) {
		t.Fatalf("paid at = %v", response.Data.PaidAt)
	}
	if response.Data.Customer.ID != 42 ||
		response.Data.Customer.Email != "ada@example.com" ||
		response.Data.Customer.Metadata["source"] != "web" ||
		response.Data.Metadata["appointment_id"] != "appointment-1" {
		t.Fatalf("customer/payment metadata = %#v", response.Data)
	}

	encoded, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var roundTrip PaystackVerificationResponse
	if err := json.Unmarshal(encoded, &roundTrip); err != nil {
		t.Fatalf("round-trip Unmarshal() error = %v", err)
	}
	if roundTrip.Data.Reference != response.Data.Reference ||
		!roundTrip.Data.CreatedAt.Equal(response.Data.CreatedAt) {
		t.Fatalf("round-trip result = %#v", roundTrip.Data)
	}
}
