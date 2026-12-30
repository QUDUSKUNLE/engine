package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

func TestNotificationJSONRoundTrip(t *testing.T) {
	readAt := time.Date(2026, time.March, 4, 12, 30, 0, 0, time.UTC)
	createdAt := readAt.Add(-time.Hour)
	want := Notification{
		ID: uuid.New(), UserID: uuid.New(), Type: AppointmentConfirmed,
		Title: "Appointment confirmed", Message: "Your appointment is confirmed",
		Read: true, ReadAt: &readAt, CreatedAt: createdAt,
		Metadata: map[string]interface{}{"appointment_id": "appt-1", "attempt": 2},
	}

	data, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}
	var got Notification
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if got.ID != want.ID || got.UserID != want.UserID || got.Type != want.Type ||
		got.Title != want.Title || got.Message != want.Message || got.Read != want.Read ||
		!got.ReadAt.Equal(*want.ReadAt) || !got.CreatedAt.Equal(want.CreatedAt) ||
		got.Metadata["appointment_id"] != "appt-1" || got.Metadata["attempt"] != float64(2) {
		t.Fatalf("round-trip notification = %#v, want %#v", got, want)
	}
}

func TestNotificationJSONOmitsOptionalFields(t *testing.T) {
	data, err := json.Marshal(Notification{})
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var fields map[string]interface{}
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if _, ok := fields["read_at"]; ok {
		t.Fatal("read_at should be omitted when nil")
	}
	if _, ok := fields["metadata"]; ok {
		t.Fatal("metadata should be omitted when nil")
	}
}

func TestMarkNotificationReadDTOValidation(t *testing.T) {
	validate := validator.New()
	if err := validate.Struct(MarkNotificationReadDTO{NotificationID: uuid.New()}); err != nil {
		t.Fatalf("valid notification ID failed validation: %v", err)
	}
	if err := validate.Struct(MarkNotificationReadDTO{}); err == nil {
		t.Fatal("expected missing notification ID to fail validation")
	}
}
