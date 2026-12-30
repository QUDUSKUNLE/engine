package domain

import (
	"testing"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

func TestCreateAppointmentDTOValidation(t *testing.T) {
	validate := validator.New()
	valid := CreateAppointmentDTO{
		DiagnosticCentreID: uuid.New(), TestType: "BLOOD_TEST",
		AppointmentDate: time.Date(2026, time.January, 10, 9, 0, 0, 0, time.UTC),
		Amount:          100, PaymentProvider: "PAYSTACK",
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid appointment failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*CreateAppointmentDTO)
	}{
		{name: "missing centre", edit: func(dto *CreateAppointmentDTO) { dto.DiagnosticCentreID = uuid.Nil }},
		{name: "unsupported test", edit: func(dto *CreateAppointmentDTO) { dto.TestType = "UNKNOWN_TEST" }},
		{name: "missing appointment date", edit: func(dto *CreateAppointmentDTO) { dto.AppointmentDate = time.Time{} }},
		{name: "zero amount", edit: func(dto *CreateAppointmentDTO) { dto.Amount = 0 }},
		{name: "invalid preferred doctor", edit: func(dto *CreateAppointmentDTO) { dto.PreferredDoctor = "Dr Smith" }},
		{name: "invalid payment provider", edit: func(dto *CreateAppointmentDTO) { dto.PaymentProvider = "UNKNOWN" }},
		{name: "notes too long", edit: func(dto *CreateAppointmentDTO) { dto.Notes = string(make([]byte, 501)) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := valid
			tt.edit(&dto)
			if err := validate.Struct(dto); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestConfirmAppointmentDTOValidation(t *testing.T) {
	validate := validator.New()
	valid := ConfirmAppointmentDTO{
		AppointmentID: uuid.NewString(), Amount: 100, Currency: "NGN",
		PaymentMethod: "card", PaymentProvider: "PAYSTACK",
		ProviderReference: "payment-reference",
	}
	if err := validate.Struct(valid); err != nil {
		t.Fatalf("valid payment confirmation failed validation: %v", err)
	}

	tests := []struct {
		name string
		edit func(*ConfirmAppointmentDTO)
	}{
		{name: "invalid appointment id", edit: func(dto *ConfirmAppointmentDTO) { dto.AppointmentID = "bad-id" }},
		{name: "nonpositive amount", edit: func(dto *ConfirmAppointmentDTO) { dto.Amount = 0 }},
		{name: "currency length", edit: func(dto *ConfirmAppointmentDTO) { dto.Currency = "US" }},
		{name: "invalid payment method", edit: func(dto *ConfirmAppointmentDTO) { dto.PaymentMethod = "cheque" }},
		{name: "invalid provider", edit: func(dto *ConfirmAppointmentDTO) { dto.PaymentProvider = "UNKNOWN" }},
		{name: "missing reference", edit: func(dto *ConfirmAppointmentDTO) { dto.ProviderReference = "" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dto := valid
			tt.edit(&dto)
			if err := validate.Struct(dto); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestAppointmentIDDTOValidation(t *testing.T) {
	validate := validator.New()
	id := uuid.NewString()

	if err := validate.Struct(GetAppointmentDTO{AppointmentID: id}); err != nil {
		t.Fatalf("valid get request failed validation: %v", err)
	}
	if err := validate.Struct(UpdateAppointmentDTO{AppointmentID: id, Status: AppointmentStatusConfirmed}); err != nil {
		t.Fatalf("valid update request failed validation: %v", err)
	}
	if err := validate.Struct(CancelAppointmentDTO{AppointmentID: id, Reason: "Patient request"}); err != nil {
		t.Fatalf("valid cancellation failed validation: %v", err)
	}
	if err := validate.Struct(RescheduleAppointmentDTO{
		AppointmentID: id, NewScheduleID: uuid.NewString(),
		NewDate:     time.Date(2026, time.January, 11, 9, 0, 0, 0, time.UTC),
		NewTimeSlot: "09:00-10:00", RescheduleReason: "Patient request",
	}); err != nil {
		t.Fatalf("valid reschedule failed validation: %v", err)
	}

	if err := validate.Struct(GetAppointmentDTO{AppointmentID: "bad-id"}); err == nil {
		t.Fatal("expected invalid appointment ID to fail validation")
	}
	if err := validate.Struct(UpdateAppointmentDTO{AppointmentID: id, Status: "unknown"}); err == nil {
		t.Fatal("expected invalid appointment status to fail validation")
	}
	if err := validate.Struct(CancelAppointmentDTO{AppointmentID: id}); err == nil {
		t.Fatal("expected missing cancellation reason to fail validation")
	}
	if err := validate.Struct(RescheduleAppointmentDTO{AppointmentID: id, NewScheduleID: "bad-id"}); err == nil {
		t.Fatal("expected invalid schedule ID to fail validation")
	}
}

func TestAppointmentStatuses(t *testing.T) {
	validate := validator.New()
	statuses := []AppointmentStatus{
		AppointmentStatusPending, AppointmentStatusConfirmed,
		AppointmentStatusInProgress, AppointmentStatusCompleted,
		AppointmentStatusCancelled, AppointmentStatusRescheduled,
	}

	for _, status := range statuses {
		t.Run(string(status), func(t *testing.T) {
			dto := UpdateAppointmentDTO{AppointmentID: uuid.NewString(), Status: status}
			if err := validate.Struct(dto); err != nil {
				t.Fatalf("status %q failed validation: %v", status, err)
			}
		})
	}
}

func TestListAppointmentsDTOValidation(t *testing.T) {
	validate := validator.New()
	from := time.Date(2026, time.January, 10, 9, 0, 0, 0, time.UTC)
	to := from.Add(24 * time.Hour)

	if err := validate.Struct(ListAppointmentsDTO{
		Status: AppointmentStatusConfirmed, FromDate: from, ToDate: to,
	}); err != nil {
		t.Fatalf("valid appointment query failed validation: %v", err)
	}
	if err := validate.Struct(ListAppointmentsDTO{Status: "unknown"}); err == nil {
		t.Fatal("expected invalid status to fail validation")
	}
	if err := validate.Struct(ListAppointmentsDTO{FromDate: to, ToDate: from}); err == nil {
		t.Fatal("expected end date before start date to fail validation")
	}

	if err := validate.Struct(GetNotificationsDTO{}); err != nil {
		t.Fatalf("empty notifications query failed validation: %v", err)
	}
}
