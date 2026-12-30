package domain

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

func TestSlotsJSONRoundTrip(t *testing.T) {
	start, err := time.Parse(time.RFC3339, "2026-03-14T09:00:00+01:00")
	if err != nil {
		t.Fatal(err)
	}
	end, err := time.Parse(time.RFC3339, "2026-03-14T17:00:00+01:00")
	if err != nil {
		t.Fatal(err)
	}
	want := Slots{
		DayOfWeek: "saturday", StartTime: start, EndTime: end,
		MaxAppointments: 20, SlotDuration: 30, BreakTime: 10,
	}

	data, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var got Slots
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if got.DayOfWeek != want.DayOfWeek ||
		!got.StartTime.Equal(want.StartTime) ||
		!got.EndTime.Equal(want.EndTime) ||
		got.MaxAppointments != want.MaxAppointments ||
		got.SlotDuration != want.SlotDuration ||
		got.BreakTime != want.BreakTime {
		t.Fatalf("round-trip result = %#v, want %#v", got, want)
	}
}

func TestSlotsUnmarshalRejectsInvalidTimes(t *testing.T) {
	tests := []struct {
		name string
		json string
		want string
	}{
		{
			name: "invalid start time",
			json: `{"start_time":"not-a-time","end_time":"2026-03-14T17:00:00Z"}`,
			want: "invalid start time format",
		},
		{
			name: "invalid end time",
			json: `{"start_time":"2026-03-14T09:00:00Z","end_time":"not-a-time"}`,
			want: "invalid end time format",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var slot Slots
			err := json.Unmarshal([]byte(tt.json), &slot)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Unmarshal() error = %v, want error containing %q", err, tt.want)
			}
		})
	}
}

func TestCreateAvailabilityDTOUnmarshal(t *testing.T) {
	input := `{
		"diagnostic_centre_id":"` + uuid.NewString() + `",
		"slots":[
			{"day_of_week":"monday","start_time":"2026-03-14T09:00:00Z","end_time":"2026-03-14T17:00:00Z","max_appointments":10,"slot_duration":30,"break_time":5}
		]
	}`

	var dto CreateAvailabilityDTO
	if err := json.Unmarshal([]byte(input), &dto); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}
	if len(dto.Slots) != 1 || dto.Slots[0].DayOfWeek != "monday" {
		t.Fatalf("unmarshaled availability = %#v", dto)
	}

	invalidSlot := `{"diagnostic_centre_id":"` + uuid.NewString() + `","slots":[{"start_time":"2026-03-14T09:00:00Z","end_time":"2026-03-14T17:00:00Z"},{"start_time":"bad"}]}`
	if err := json.Unmarshal([]byte(invalidSlot), &dto); err == nil ||
		!strings.Contains(err.Error(), "invalid slot data at index 1") {
		t.Fatalf("Unmarshal() error = %v, want invalid slot index context", err)
	}
}

func TestAvailabilityValidation(t *testing.T) {
	validate := validator.New()
	start := time.Date(2026, time.March, 14, 9, 0, 0, 0, time.UTC)
	end := start.Add(8 * time.Hour)
	centreID := uuid.New()
	validSlot := Slots{
		DayOfWeek: "saturday", StartTime: start, EndTime: end,
		MaxAppointments: 10, SlotDuration: 30, BreakTime: 5,
	}

	if err := validate.Struct(validSlot); err != nil {
		t.Fatalf("valid slot failed validation: %v", err)
	}
	if err := validate.Struct(CreateAvailabilityDTO{
		DiagnosticCentreID: centreID.String(), Slots: []Slots{validSlot},
	}); err != nil {
		t.Fatalf("valid create request failed validation: %v", err)
	}
	if err := validate.Struct(CreateSingleAvailabilityDTO{
		DiagnosticCentreID: centreID, DayOfWeek: "saturday",
		StartTime: start, EndTime: end, MaxAppointments: 10,
		SlotDuration: 30, BreakTime: 5,
	}); err != nil {
		t.Fatalf("valid single-slot request failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*Slots)
	}{
		{name: "invalid day", edit: func(slot *Slots) { slot.DayOfWeek = "funday" }},
		{name: "end before start", edit: func(slot *Slots) { slot.EndTime = slot.StartTime }},
		{name: "negative appointments", edit: func(slot *Slots) { slot.MaxAppointments = -1 }},
		{name: "zero slot duration", edit: func(slot *Slots) { slot.SlotDuration = 0 }},
		{name: "negative break time", edit: func(slot *Slots) { slot.BreakTime = -1 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			slot := validSlot
			tt.edit(&slot)
			if err := validate.Struct(slot); err == nil {
				t.Fatal("expected slot validation error")
			}
		})
	}

	if err := validate.Struct(CreateAvailabilityDTO{DiagnosticCentreID: "invalid", Slots: []Slots{validSlot}}); err == nil {
		t.Fatal("expected invalid centre ID to fail validation")
	}
	if err := validate.Struct(CreateAvailabilityDTO{DiagnosticCentreID: centreID.String()}); err == nil {
		t.Fatal("expected missing slots to fail validation")
	}
}
